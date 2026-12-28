#!/usr/bin/env bash
set -euo pipefail

backend_dir=/opt/jra_backend/jra_backend
frontend_dir=/opt/jra_front/jra_front
web_root=/www/wwwroot/jra.tophone.cc
state_dir=/var/lib/jra-deploy

mkdir -p "$state_dir"
exec 9>"$state_dir/deploy.lock"
flock -n 9 || exit 0

if [[ ! -d "$frontend_dir/.git" ]]; then
    mkdir -p "$(dirname "$frontend_dir")"
    git clone --branch main --single-branch git@github.com:cyber-danceeeee/jra_front.git "$frontend_dir"
fi

update_repo() {
    local directory="$1"
    if [[ -n "$(git -C "$directory" status --porcelain)" ]]; then
        echo "Refusing to deploy with local changes in $directory" >&2
        exit 1
    fi
    git -C "$directory" fetch --quiet origin main
    git -C "$directory" merge --ff-only origin/main
}

update_repo "$backend_dir"
update_repo "$frontend_dir"

backend_commit=$(git -C "$backend_dir" rev-parse HEAD)
frontend_commit=$(git -C "$frontend_dir" rev-parse HEAD)
backend_previous=$(cat "$state_dir/backend.commit" 2>/dev/null || true)
frontend_previous=$(cat "$state_dir/frontend.commit" 2>/dev/null || true)

if [[ "$backend_commit" != "$backend_previous" ]]; then
    echo "Deploying backend $backend_commit"
    (cd "$backend_dir" && go test ./internal/nacosconfig ./internal/admin ./internal/client ./internal/wallet && make run-docker)
    backend_ready=false
    for attempt in {1..30}; do
        if curl --fail --silent --max-time 2 http://127.0.0.1:8080/health >/dev/null; then
            backend_ready=true
            break
        fi
        sleep 2
    done
    if [[ "$backend_ready" != true ]]; then
        echo "Backend health check did not recover after deployment" >&2
        exit 1
    fi
    printf '%s\n' "$backend_commit" > "$state_dir/backend.commit"
fi

if [[ "$frontend_commit" != "$frontend_previous" ]]; then
    echo "Deploying frontend $frontend_commit"
    (cd "$frontend_dir" && npm ci && node --test tests/*.test.js tests/*.test.mjs && npm run build)
    test -s "$frontend_dir/dist/index.html"
    rsync -a --chown=www:www "$frontend_dir/dist/" "$web_root/"
    printf '%s\n' "$frontend_commit" > "$state_dir/frontend.commit"
fi

echo "JRA deployment current: backend=$backend_commit frontend=$frontend_commit"
