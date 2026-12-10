# Go Rules

- Inherit the root `AGENTS.md`. This directory contains the Go server and the `kk_scheduler` SDK.
- The only `go.mod` and `go.sum` files are at the repository root; do not add other Go modules, `replace` directives, or a `go.work` file.
- Protocol sources live in `src_proto`. Generated Go files are maintained in `gen/kk_scheduler`; the hand-written helpers that add methods to generated types (`Base.go`, `Error.go`, `Util.go`) live beside them in the same package, while the TaskExecutor SDK lives in `kk_scheduler`.
- Keep generated code exactly as emitted by the generator and do not edit it manually. Write hand-written explanatory comments in English.
- Do not commit or print configuration secrets or real credentials. Tests must not touch real production data.
- After changing hand-written code, first run `go test -run '^$' ./...` to verify compilation, then run the full `go test ./...` and `just lint` as needed.
- Run the server from this directory with `just go run`; it reads `config.toml` from the current working directory.
