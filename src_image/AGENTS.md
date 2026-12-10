# Image Rules

- Inherit the root `AGENTS.md`. This directory contains the Dockerfile, Compose file, and image build scripts for the Go server and the Nuxt web client.
- The image build context is always the repository root, so all paths must be resolved from the repository root.
- Never embed real credentials in images. Example configuration may use local development defaults only.
- The single application image serves the built Nuxt SPA from the Go web server, so build the UI (`cd src_ui && npm run build`) before building the image; `just image build` and `just image up` handle this ordering. The UI output is read from `src_ui/.output/public`.
- After changes, at minimum run `docker compose -f src_image/compose/docker-compose.yml config`; run `just image up` when startup verification is needed.
