# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Wails v3 桌面应用项目 — Go 后端 + Vue 3/TypeScript 前端，通过 WebView 渲染 UI。基于 `github.com/wailsapp/wails/v3 v3.0.0-alpha.84`（alpha 阶段）。

前端技术栈：Vite 8.0.x + Vue 3.5.x + TypeScript 6.0.x + Vue Router 4.x + Pinia 3.x + vue-tsc 3.2.x + ESLint 9.x + Oxlint 1.x + Prettier 3.x + Stylelint 16.x + **Ant Design Vue 4.x**。

## 包管理器

使用 **pnpm**（v11+），**不要使用 npm 或 yarn**。`build/Taskfile.yml` 和 `Dockerfile.cross` 均已配置为 pnpm。

注意：pnpm 传递参数给脚本时**不需要 `--` 分隔符**，直接用 `pnpm dev --port 9245` 即可（不是 `pnpm dev -- --port 9245`）。

## 构建验证规范

**所有代码变更必须通过 `wails3 build` 无错通过才可以提交。** 这包括：
1. Go 代码编译通过（`go vet ./...`）
2. 前端 TypeScript 类型检查通过（`pnpm run type:check`）
3. `wails3 build` 完整构建成功

## 常用命令

```bash
# 开发模式（热重载）
wails3 dev

# 生产构建
wails3 build

# 通过 Task runner（跨平台构建任务）
task dev            # 等同于 wails3 dev
task build          # 生产构建
task run            # 运行已构建的二进制

# 前端单独开发
cd frontend && pnpm dev          # Vite 开发服务器（端口 9245）
cd frontend && pnpm build        # 类型检查 + 生产构建

# 代码检查
cd frontend && pnpm run checkall       # 完整检查（oxlint + eslint + typecheck）
cd frontend && pnpm run lint:fast      # 仅 oxlint（极速）
cd frontend && pnpm run lint:eslint    # ESLint
cd frontend && pnpm run lint:prettier  # Prettier 格式化
cd frontend && pnpm run lint:stylelint # Stylelint
cd frontend && pnpm run type:check     # vue-tsc 类型检查

# 绑定生成（Go 结构体 → TypeScript 类型）
# 默认 -d 输出到 frontend/bindings，模式 ./... 扫描所有子包
wails3 generate bindings -d frontend/bindings -clean=true -ts ./...

# 服务端模式（无 GUI，纯 HTTP）
task build:server
task run:server

# Docker 构建与运行
task setup:docker   # 构建交叉编译镜像（首次使用，~800MB）
task build:docker
task run:docker

# 构建资源更新（修改 build/config.yml 后）
wails3 task common:update:build-assets
```

## 架构要点

### 后端 → 前端通信机制

1. **Service 绑定**：Go struct 通过 `application.NewService(&MyService{})` 注册后，其公开方法自动暴露给前端。前端通过生成的 bindings 直接调用，如 `GreetService.Greet(name)`。
2. **事件推送（Go → 前端）**：Go 端用 `application.RegisterEvent[T]("eventName")` 注册，`app.Event.Emit(...)` 推送；前端用 `Events.On(...)` 监听。
3. **反向事件（前端 → Go）**：前端用 `Events.Emit(...)` 发送，Go 端用 `app.Event.On(...)` 监听。
3. **资源嵌入**：构建时 `//go:embed all:frontend/dist` 将前端产物嵌入二进制，Wails 通过 `application.AssetFileServerFS(assets)` 提供服务。

### 前端 bindings 生成

- `frontend/bindings/` 目录由 `wails3 generate bindings` 自动生成（**不要手动编辑**）
- 生成内容基于 Go 代码中注册的 Service 和 Event 类型
- `vite.config.ts` 中的 `wails("./bindings")` 插件确保 Vite 能解析这些模块
- `tsconfig.json` 的 `include` 中包含 `bindings` 路径

### 构建流程

`wails3 dev` 在 `build/config.yml` 的 `dev_mode.executes` 中定义了三个步骤：
1. `wails3 build DEV=true`（阻塞）— 编译 Go 代码（dev 模式）
2. `wails3 task common:dev:frontend`（后台）— 启动 Vite 开发服务器
3. `wails3 task run`（主进程）— 启动应用

### 项目结构

