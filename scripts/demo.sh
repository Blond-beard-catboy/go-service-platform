#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

go test -race -count=1 ./...
go vet ./...
mkdir -p ./bin ./dist
go build -o ./bin/platform ./cmd/platform

OUT="$(mktemp -d ./dist/notifications-demo.XXXXXX)"
./bin/platform create service notifications \
  --module example.com/acme/notifications \
  --output-dir "$OUT"

(
  cd "$OUT"
  gofmt -w .
  go mod tidy
  go test ./...
  go vet ./...
  docker compose config -q
  kubectl kustomize deploy/kubernetes >/dev/null
  bash -n scripts/*.sh
)

echo "Platform CLI and generated notifications service passed the local acceptance checks."
