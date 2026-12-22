# Turbo Graphics v0.17.0

This directory contains the Go sources needed by Gotris from `github.com/cliffom/turbo-graphics` v0.17.0, distributed under the included MIT license.

The local change in `window.go` adds an optional `WindowOptions.CloseHandler`. It intercepts Escape, Command-W on macOS and native window close requests before the default termination path. Gotris can then display a confirmation and return false from its fixed update only after the player accepts. Other callers keep the original behavior.

Run `go test ./...` from this directory to check the callback in `close_test.go`. When an upstream release supports this behavior, update the dependency and remove the version-specific replacement in the root `go.mod` and this directory.
