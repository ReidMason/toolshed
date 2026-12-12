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
| `DATABASE_URL` | unset | Postgres connection string for Files, Snippets, Imports and Culling; unset keeps them in memory |
| `S3_ENDPOINT` | unset | `host:port` of an S3-compatible service; unset keeps Files in memory |
| `S3_BUCKET` | | Bucket for Files (created if missing); required with `S3_ENDPOINT` |
| `S3_ACCESS_KEY` / `S3_SECRET_KEY` | | Credentials; required with `S3_ENDPOINT` |
| `S3_REGION` | | Optional region |
| `S3_USE_SSL` | `false` | `true` to use https |
| `MEDIA_DIR` | unset | Directory Camera Ingester Media is stored in (mount a volume here); unset keeps Media in memory |
| `DATA_DIR` | unset | Existing directory mounted as the data volume; unset hides the Culling Tool |
| `BURST_GAP` | `2s` | Longest capture-time gap between neighbouring Photos in one Burst |
| `MERGE_WINDOW` | `10s` | Longest pause between Bursts that can still merge into one Cluster |
| `SIMILARITY_CUTOFF` | `12` | Most bits (0 to 64) two Bursts' similarity signatures may differ by and still merge; lower is stricter |

## Data directory

`DATA_DIR` is the one mount point for any Tool that needs disk. Each Tool owns a subdirectory named after it, created on startup. Culling uses `culling/incoming` (drop photos here), `culling/selected` (copies of Picks) and `culling/cache` (disposable previews). Mount one volume, for example `- toolshed-data:/data` with `DATA_DIR: /data`, as in `compose.yaml`.

There is no in-app authentication.
