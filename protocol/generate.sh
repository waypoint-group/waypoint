#!/bin/sh
set -eu
root=$(CDPATH= cd -- "$(dirname -- "$0")/.." && pwd)
target=${1:-all}
mode=${2:-write}
case "$target:$mode" in
  go:write|go:--check|ts:write|ts:--check|all:write|all:--check) ;;
  *) echo "usage: $0 [go|ts|all] [--check]" >&2; exit 2 ;;
esac

tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT
sync_output() {
  if [ "$mode" = --check ]; then
    diff -u "$2" "$1"
  else
    cp "$1" "$2"
  fi
}

if [ "$target" != ts ]; then
  cd "$root/backend"
  go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.9.0 \
    --config ../protocol/oapi-codegen.yaml -o "$tmp/types.gen.go" ../protocol/openapi.yaml
  sync_output "$tmp/types.gen.go" internal/api/types.gen.go
fi

if [ "$target" != go ]; then
  cd "$root/frontend"
  bunx --bun --no-install openapi-ts -o "$tmp/ts"
  sync_output "$tmp/ts/zod.gen.ts" lib/api/schemas.gen.ts
fi
