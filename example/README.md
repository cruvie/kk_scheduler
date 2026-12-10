# Deployment Example

This directory runs the published image together with its Postgres backend.

```shell
cd example
docker compose up -d
```

Open <http://localhost:8668> after startup. You can change the image tag in `example/docker-compose.yml` to use a specific release.

To build and run the local source instead, use `just image up` from the repository root.
