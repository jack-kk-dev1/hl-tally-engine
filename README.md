# hl-tally-engine

Harborline Logistics container tally service. This is the **GH-500 course starter repository** for the Go and CodeQL build-mode labs.

> **Warning: this code is vulnerable on purpose.** It exists so that code scanning has something to find. Never deploy it and never copy its patterns into real projects.

## The build twist

The `Version` constant is produced by `go generate` (see `internal/buildinfo/buildinfo.go`) and the generated file is not committed. A plain `go build ./...` therefore fails until you generate first:

```bash
go generate ./...
go build ./...
go test ./...
```

This is what makes the repository useful for comparing CodeQL `autobuild` with `manual` build mode. The CI workflow in `.github/workflows/ci.yml` shows the working build commands.

## Layout

| Path | Purpose |
|---|---|
| `cmd/tally/` | HTTP service with a few deliberately unsafe handlers |
| `internal/buildinfo/` | Declares the `go generate` step |
| `tools/genbuildinfo/` | Generator that writes the version file |
| `manifests/` | Sample manifest files served by the service |
| `.github/workflows/ci.yml` | Plain CI workflow |

## Use in the labs

Create your own copy with **Use this template > Create a new repository**, choose your lab organization as the owner, and keep the repository name `hl-tally-engine`. Each lab tells you what to do next.
