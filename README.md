# kk_scheduler

A job scheduling system based on cron and gRPC.

Users register services (gRPC servers), add jobs with cron specs, and the scheduler triggers jobs at scheduled times via gRPC calls.

[![Ask DeepWiki](https://deepwiki.com/badge.svg)](https://deepwiki.com/cruvie/kk_scheduler)

## Features

- Cron-based job scheduling with gRPC triggers
- Web UI for managing services, jobs, tasks, and logs
- Pluggable storage backend
- gRPC + HTTP API for programmatic access

## Screenshots

<table>
  <tr>
    <td><img src="https://github.com/cruvie/kk_scheduler/blob/main/readme/service-list.png?raw=true" alt="service-list"/></td>
    <td><img src="https://github.com/cruvie/kk_scheduler/blob/main/readme/job-list.png?raw=true" alt="job-list"/></td>
  </tr>
  <tr>
    <td><img src="https://github.com/cruvie/kk_scheduler/blob/main/readme/task-list.png?raw=true" alt="task-list"/></td>
    <td><img src="https://github.com/cruvie/kk_scheduler/blob/main/readme/task-log.png?raw=true" alt="task-log"/></td>
  </tr>
</table>

## Repository Layout

```text
.
├── go.mod             # Single Go module: github.com/cruvie/kk_scheduler
├── go.sum             # Go dependency checksums
├── src_go/            # Go server and kk_scheduler SDK
├── src_ui/            # Nuxt client (Vite+ toolchain) and generated TypeScript protocol code
├── src_proto/         # Shared protocol sources for Go and TypeScript
├── src_image/         # Dockerfile, Compose file, and image build scripts
├── example/           # Deployment example using the published image
└── justfile           # Workspace command entry point
```

## System Design

```mermaid
graph TB
    U[SDK RPCClient]
    W[Web UI]

    subgraph kk_scheduler
        C[API Handlers]
        G[Global Client]
        F[Cron Scheduler]
        C -- Update Job --> F
    end

    subgraph App
        A[kk_scheduler Client server]
        A2[User Jobs]
        A -- Trigger --> A2
    end

    subgraph Storage Layer
        J[Store Interface]
        I[Default Postgres Store]
    end

    U -- Get/Put/Enable/Trigger Job/Service --> C
    W -- Get/Put/Enable/Trigger Job/Service --> C
    C --> G
    F --> G
    G -- RPC Trigger --> A
    G <-- Get/Put --> J
    J --> I
```

## Deploy

### Run the published image

```shell
git clone https://github.com/cruvie/kk_scheduler.git
cd kk_scheduler/example
docker compose up -d
```

Visit <http://localhost:8668> after startup. You can change the image tag in `example/docker-compose.yml` to use a specific release.

To stop the stack:

```shell
docker compose down
```

### Build and run from source

Install Just, Docker with Compose and Buildx, and Node.js with npm. From the repository root, run:

```shell
just image up
```

This builds the Nuxt web client and the Go image. Open <http://localhost:8668> after startup. To stop the local stack:

```shell
just image down
```

## Development Commands

```shell
just --list
just proto check
just proto generate
just go test
just go lint
just ui check
just ui build
```

Modify protocols only in `src_proto/`. Generated Go and TypeScript code is written to `src_go/gen/kk_scheduler/` and `src_ui/gen/`, respectively. The web client talks to the server through ConnectRPC (`connect-go` + `@connectrpc/connect-web`) on the HTTP port (default `8667`); native gRPC on the gRPC port (default `8666`) stays available for SDK clients and job triggers.

The web client is a Nuxt app whose developer toolchain is unified by [Vite+](https://viteplus.dev/): `vp check` / `vp lint` / `vp fmt` (or `just ui check`) run formatting, linting and type checks, while `vp run dev` / `vp run build` drive the Nuxt scripts. Nuxt keeps the framework config in `nuxt.config.ts`.

The Go server can also run directly when a local Postgres instance is available:

```shell
just go run
```

The server reads `config.toml` from its working directory (`src_go/config.toml` by default).

## Usage

### 1. Install

```shell
go get github.com/cruvie/kk_scheduler@latest
```

### 2. Implement trigger server

Run a gRPC server that implements `kk_scheduler.UnimplementedKKScheduleTriggerServer`.

See [client_server_test.go](https://github.com/cruvie/kk_scheduler/blob/main/src_go/internal/scheduler_test/client_server_test.go)

### 3. Register service and job

Put a service and job into kk_scheduler, then enable the job.

See [readme_test.go](https://github.com/cruvie/kk_scheduler/blob/main/src_go/internal/scheduler_test/readme_test.go)

## Contribute

### Provide more test cases

Any test case PR is welcome.

### Support more storage engines

kk_scheduler uses Postgres as default storage engine, but any storage engine that implements [StoreDriver](https://github.com/cruvie/kk_scheduler/blob/main/src_go/internal/store_driver/driver.go) can be used.

1. Create a `store_xxxx.go` in `src_go/internal/store_driver/` like [postgres.go](https://github.com/cruvie/kk_scheduler/blob/main/src_go/internal/store_driver/postgres.go)
2. Register it in `NewStoreDriver()` in [driver.go](https://github.com/cruvie/kk_scheduler/blob/main/src_go/internal/store_driver/driver.go)
3. Add config field in [config.go](https://github.com/cruvie/kk_scheduler/blob/main/src_go/internal/g_config/config.go) and [config.toml](https://github.com/cruvie/kk_scheduler/blob/main/src_go/config.toml)

### Improve readme doc and code comments

### Web UI improvements

# TODO

- [ ] support authentication
- [ ] record operation for events(update/trigger)