| 路径 | 用途 |
|------|------|
| `main.go` | 应用入口：创建 app、注册 service/event、创建窗口、拦截关闭 |
| `services/<name>/` | 后端 Service 层，按功能分包 |
| `model/` | 数据模型（GORM 模型、统一响应结构） |
| `config/` | 配置读取单例（从 exe 目录 `conf/config.json` 加载） |
| `events/` | 事件名常量（Go→前端 / 前端→Go 双向事件） |
| `errors/` | 统一错误码 + `AppError` 类型 |
| `repository/` | 数据访问层（SQLite/GORM） |
| `utils/` | 工具函数（`GetExeDir`、`InitLogger`） |
| `bin/conf/` | 运行时配置文件（`config.json`，版本控制） |
| `frontend/src/router/` | Vue Router 路由配置（hash 模式） |
| `frontend/src/stores/` | Pinia 状态管理（counter、theme） |
| `frontend/src/api/` | 封装 Wails bindings 调用 |
| `frontend/src/types/` | 前端通用类型声明 |
| `frontend/src/pages/<name>/` | 页面组件（每个页面独立目录，`index.vue`） |
| `frontend/src/components/` | 可复用组件 |
| `frontend/src/main.ts` | Vue 应用挂载点（Router + Pinia） |
| `frontend/bindings/` | **自动生成**的 TS 绑定（不可手动编辑） |
| `build/config.yml` | Wails 项目配置（app 元数据、dev mode 设置） |
| `build/Taskfile.yml` | 通用构建任务 |
| `build/<platform>/` | 平台特定构建配置和入口文件 |
| `Taskfile.yml` | 根级 Task 入口 |

### 新增业务模块步骤

1. 在 `model/` 下定义数据结构
2. 在 `services/` 下新建包，实现 Service 方法
3. 在 `main.go` 的 `Services` 中注册
4. 运行 `wails3 generate bindings -d frontend/bindings -clean=true -ts ./...`
5. 在 `frontend/src/api/` 中封装调用
6. 在 `frontend/src/pages/` 中写页面，`router/` 中添加路由
7. 使用 **Ant Design Vue** 组件（`a-button`、`a-card`、`a-input`、`a-list` 等）构建 UI，避免手写样式
8. 如使用数据库，参考 `repository/db.go` 取消注释并引入 GORM 依赖

### 日志

使用 Go 内置 `slog` + 自定义 `customHandler`，格式为 `[2026-05-09 12:54:32.730] [INFO] message key=value`。

- 文本格式，非 JSON
- 按天切分文件：`bin/logs/app-2026-05-09.log`
- 仅写文件（GUI 应用无控制台）
- 日志目录和级别由 `bin/conf/config.json` 中的 `logDir` / `logLevel` 控制
- 启动时调用 `utils.InitLogger(dir, level)`，之后直接用 `slog.Info/Error/Warn/Debug`

### 错误处理

`errors/codes.go` 定义统一错误码和 `AppError` 类型：

| 错误码 | 常量 | 说明 |
|--------|------|------|
| 0 | `CodeOK` | 成功 |
| 1000 | `CodeInternal` | 内部错误 |
| 1001 | `CodeDBError` | 数据库错误 |
| 1002 | `CodeNotFound` | 资源不存在 |
| 1003 | `CodeValidation` | 参数校验失败 |

Service 方法返回 `*AppError`（实现 `error` 接口），前端 `.catch` 中 `err` 为 `[code] msg` 格式字符串。

### 窗口关闭确认

使用 Wails3 `RegisterHook`（非 `OnWindowEvent`）拦截 `Common.WindowClosing`：

1. 用户点击关闭 → Hook 拦截 → `Cancel()` 阻止关闭 → 发 `confirm-close` 到前端
2. 前端弹出确认对话框（`App.vue` 中 `<Teleport>` 模态框）
3. 用户确认 → 前端 `Events.Emit("close-confirmed")` → Go 端收到设定标志 → 真正 `win.Close()`

**关键**：必须用 `RegisterHook` 而非 `OnWindowEvent`。Hook 中 `Cancel()` 会阻止后续 listener（包括 Wails3 内部关闭处理器）执行。

### TypeScript 6.0 兼容

`tsconfig.json` 中 `moduleResolution` 必须设为 `"Bundler"`（不能用 `"Node"`，TS 6.0 已弃用 node10 解析策略）。

### Go 模块命名

当前模块名为 `demo01`。

### 平台构建入口

- `build/android/main_android.go`
- `build/ios/main_ios.go`、`app_options_ios.go`、`app_options_default.go`
- 桌面平台（windows/darwin/linux）的构建逻辑在各自的 `build/<os>/Taskfile.yml` 中
