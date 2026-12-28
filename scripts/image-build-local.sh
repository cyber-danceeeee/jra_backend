#!/usr/bin/env bash
set -euo pipefail

server_name=jra
image_name=jra/jra:latest
build_dir=scripts/build

cleanup() {
  rm -f "$build_dir/$server_name"
}
trap cleanup EXIT

mv "cmd/$server_name/$server_name" "$build_dir/$server_name"
docker build -f "$build_dir/Dockerfile" -t "$image_name" "$build_dir"
