#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."
env_file=deployments/docker-compose/.env
if [[ ! -f "$env_file" ]]; then
  echo "No Docker MySQL credentials yet. Run make run-docker first." >&2
  exit 1
fi

read_value() {
  local key="$1"
  local value
  value=$(sed -n "s/^${key}=//p" "$env_file" | head -n 1)
  if [[ -z "$value" ]]; then
    echo "Missing $key in $env_file" >&2
    exit 1
  fi
  printf '%s' "$value"
}

database=$(read_value MYSQL_DATABASE)
user=$(read_value MYSQL_USER)
password=$(read_value MYSQL_PASSWORD)
root_password=$(read_value MYSQL_ROOT_PASSWORD)

printf 'Host: 127.0.0.1\nPort: 13306\nDatabase: %s\nApplication user: %s\nApplication password: %s\nRoot user: root\nRoot password: %s\n' \
  "$database" "$user" "$password" "$root_password"
printf 'Backend DSN inside Docker: %s:%s@(mysql:3306)/%s?parseTime=true&loc=Local&charset=utf8mb4\n' \
  "$user" "$password" "$database"
printf 'Backend DSN on host: %s:%s@(127.0.0.1:13306)/%s?parseTime=true&loc=Local&charset=utf8mb4\n' \
  "$user" "$password" "$database"
