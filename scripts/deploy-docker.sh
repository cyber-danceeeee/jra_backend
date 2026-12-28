#!/usr/bin/env bash
set -euo pipefail

cd "$(dirname "$0")/.."

if [[ ! -s scripts/jra.sql ]]; then
  echo "Missing scripts/jra.sql. Copy the MySQL 8 dump here before deployment." >&2
  exit 1
fi

compose_dir=deployments/docker-compose
env_file="$compose_dir/.env"
if [[ ! -f "$env_file" ]]; then
  umask 077
  if ! command -v openssl >/dev/null 2>&1; then
    echo "openssl is required to generate database passwords." >&2
    exit 1
  fi
  cat > "$env_file" <<EOF
MYSQL_DATABASE=jra
MYSQL_USER=jra_app
MYSQL_PASSWORD=$(openssl rand -hex 24)
MYSQL_ROOT_PASSWORD=$(openssl rand -hex 24)
EOF
  echo "Created $env_file with new MySQL credentials."
fi

if docker compose version >/dev/null 2>&1; then
  compose=(docker compose)
elif command -v docker-compose >/dev/null 2>&1; then
  compose=(docker-compose)
else
  echo "Docker Compose is required." >&2
  exit 1
fi

cd "$compose_dir"
"${compose[@]}" config --quiet
"${compose[@]}" up -d mysql
mysql_ready=false
for attempt in {1..30}; do
  if "${compose[@]}" exec -T mysql sh -c 'MYSQL_PWD="$MYSQL_PASSWORD" mysql -u "$MYSQL_USER" "$MYSQL_DATABASE" -Nse "SELECT 1"' >/dev/null 2>&1; then
    mysql_ready=true
    break
  fi
  sleep 2
done
if [[ "$mysql_ready" != true ]]; then
  echo "MySQL did not become ready" >&2
  exit 1
fi
"${compose[@]}" exec -T mysql sh -c 'MYSQL_PWD="$MYSQL_PASSWORD" exec mysql -u "$MYSQL_USER" "$MYSQL_DATABASE"' < ../../database/007_admin.sql
"${compose[@]}" up -d --remove-orphans
echo "Deployment started. Run 'make docker-credentials' from the backend directory to view the MySQL credentials."
