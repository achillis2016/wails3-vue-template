# Wails3 demo

基于 **Wails v3** 的桌面应用项目，Go 后端 + Vue 3/TypeScript 前端，通过 WebView 渲染跨平台 GUI。

## 技术栈

| 层级 | 技术 | 版本 |
|------|------|------|
| 桌面框架 | [Wails v3](https://v3.wails.io/) | alpha.84 |
| 后端语言 | Go | 1.25 |
| 前端框架 | Vue 3 | 3.5.x |
| 构建工具 | Vite | 8.0.x |
| 类型系统 | TypeScript | 6.0.x |
| 包管理器 | pnpm | 11.x |
| 路由 | Vue Router | 4.x |
| 状态管理 | Pinia | 3.x |
| 代码检查 | ESLint + Oxlint + Prettier + Stylelint | — |
| 类型检查 | vue-tsc | 3.2.x |

## 项目结构

```
demo01/
├── main.go                  # 应用入口：初始化日志/DB、注册服务、拦截窗口关闭
├── go.mod / go.sum           # Go 模块依赖
├── Taskfile.yml              # 根级 Task 任务入口
│
├── model/                    # 数据模型
│   ├── user.go               # GORM 模型示例
│   ├── todo.go               # Todo 模型（SQLite）
│   └── response.go           # 统一返回结构 R[T]
│
├── services/                 # 后端服务层
│   ├── greet/                # GreetService
│   └── todo/                 # TodoService（CRUD + SQLite）
│
├── config/                   # 配置读取（exe 目录 conf/config.json）
├── events/                   # 事件名常量（双向通信）
├── errors/                   # 统一错误码 + AppError
├── repository/               # SQLite + GORM 初始化 + 自动迁移
├── utils/                    # GetExeDir、InitLogger（slog + 按天切分）
│
├── bin/                      # 构建产物
│   └── conf/                 # 运行时配置（版本控制）
│       └── config.json       # 数据库路径、日志目录、日志级别
│
├── build/                    # 构建相关
│   ├── config.yml            # 项目元数据、开发模式配置
│   ├── Taskfile.yml          # 通用构建任务
│   ├── docker/               # Docker 构建文件
│   ├── windows/              # Windows 构建配置
│   ├── darwin/               # macOS 构建配置
│   ├── linux/                # Linux 构建配置
│   ├── ios/                  # iOS 构建配置
│   └── android/              # Android 构建配置
│
└── frontend/                 # 前端项目
    ├── package.json          # Node 依赖与脚本
    ├── pnpm-lock.yaml        # pnpm 锁定文件
    ├── vite.config.ts        # Vite 构建配置（含 Wails 插件）
    ├── tsconfig.json         # TypeScript 配置
    ├── tsconfig.node.json    # Vite 配置文件专属 TS 配置
    ├── .editorconfig         # 编辑器统一设置
    ├── eslint.config.cjs     # ESLint 9 flat config
    ├── prettier.config.cjs   # Prettier 格式化配置
    ├── stylelint.config.cjs  # Stylelint CSS 检查配置
    ├── bindings/             # 自动生成的 TS 绑定（跟随 Go 包结构）
    ├── public/               # 静态资源（字体、图标、样式）
    └── src/                  # 源代码
        ├── main.ts           # Vue 应用挂载入口（Router + Pinia）
        ├── App.vue           # 根组件（router-view）
        ├── router/           # Vue Router 路由（hash 模式）
        ├── stores/           # Pinia 状态管理
        ├── api/              # bindings 调用封装
        ├── types/            # 前端类型声明
        ├── pages/            # 页面级组件
        └── components/       # 可复用组件
```

## 项目说明

本项目为 Wails3 入门示例，仅包含最基础的 Greet / Todo 功能演示。

**未引入任何第三方 UI 组件库**（如 Ant Design Vue、Element Plus 等），界面使用纯 CSS 手写。如需在项目中引入 UI 库，请自行安装并配置。

**作为模板使用**：克隆后可运行 `./rename.sh <new-name>` 一键替换项目名 `demo01`，然后执行 `go mod tidy` 和 `wails3 generate bindings` 确认一切正常。

## 快速开始

### 环境要求

- Go 1.25+
- Node.js 22+
- pnpm 11+（`npm i -g pnpm`）
- Wails3 CLI（`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`）
- WebView2（Windows 10+ 自带）

### 安装与运行

```bash
# 克隆项目
git clone <repo-url> demo01
cd demo01

# 安装前端依赖
cd frontend && pnpm install

# 开发模式（热重载）
cd .. && wails3 dev

# 生产构建
wails3 build
```

## 开发命令

### 前端

```bash
cd frontend

# 开发服务器（端口 9245）
pnpm dev

# 生产构建（类型检查 + Vite 构建）
pnpm build

# 完整代码检查
pnpm run checkall

# 单项检查
pnpm run lint:fast        # oxlint 极速检查（6ms）
pnpm run lint:eslint      # ESLint 检查 + 自动修复
pnpm run lint:prettier    # Prettier 格式化
pnpm run lint:stylelint   # Stylelint CSS 检查
pnpm run type:check       # vue-tsc 类型检查
```

### 后端

```bash
# 生成前端 TypeScript 绑定（修改 Go service 后必须运行）
wails3 generate bindings -d frontend/bindings -clean=true -ts ./...

# 代码整理
go mod tidy

# 运行测试
go test ./...
```

### 构建与部署

```bash
# 桌面端构建（当前平台）
wails3 build

# 服务端模式（无 GUI，纯 HTTP）
task build:server
task run:server

# Docker 部署
task setup:docker        # 构建交叉编译镜像（首次，~800MB）
task build:docker        # 构建服务端 Docker 镜像
task run:docker          # 运行 Docker 容器（端口 8080）

# 跨平台构建（需先运行 task setup:docker）
task build:darwin        # macOS
task build:linux         # Linux
task build:windows       # Windows
```

## 核心架构

### 系统托盘

应用内置系统托盘支持，关闭主窗口时不会退出程序，而是隐藏到托盘。

**托盘功能**：
- **图标与提示**：使用 `build/appicon.png` 作为托盘图标，鼠标悬停显示 "demo01"
- **双击图标**：切换主窗口显示/隐藏
- **右键菜单**：
  - 「显示界面」— 恢复主窗口（居中显示）
  - 「退出」— 弹出退出确认

**实现要点**（`main.go`）：

```go
// 窗口关闭时隐藏到托盘
win.RegisterHook(wailsEvents.Common.WindowClosing, func(event *application.WindowEvent) {
    if closeConfirmed {
        return
    }
    event.Cancel()
    win.Hide()  // 取消关闭，隐藏窗口
})

// 创建托盘
tray := app.SystemTray.New()
tray.SetTooltip("demo01")
tray.SetIcon(trayIcon)  // build/appicon.png 通过 embed 嵌入

// 双击切换显示/隐藏
tray.OnDoubleClick(func() {
    if win.IsVisible() {
        win.Hide()
    } else {
        win.Center()
        win.Show()
    }
})

// 右键菜单
menu := application.NewMenu()
menu.Add("显示界面").OnClick(func(ctx *application.Context) {
    win.Center()
    win.Show()
})
menu.AddSeparator()
menu.Add("退出").OnClick(func(ctx *application.Context) {
    app.Event.Emit(events.ConfirmClose, "")
})
tray.SetMenu(menu)
```

> **注意**：托盘图标资源通过 `//go:embed build/appicon.png` 嵌入二进制文件，确保 `build/appicon.png` 存在。

### 后端 → 前端通信

项目通过 Wails3 框架实现前后端双向通信，无需手动编写 HTTP API。

**Service 绑定**：将 Go 结构体注册为服务后，其公开方法自动暴露给前端。

```go
// services/greet/greet_s.go
type GreetService struct{}

func (g *GreetService) Greet(name string) string {
    return "Hello " + name + "!"
}

// main.go 中注册
application.NewService(&greet.GreetService{})
```

前端直接调用，享有完整的类型提示：

```typescript
// HelloWorld.vue
import { GreetService } from '../../bindings/demo01/services/greet';

GreetService.Greet(name).then((resultValue) => {
  result.value = resultValue;
});
```

**事件推送**：后端通过事件机制主动向所有窗口推送数据。

```go
// main.go init() 中注册事件类型
application.RegisterEvent[string]("time")

// 每秒推送当前时间
go func() {
    for {
        now := time.Now().Format(time.RFC1123)
        app.Event.Emit("time", now)
        time.Sleep(time.Second)
    }
}()
```

```typescript
// 前端监听事件
Events.On('time', (timeValue) => {
  time.value = timeValue.data;
});
```

**资源嵌入**：前端产物在构建时通过 `//go:embed` 嵌入到二进制文件中，分发时无需额外文件。

### 开发模式工作流

`wails3 dev` 按以下步骤启动：

1. **阻塞构建**：以 DEV 模式编译 Go 代码，生成 `bin/demo01.exe`
2. **启动 Vite**：在后台启动 Vite 开发服务器（`localhost:9245`，支持 HMR）
3. **运行应用**：启动桌面应用，通过代理连接 Vite 开发服务器

开发模式下前端修改即时生效，Go 代码修改后自动重新编译并重启。

## 代码质量

### ESLint + Oxlint 双重检查

- **Oxlint**：Rust 编写的极速 Linter，覆盖基础规则
- **ESLint**：深度检查 TypeScript 和 Vue 代码规范
  - `@typescript-eslint` — TS 规则
  - `eslint-plugin-vue` — Vue 3 最佳实践
  - `eslint-config-prettier` — 关闭与 Prettier 冲突的规则

### TypeScript 严格模式

`tsconfig.json` 启用了严格类型检查：
- `strict: true` — 全局严格模式
- `noUnusedLocals` / `noUnusedParameters` — 不允许未使用的变量/参数
- `forceConsistentCasingInFileNames` — 强制文件名大小写一致

### 提交前检查

推荐配置 Git pre-commit hook 自动运行检查：

```bash
# 手动运行 lint-staged
cd frontend && pnpm run lint:lint-staged
```

## 配置说明

### Wails 项目配置（`build/config.yml`）

- `info` 节：应用元数据（名称、版本、公司、版权等）
- `dev_mode` 节：开发模式行为（日志级别、忽略文件、监控扩展名、执行步骤）
- `fileAssociations` 节：文件关联（可选）

修改配置后运行以下命令更新构建资源：

```bash
wails3 task common:update:build-assets
```

### 开发服务器端口

前端开发服务器端口同时在两处指定：

1. `frontend/vite.config.ts` — `server.port: 9245`
2. `build/config.yml` — `VITE_PORT: 9245`

修改时需保持两处一致。

## 多平台

项目支持以下目标平台：

| 平台 | 构建任务 | 说明 |
|------|---------|------|
| Windows | `task build:windows` | 生成 .exe，可选 NSIS 安装包 |
| macOS | `task build:darwin` | 生成 .app 包 |
| Linux | `task build:linux` | 生成二进制，可选 AppImage/nfpm |
| iOS | 通过 Xcode 构建 | 需 macOS + Xcode |
| Android | 通过 Gradle 构建 | 需 Android SDK |

## 常见问题

**Q: 运行 `wails3 dev` 后端口 9245 被占用？**
A: 关闭之前残留的 Vite 或应用进程：`pkill -f vite && pkill -f demo01`

**Q: 修改 Go 代码后前端调用报错？**
A: 需要重新生成 bindings：`wails3 generate bindings -d frontend/bindings -clean=true -ts ./...`

**Q: TypeScript 报 `moduleResolution` 错误？**
A: 项目使用 TS 6.0，`moduleResolution` 必须设为 `"Bundler"`（不能是 `"Node"`）。

**Q: 如何添加新的后端服务？**
A: 在 `services/` 下新建包目录 → 实现 struct 和方法 → 在 `main.go` 的 `Services` 中注册 → 运行 `wails3 generate bindings`。
