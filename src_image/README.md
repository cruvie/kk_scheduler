# Container Images

This directory contains the Dockerfile, Compose orchestration, and build scripts for the Go server and the Nuxt web client. The image bundles the compiled Go binary together with the static Nuxt SPA, served by the Go web server on port `8668`.

```text
src_image/
├── Dockerfile        # Go server + static Nuxt client image
├── build_image.sh    # Build the UI, then the local image
└── compose/          # Local server, Postgres, and web orchestration
```

## Local Startup

Install Just, Docker with Compose and Buildx, and Node.js with npm. From the repository root, run:

```shell
just image up
```

Open <http://localhost:8668> after startup. The image build runs `npm run build` in `src_ui` first, then packages `src_ui/.output/public` into the image.

Stop the services with:

```shell
just image down
```

## Individual Builds

```shell
just image build-ui
just image build-go
```

The image build context is always the repository root, so the Dockerfile can reference `go.mod`, `go.sum`, `src_go/`, and `src_ui/` directly.
