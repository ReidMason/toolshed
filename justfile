devkit := "v1.1.0"

build:
    go build -ldflags "-X main.version=$(git describe --tags --always --dirty)" -o bin/toolshed ./cmd/toolshed

test:
    go test ./...

check *args:
    go run github.com/ReidMason/devkit/cmd/check@{{devkit}} {{args}}
