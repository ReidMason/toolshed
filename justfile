devkit := "v3"

dev:
    #!/usr/bin/env bash
    set -euo pipefail
    trap 'kill 0' EXIT
    go run ./cmd/toolshed &
    pnpm --dir web dev &
    wait

build:
    pnpm --dir web install --frozen-lockfile
    pnpm --dir web build
    go build -ldflags "-X main.version=$(git describe --tags --always --dirty)" -o bin/toolshed ./cmd/toolshed

test:
    go test ./...
    pnpm --dir web test

check *args:
    go run github.com/ReidMason/devkit/v3/cmd/check@{{devkit}} {{args}}

generate:
    pnpm --dir web install --frozen-lockfile
    pnpm --dir web generate
