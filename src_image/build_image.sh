#!/usr/bin/env bash

set -euo pipefail

root_dir="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
goversion="${GOVERSION:-1.27.0}"
tag="${TAG:-local}"
image="${IMAGE:-cruvie/kk_scheduler:${tag}}"

(
  cd "${root_dir}/src_ui"
  npm run build
)

docker buildx build --load \
  --build-arg "GOVERSION=${goversion}" \
  -t "${image}" \
  -f "${root_dir}/src_image/Dockerfile" \
  "${root_dir}"
