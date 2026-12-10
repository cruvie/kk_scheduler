# Project Organization Rules

## Project Boundaries

- The repository is divided into `src_go`, `src_ui`, `src_proto`, and `src_image`; the root `example/` directory provides a deployment example.
- `src_go` contains the existing Go server and the `kk_scheduler` SDK. The only `go.mod` and `go.sum` files are at the repository root, and the module path is `github.com/cruvie/kk_scheduler`.
- `src_ui` contains the Nuxt client; its developer toolchain is unified by Vite+. Package configuration and build output stay in this directory.
- `src_proto` contains protocol sources shared by Go and TypeScript. Generated Go code is written to `src_go/gen/kk_scheduler` and generated TypeScript to `src_ui/gen`.
- `src_image` contains the Dockerfile, Compose file, and image build scripts.
- The root contains workspace entry points, documentation, shared repository rules, and the only Go module definition. Do not add a second top-level frontend project.

## Change Principles

- Do not make unrelated changes to existing business code or interface behavior. After directory migrations, preserve imports, field numbers, gRPC service paths, and build entry points.
- Write new explanatory comments in English. Keep generated code exactly as emitted by the generator; do not edit it manually.
- Do not keep migration backups, duplicate project entry points, or temporary scaffolding.
- Dangerous operations still require explicit confirmation. Tests must not touch real production data.

## Validation

- After Go changes, run `just go test`; run `just go lint` when necessary.
- After `src_ui` changes, run `just ui check`; run `just ui build` when the build output is needed.
- After protocol changes, run `just proto check`; run `just proto generate` when generated code must be updated.
