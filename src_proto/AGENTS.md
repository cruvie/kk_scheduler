# Protocol Rules

- Inherit the root `AGENTS.md`. This directory contains protocol sources shared by the Go server and the Nuxt client.
- Keep the existing proto package (`kk_scheduler`) and `go_package` (`github.com/cruvie/kk_scheduler/src_go/kk_scheduler`). Do not restore a vendor directory.
- Preserve existing field numbers to avoid breaking the established gRPC wire protocol.
- Write hand-written protocol comments in English. Keep generated code exactly as emitted by the generator and do not edit generated files manually.
- Generated output is written to `src_go/gen/kk_scheduler` (Go) and `src_ui/gen` (TypeScript). After changing protocols, run `just proto generate`.
