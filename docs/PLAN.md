# Toolshed

A self-hosted web UI that collects small utilities too minor to be standalone apps: percentage calculator, local-network file upload, scratchpad, todo lists, notes, and similar.

Audience: me, and occasionally someone in my household. Runs in a homelab on Kubernetes (Talos).

## Goals

- Cheap to add a tool: a new tool is a new folder, with minimal edits elsewhere.
- Trivial to self-host: one Go binary, one container, backed by existing Postgres.

## Risks

- Scope creep into many half-finished tools. Mitigated by keeping the add-a-tool cost low.

## Stack

- Backend: Go. Serves the API and the built React app via `go:embed`.
- Frontend: React (Vite).
- Database: existing homelab Postgres. Own database and role for this app. `pgx` driver, `goose` or `golang-migrate` for migrations.
- File storage: S3-compatible object storage via RustFS (1.0.x), deployed in-cluster for application use (homelab issue: deploy in-cluster RustFS). Own bucket and scoped access key. Accessed through a small storage interface so the backend can be swapped (e.g. Garage). The NAS RustFS instance stays reserved for critical data such as Terraform state.
- Auth: no in-app auth for now (no login, sessions or OIDC in the app). If needed, add at the ingress (basic auth, Authelia, or oauth2-proxy).
- Deploy: single container on Kubernetes (Talos) using the homelab `service` chart, with an ExternalSecret (Vault) for DB and S3 credentials. Auth, if wanted, via Authentik forward auth on the ingress.

## Architecture

One application and one deployable. Not micro frontends: no independently built or deployed bundles.

```
web/
  src/
    shell/        nav, routing, layout, tool registry
    components/   shared UI (Button, Card, Modal)
    lib/          shared utilities (formatting, hooks, API client)
    tools/
      percent-calc/     frontend only
      files/
        manifest.ts
        ui/
internal/
  config/         environment configuration
  adapters/
    http/         HTTP server, embeds web build, mounts tool routes, tool handlers
      tools.go    lists backend tools to register
    postgres/     pgx repositories + migrations, one package per tool
    s3/           S3 ObjectStore
  tools/
    files/        domain types, services, ObjectStore/Repository interfaces
```

### Tool registration

Frontend: each tool folder exports a manifest.

```ts
export default {
  id: "percent-calc",
  name: "Percentage Calculator",
  icon: Percent,
  route: "/percent",
  component: PercentCalc,
}
```

The shell globs manifests at build time (Vite `import.meta.glob`) and builds the nav, routes, and home grid from them.

Backend: Go cannot glob-discover packages. Each backend tool exposes an HTTP adapter with `Register(mux)` and is listed in `internal/adapters/http/tools.go` (one line per tool, or generated). Routes mount under `/api/<id>`.

Client-only tools need no backend change.

### Rules

- Frontend dependencies point one way: `tools/` may import `components/` and `lib/`, never the reverse.
- Tools do not import each other, on either side.
- Keep a component inside its tool until a second tool needs it, then promote it to `components/`.
- Each backend tool owns its own tables and migrations.

## Initial tools

1. Percentage calculator (client-only)
2. File upload / local-network sharing
3. TBD (candidates: shared scratchpad/clipboard, todos, unit converter)

## Naming

Currently "Toolshed". Alternatives considered: Handy, Kit, Sundry, Junk Drawer, Workbench, Pantry, Cubby, Pocketknife.

## Open questions

- Third tool.
