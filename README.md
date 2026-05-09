# Wails3 Demo

A **Wails v3** desktop application — Go backend + Vue 3/TypeScript frontend, rendered via WebView for cross-platform GUI.

## Tech Stack

| Layer | Technology | Version |
|-------|------------|---------|
| Desktop Framework | [Wails v3](https://v3.wails.io/) | alpha.84 |
| Backend Language | Go | 1.25 |
| Frontend Framework | Vue 3 | 3.5.x |
| Build Tool | Vite | 8.0.x |
| Type System | TypeScript | 6.0.x |
| Package Manager | pnpm | 11.x |
| Routing | Vue Router | 4.x |
| State Management | Pinia | 3.x |
| Linting | ESLint + Oxlint + Prettier + Stylelint | — |
| Type Checking | vue-tsc | 3.2.x |

## Project Structure

```
demo01/
├── main.go                  # Entry point: init logger, DB, register services, intercept close
├── go.mod / go.sum           # Go module dependencies
├── Taskfile.yml              # Root-level Task runner entry
│
├── model/                    # Data models
│   ├── user.go               # Example GORM model
│   ├── todo.go               # Todo model (SQLite)
│   └── response.go           # Unified response type R[T]
│
├── services/                 # Backend service layer
│   ├── greet/                # GreetService
│   └── todo/                 # TodoService (CRUD with SQLite)
│
├── config/                   # Config loader (reads exe-dir/conf/config.json)
├── events/                   # Event name constants (bidirectional)
├── errors/                   # Unified error codes + AppError
├── repository/               # SQLite + GORM init + auto-migrate
├── utils/                    # GetExeDir, InitLogger (slog + daily rotation)
│
├── bin/                      # Build output
│   └── conf/                 # Runtime config (version controlled)
│       └── config.json       # DB path, log dir, log level
│
├── build/                    # Build configuration
│   ├── config.yml            # Project metadata & dev mode settings
│   ├── Taskfile.yml          # Shared build tasks
│   ├── docker/               # Docker build files
│   ├── windows/              # Windows build config
│   ├── darwin/               # macOS build config
│   ├── linux/                # Linux build config
│   ├── ios/                  # iOS build config
│   └── android/              # Android build config
│
└── frontend/                 # Frontend project
    ├── package.json          # Node dependencies & scripts
    ├── pnpm-lock.yaml        # pnpm lockfile
    ├── vite.config.ts        # Vite config (with Wails plugin)
    ├── tsconfig.json         # TypeScript configuration
    ├── tsconfig.node.json    # TS config for vite.config.ts
    ├── .editorconfig         # Editor settings
    ├── eslint.config.cjs     # ESLint 9 flat config
    ├── prettier.config.cjs   # Prettier formatting config
    ├── stylelint.config.cjs  # Stylelint CSS linting config
    ├── bindings/             # Auto-generated TS bindings (mirrors Go package structure)
    ├── public/               # Static assets (fonts, icons, styles)
    └── src/                  # Source code
        ├── main.ts           # Vue app mount entry (Router + Pinia)
        ├── App.vue           # Root component (router-view)
        ├── router/           # Vue Router (hash mode)
        ├── stores/           # Pinia stores
        ├── api/              # Bindings call wrappers
        ├── types/            # Frontend type definitions
        ├── pages/            # Page-level components
        └── components/       # Reusable components
```

## About This Project

This is a minimal Wails3 example with basic Greet / Todo demos only.

**No third-party UI libraries** (such as Ant Design Vue, Element Plus, etc.) are included — all styles are handwritten in pure CSS. Add your preferred UI library as needed.

**Using as a template**: After cloning, run `./rename.sh <new-name>` to replace the project name `demo01`, then run `go mod tidy` and `wails3 generate bindings` to verify everything works.

## Quick Start

### Prerequisites

- Go 1.25+
- Node.js 22+
- pnpm 11+ (`npm i -g pnpm`)
- Wails3 CLI (`go install github.com/wailsapp/wails/v3/cmd/wails3@latest`)
- WebView2 (built into Windows 10+)

### Install & Run

```bash
# Clone the project
git clone <repo-url> demo01
cd demo01

# Install frontend dependencies
cd frontend && pnpm install

# Development mode (hot-reload)
cd .. && wails3 dev

# Production build
wails3 build
```

## Development Commands

### Frontend

```bash
cd frontend

# Dev server (port 9245)
pnpm dev

# Production build (type check + Vite build)
pnpm build

# Full code check
pnpm run checkall

# Individual checks
pnpm run lint:fast        # oxlint ultra-fast check (~6ms)
pnpm run lint:eslint      # ESLint check + auto-fix
pnpm run lint:prettier    # Prettier formatting
pnpm run lint:stylelint   # Stylelint CSS check
pnpm run type:check       # vue-tsc type check
```

### Backend

```bash
# Generate frontend TypeScript bindings (required after modifying Go services)
wails3 generate bindings -d frontend/bindings -clean=true -ts ./...

# Tidy Go modules
go mod tidy

# Run tests
go test ./...
```

### Build & Deploy

```bash
# Desktop build (current platform)
wails3 build

# Server mode (headless, HTTP only)
task build:server
task run:server

# Docker deployment
task setup:docker        # Build cross-compilation image (~800MB, one-time)
task build:docker        # Build server Docker image
task run:docker          # Run Docker container (port 8080)

# Cross-platform builds (requires task setup:docker first)
task build:darwin        # macOS
task build:linux         # Linux
task build:windows       # Windows
```

## Core Architecture

### System Tray

The application includes a system tray. Closing the main window hides it to the tray instead of exiting.

**Tray features**:
- **Icon & tooltip**: Uses `build/appicon.png` as the tray icon, with "demo01" hover text
- **Double-click**: Toggle main window visibility
- **Right-click menu**:
  - "Show Window" — Restore the main window (centered)
  - "Exit" — Trigger exit confirmation

**Implementation highlights** (`main.go`):

```go
// Hide to tray on window close
win.RegisterHook(wailsEvents.Common.WindowClosing, func(event *application.WindowEvent) {
    if closeConfirmed {
        return
    }
    event.Cancel()
    win.Hide()  // Cancel close, hide window instead
})

// Create tray
tray := app.SystemTray.New()
tray.SetTooltip("demo01")
tray.SetIcon(trayIcon)  // build/appicon.png embedded via embed.FS

// Double-click to toggle
tray.OnDoubleClick(func() {
    if win.IsVisible() {
        win.Hide()
    } else {
        win.Center()
        win.Show()
    }
})

// Context menu
menu := application.NewMenu()
menu.Add("Show Window").OnClick(func(ctx *application.Context) {
    win.Center()
    win.Show()
})
menu.AddSeparator()
menu.Add("Exit").OnClick(func(ctx *application.Context) {
    app.Event.Emit(events.ConfirmClose, "")
})
tray.SetMenu(menu)
```

> **Note**: The tray icon is embedded via `//go:embed build/appicon.png`. Ensure `build/appicon.png` exists.

### Backend → Frontend Communication

The project uses Wails v3's built-in mechanisms for bidirectional communication — no HTTP API boilerplate needed.

**Service Binding**: Register a Go struct as a service, and its exported methods are automatically available to the frontend.

```go
// services/greet/greet_s.go
type GreetService struct{}

func (g *GreetService) Greet(name string) string {
    return "Hello " + name + "!"
}

// Registered in main.go
application.NewService(&greet.GreetService{})
```

The frontend calls it directly with full type safety:

```typescript
// HelloWorld.vue
import { GreetService } from '../../bindings/demo01/services/greet';

GreetService.Greet(name).then((resultValue) => {
  result.value = resultValue;
});
```

**Event Push**: The backend can push data to all windows via events.

```go
// Register event type in main.go init()
application.RegisterEvent[string]("time")

// Emit current time every second
go func() {
    for {
        now := time.Now().Format(time.RFC1123)
        app.Event.Emit("time", now)
        time.Sleep(time.Second)
    }
}()
```

```typescript
// Listen on the frontend
Events.On('time', (timeValue) => {
  time.value = timeValue.data;
});
```

**Asset Embedding**: Frontend build output is embedded into the binary at compile time via `//go:embed` — no extra files to ship.

### Dev Mode Workflow

`wails3 dev` runs three sequential steps:

1. **Blocking Build**: Compiles Go code in DEV mode → `bin/demo01.exe`
2. **Start Vite**: Launches Vite dev server in background (`localhost:9245`, HMR-enabled)
3. **Run App**: Starts the desktop app, which proxies to the Vite dev server

Frontend changes take effect instantly. Go changes trigger automatic recompilation and restart.

## Code Quality

### ESLint + Oxlint Dual Checking

- **Oxlint**: Ultra-fast Rust-based linter for basic rule coverage
- **ESLint**: Deep TypeScript and Vue code quality checks
  - `@typescript-eslint` — TS rules
  - `eslint-plugin-vue` — Vue 3 best practices
  - `eslint-config-prettier` — Disables rules that conflict with Prettier

### TypeScript Strict Mode

`tsconfig.json` enables strict type checking:
- `strict: true` — Global strict mode
- `noUnusedLocals` / `noUnusedParameters` — No unused variables or parameters
- `forceConsistentCasingInFileNames` — Enforce consistent file name casing

### Pre-commit Checks

Set up a Git pre-commit hook to run checks automatically:

```bash
# Manual lint-staged run
cd frontend && pnpm run lint:lint-staged
```

## Configuration

### Wails Project Config (`build/config.yml`)

- `info` section: App metadata (name, version, company, copyright, etc.)
- `dev_mode` section: Dev behavior (log level, ignored files, watched extensions, execute steps)
- `fileAssociations` section: File type associations (optional)

After modifying the config, update build assets:

```bash
wails3 task common:update:build-assets
```

### Dev Server Port

The frontend dev server port is specified in two places:

1. `frontend/vite.config.ts` — `server.port: 9245`
2. `build/config.yml` — `VITE_PORT: 9245`

Both must be kept in sync when changed.

## Multi-Platform

The project targets the following platforms:

| Platform | Build Task | Notes |
|----------|-----------|-------|
| Windows | `task build:windows` | Produces .exe, optional NSIS installer |
| macOS | `task build:darwin` | Produces .app bundle |
| Linux | `task build:linux` | Produces binary, optional AppImage/nfpm |
| iOS | Via Xcode build | Requires macOS + Xcode |
| Android | Via Gradle build | Requires Android SDK |

## FAQ

**Q: Port 9245 is already in use after running `wails3 dev`?**
A: Kill leftover processes: `pkill -f vite && pkill -f demo01`

**Q: Frontend calls fail after modifying Go code?**
A: Regenerate bindings: `wails3 generate bindings -d frontend/bindings -clean=true -ts ./...`

**Q: TypeScript reports a `moduleResolution` error?**
A: This project uses TS 6.0 — `moduleResolution` must be set to `"Bundler"` (not `"Node"`).

**Q: How do I add a new backend service?**
A: Create a new package under `services/` → implement the struct and methods → register it in `main.go`'s `Services` list → run `wails3 generate bindings`.
