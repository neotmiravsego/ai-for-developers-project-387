#!/usr/bin/env bash
set -euo pipefail

ROOT=$(CDPATH= cd -- "$(dirname -- "$0")/../.." && pwd)

cd "$ROOT/contract"
npm run generate:openapi
node --input-type=module -e 'import { rmSync } from "node:fs"; rmSync(process.argv[1], { recursive: true, force: true })' "$ROOT/frontend/src/api/generated"
npm run generate:sdk
cd "$ROOT/backend"
go run github.com/oapi-codegen/oapi-codegen/v2/cmd/oapi-codegen@v2.7.0 -config ../contract/oapi-codegen.yaml ../contract/openapi.yaml
gofmt -w internal/api/api.gen.go
