# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Wails v3 桌面应用项目 — Go 后端 + Vue 3/TypeScript 前端，通过 WebView 渲染 UI。基于 `github.com/wailsapp/wails/v3 v3.0.0-alpha.84`（alpha 阶段）。

前端技术栈：Vite 8.0.x + Vue 3.5.x + TypeScript 6.0.x + vue-tsc 3.2.x + ESLint 9.x + Oxlint 1.x + Prettier 3.x + Stylelint 16.x。

## 包管理器

使用 **pnpm**（v11+），**不要使用 npm 或 yarn**。`build/Taskfile.yml` 和 `Dockerfile.cross` 均已配置为 pnpm。

注意：pnpm 传递参数给脚本时**不需要 `--` 分隔符**，直接用 `pnpm dev --port 9245` 即可（不是 `pnpm dev -- --port 9245`）。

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
2. **事件推送**：Go 端用 `application.RegisterEvent[T]("eventName")` 注册事件，`app.Event.Emit("eventName", data)` 推送；前端用 `Events.On('eventName', callback)` 监听。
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
| `main.go` | 应用入口：创建 app、注册 service/event、创建窗口、启动 |
| `greetservice.go` | 示例 Service，演示方法绑定 |
| `frontend/src/` | Vue 3 组件（`App.vue` → `HelloWorld.vue`） |
| `frontend/src/main.ts` | Vue 应用挂载点 |
| `frontend/bindings/` | **自动生成**的 TS 绑定（不在版本控制中） |
| `build/config.yml` | Wails 项目配置（app 元数据、dev mode 设置） |
| `build/Taskfile.yml` | 通用构建任务（前端构建、bindings 生成、Docker 等） |
| `build/<platform>/` | 平台特定构建配置和入口文件 |
| `Taskfile.yml` | 根级 Task 入口，按 OS 分发到对应平台 Taskfile |

### TypeScript 6.0 兼容

`tsconfig.json` 中 `moduleResolution` 必须设为 `"Bundler"`（不能用 `"Node"`，TS 6.0 已弃用 node10 解析策略）。

### Go 模块命名

当前模块名为 `demo01`。

### 平台构建入口

- `build/android/main_android.go`
- `build/ios/main_ios.go`、`app_options_ios.go`、`app_options_default.go`
- 桌面平台（windows/darwin/linux）的构建逻辑在各自的 `build/<os>/Taskfile.yml` 中
