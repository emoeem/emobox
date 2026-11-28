# emobox architecture

## Product shape

emobox is a single-host management panel for sing-box. The repository contains
one Go HTTP service and one Vue 3 dashboard. The production UI is built by
Vite and embedded into the Go executable with `go:embed`; there is no
production dependency on the former Python `sing-box-panel` service or a
separate React application.

## Runtime topology

```text
Browser
  │ same-origin HTTP
  ▼
emobox (Go, normally 127.0.0.1:9096)
  ├─ /api/*       authenticated management API
  ├─ static UI    embedded Vite dist; optional ui_dir override
  ├─ settings     panel config, token and state directory
  ├─ singbox      validate → backup → atomic replace → reload/restart
  │               → health check → rollback
  ├─ subs         subscription fetch/parse/apply and scheduler
  ├─ systemd      sing-box service lifecycle and health checks
  ├─ ebpf         per-application policy integration
  ├─ history      traffic/system history sampler
  ├─ dnslog       journal-backed DNS query records
  ├─ dnsprobe     upstream DNS latency probes
  ├─ geoip        local MaxMind database lookups
  └─ clashapi     loopback Clash API proxy/client
       │
       ├─ sing-box config file
       ├─ systemd / sing-box executable
       └─ sing-box Clash API (default http://127.0.0.1:9090)
```

The dependency graph is assembled in `backend/internal/bootstrap`. Both the
production entry point and tests should use this builder so optional
subsystems are wired consistently.

## Backend modules

| Package | Responsibility |
| --- | --- |
| `cmd/emobox` | CLI flags, process lifecycle, HTTP server |
| `internal/httpapi` | API routes, token authentication, static UI |
| `internal/settings` | panel settings, token lifecycle, sing-box config access |
| `internal/singbox` | config validation, backups, apply/reload/rollback |
| `internal/subs` | subscription persistence, fetching, parsing and scheduling |
| `internal/systemd` | service status, reload/restart and health checks |
| `internal/ebpf` | eBPF policy model and config integration |
| `internal/history` | persisted samples and background sampler |
| `internal/dnslog`, `internal/dnsprobe` | DNS query history and upstream probes |
| `internal/geoip` | local MMDB lookup |
| `internal/clashapi` | Clash API requests |
| remaining `internal/*` | profiles, nodes, policy, notifications, system proxy and host utilities |

The Go module deliberately keeps dependencies small. Before adding a package,
check whether the standard library or an existing dependency already covers
the use case.

## Frontend

`ui/` is a Vue 3 + TypeScript + Vite application based on the
[zashboard](https://github.com/Zephyruso/zashboard) codebase. Vue Router
provides navigation with lazy-loaded route components; ECharts provides charts.
The upstream baseline and local synchronization notes live in
`ui/UPSTREAM.md`.

The frontend uses Vue Router for navigation and talks to emobox's same-origin
`/api/*` routes for privileged panel operations. It also talks to the sing-box
native/Clash APIs where the feature requires it; those API connections and
their authentication/configuration remain separate from emobox's own token.

## Configuration and state

- Panel configuration defaults to `/etc/emobox/panel.json`.
- The state directory is restricted to mode `0700`; the panel token is stored
  under `state_dir/token` with mode `0600`, unless `PANEL_TOKEN` is supplied.
- The sing-box configuration path defaults to
  `/etc/sing-box/config.json`.
- Runtime state defaults to `/var/lib/emobox`.
- Config backups are stored in a sibling `backups/` directory. The directory
  and backup files are private because backups contain secrets.
- The default listener is `127.0.0.1:9096`. Changing the listen address can
  expose privileged management APIs to other machines.

## Build and release

The supported local build sequence is:

1. `cd ui && pnpm install --frozen-lockfile && pnpm lint && pnpm type-check && pnpm build`
2. Stage `ui/dist/` into `backend/internal/httpapi/embed_ui/dist/`.
3. `cd backend && go vet ./... && go test ./... && go build ./cmd/emobox`

`make all` orchestrates UI staging and backend checks/build. CI validates the
frontend without modifying source files, transfers the built UI artifact to
the backend job, builds the production binary with the real dashboard embedded,
and smoke-tests the HTTP server and embedded index page.

## Operational boundaries

emobox is currently a Linux/sing-box host management service. systemd,
filesystem paths, eBPF integration and the sing-box executable are host
interfaces, not portable abstractions. The HTTP server uses read-header,
request-body and idle timeouts; long-lived streaming endpoints are why a global
write timeout is not configured.
