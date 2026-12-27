#!/usr/bin/env bash
set -euo pipefail

server_name=jra
image_name=jra/jra:latest
build_dir=scripts/build

cleanup() {
  rm -f "$build_dir/$server_name"
  rm -rf "$build_dir/configs"
}
trap cleanup EXIT

mv "cmd/$server_name/$server_name" "$build_dir/$server_name"
mkdir -p "$build_dir/configs"
cp "configs/$server_name.yml" "$build_dir/configs/"
docker build -f "$build_dir/Dockerfile" -t "$image_name" "$build_dir"
