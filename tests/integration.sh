#!/usr/bin/env bash
#set -e
# Simple integration script: build and start compose stack, wait for health, check endpoints, then tear down.
ROOT_DIR="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT_DIR" || exit 1

echo "Bringing up compose stack..."
docker compose up --build -d

echo "Waiting for nginx to become healthy..."
for i in {1..30}; do
  status=$(docker inspect --format='{{json .State.Health.Status}}' unix_ipc_demo_nginx 2>/dev/null || echo null)
  if [[ "$status" == '"healthy"' ]]; then
    echo "nginx healthy"
    break
  fi
  echo "waiting... ($i)"
  sleep 1
done

echo "Querying /api/time"
curl -sS http://localhost:8080/api/time || true

echo "Tearing down"
docker compose down
