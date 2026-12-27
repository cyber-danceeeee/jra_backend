#!/bin/bash
set -e
if [ -f .env.local ]; then
    set -a
    . ./.env.local
    set +a
fi
go run ./cmd/create-demo-user
