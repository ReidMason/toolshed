# Toolshed

A self-hosted web app that collects small utilities too minor to be standalone apps. One Go binary serves the API and the embedded React UI. See [GLOSSARY.md](GLOSSARY.md), [docs/PLAN.md](docs/PLAN.md) and [docs/adr/](docs/adr/).

## Run

Requires Go, Node with pnpm, and [just](https://github.com/casey/just).

```sh
just dev     # Go server and Vite dev server together
just build   # production binary with the embedded UI
just test
just check   # same gate as CI (needs Docker running)
```

Or run the container image on port 8080.

## Configuration

| Variable     | Default | Description                     |
| ------------ | ------- | ------------------------------- |
| `LISTEN_ADDR` | `:8080` | Address the HTTP server listens on |
| `LOG_LEVEL`  | `info`  | `debug`, `info`, `warn` or `error` |
| `LOG_FORMAT` | `text`  | `text` or `json`                |
| `DATABASE_URL` | unset | Postgres connection string for the Files tool; unset keeps Bundles in memory |

There is no in-app authentication.
