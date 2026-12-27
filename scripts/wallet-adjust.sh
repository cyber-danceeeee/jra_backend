#!/bin/bash
set -e
if [ -f .env.local ]; then
    set -a
    . ./.env.local
    set +a
fi
go run ./cmd/wallet-adjust --direction="$1" --amount="$2"
