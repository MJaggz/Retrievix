#!/usr/bin/env sh
set -eu

project="retrievix-smoke"
compose="docker compose -p $project -f deploy/docker-compose.yml"
cleanup() {
  $compose down >/dev/null 2>&1 || true
}
trap cleanup EXIT

$compose up -d --build
for attempt in $(seq 1 30); do
  if curl --fail --silent http://127.0.0.1:8080/api/v1/health >/dev/null && \
     curl --fail --silent http://127.0.0.1:3000/ >/dev/null; then
    break
  fi
  if [ "$attempt" = 30 ]; then
    echo "containers did not become healthy" >&2
    $compose ps
    exit 1
  fi
  sleep 2
done

body="container persistence smoke $(date +%s)"
curl --fail --silent -X POST http://127.0.0.1:8080/api/v1/documents \
  -H 'Content-Type: application/json' \
  -d "{\"title\":\"Persistence smoke\",\"body\":\"$body\",\"format\":\"txt\"}" >/dev/null

$compose stop retrievix frontend >/dev/null
$compose start retrievix frontend >/dev/null
for attempt in $(seq 1 30); do
  if curl --fail --silent http://127.0.0.1:8080/api/v1/health >/dev/null; then
    break
  fi
  if [ "$attempt" = 30 ]; then
    echo "backend did not recover after restart" >&2
    exit 1
  fi
  sleep 2
done

curl --fail --silent 'http://127.0.0.1:8080/api/v1/search?q=container%20persistence%20smoke' | grep -F 'container persistence smoke' >/dev/null
echo "container smoke and SQLite persistence checks passed"
