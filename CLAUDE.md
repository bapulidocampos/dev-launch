# CLAUDE.md

Context guide for Claude Code when working in this repo. Read it before proposing architecture changes.

## Project name

**dev-launch**. When generating package names, the Go module (`go.mod`), internal Go imports (`dev-launch/...`), or the README title, use `dev-launch` consistently. Do not include a personal GitHub username in the Go module path. Internal command/CLI names can be abbreviated later (`devlaunch`, `dl`), but the product and repo name is `dev-launch`.

## What this project is

**dev-launch**: a local developer experience tool. It lets you define "projects" made up of several microservices (name, path, command) and launch/stop them with one click, instead of opening N terminals manually. Think of it as a lightweight orchestrator for local dev processes (`npm start`, `ng serve`, `go run`), **not** a replacement for Docker Compose, Kubernetes, or deployment tools (Terraform, Kamal, etc.). Its niche is "how do I start coding in 3 seconds", not "how do I deploy to production".

## Stack

- **Backend**: Go (no heavy frameworks). Router: `gin` (`github.com/gin-gonic/gin`). CORS: `gin` built-in middleware.
- **Frontend**: Angular standalone components + Angular Material. HTTP via `ProjectService` (`HttpClient`).
- **Persistence**: plain `config.json` on the backend (no database). `sync.RWMutex` for concurrent access.
- **Communication**: REST for now. WebSocket will be added for real-time logs (see roadmap).

## Folder structure (monorepo)

```
dev-launch/
├── README.md
├── LICENSE
├── .gitignore
├── backend/
│   ├── main.go
│   ├── go.mod / go.sum
│   ├── config.example.json   # never commit the real config.json (personal paths)
│   ├── handlers/              # HTTP handlers, entry layer
│   ├── core/                  # actual logic: project management, process execution, logs
│   └── models/                # shared structs: Project, Service, RunningService
└── frontend/
    ├── src/app/
    │   ├── app.component.ts/html/css
    │   ├── models/project.model.ts
    │   └── services/project.service.ts
    └── ...
```

**Important**: do not introduce DDD/hexagonal (`domain/`, `application/`, `infrastructure/`) yet. The domain is simple (2-3 entities, no complex business rules). Use simple layering (`handlers/core/models`). Only migrate to hexagonal once CLI + natural language + remote SSH target are added (see roadmap) — at that point `core/` is a natural candidate to become the isolated domain.

## Code conventions

- Variable/function/type names in English. Console logs and comments can stay in Spanish if that matches existing code, but prefer English going forward for a public repo.
- Go structs with explicit JSON tags (`json:"name"`), following the style already used in `models`.
- Angular: standalone components, `inject()` instead of constructor injection where that pattern is already used (see `ProjectService`).
- Do not use `localStorage`/`sessionStorage` in the frontend.
- Keep `config.json` out of git (`.gitignore`); only commit `config.example.json` with placeholder paths.

## Current data model

```go
type Service struct {
    Name    string
    Path    string
    Command string
    Enabled bool
}

type Project struct {
    Name     string
    BasePath string
    Services []Service
}
```

This will be extended (see roadmap) with `Status`, `PID`, and eventually `EnvVars` and `Target` (local vs SSH). Don't break compatibility with existing `config.json` files without a simple migration plan (schema version or sensible defaults for new fields).

## Roadmap (priority order — do not skip steps)

1. **Controlled process execution**: replace opening an external terminal (`osascript`/`cmd`/`gnome-terminal`) with a direct `exec.Command` from Go, capturing `Stdout`/`Stderr` via pipes. This is a prerequisite for everything below.
2. **Real service stop/kill**: endpoint to kill the process by PID. Doesn't exist today — the biggest current gap.
3. **Centralized logs via WebSocket**: each stdout/stderr line tagged with service name + timestamp, streamed live to the frontend.
4. **Angular log panel with filters**: single feed, color-coded per service, checkboxes to show/hide services.
5. **Real service status**: `starting/running/stopped/error` based on whether the process is actually alive, not "assumed" at launch time. Detect ports already in use before relaunching.
6. **Open in Cursor** becomes a secondary/optional action, no longer part of the mandatory launch flow.

Out of scope for now (do not propose implementing unless explicitly asked): natural language CLI, saved service profiles/combos, per-service environment variables, remote SSH target, AWS/GCP/Azure integration, blue-green deployment. These ideas have been evaluated and deliberately deferred past the MVP.

## What NOT to do

- Don't add Docker/Kubernetes to the core — the project's differentiator is running native processes with hot reload, no container overhead.
- Don't add cloud integrations (AWS/GCP/Azure) — out of scope for this project's niche (local dev experience, not infrastructure/deployment).
- Don't over-architect with layers/interfaces that only have one implementation "just in case".
- Don't break the current terminal-opening flow without having its replacement (controlled execution + logs) working first.

## When proposing changes

- Prioritize what's in the roadmap, in order. If a requested task isn't in the roadmap or in "out of scope", ask before assuming it's a priority.
- Changes to the data model (`Project`/`Service`) must keep compatibility with existing `config.json` files, or propose a simple migration.
- This is a public project in progress (side project, potentially open source) — keep the README and `config.example.json` up to date whenever the config format changes.
