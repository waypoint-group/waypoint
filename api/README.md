# Shared HTTP contract

[openapi.yaml](openapi.yaml) defines the HTTP operations, security requirements and JSON shapes for both apps. Edit the contract and run these commands from the repository root after `just install`.

```sh
just generate-api
just check-api
```

Commit the contract and both generated outputs together. The check regenerates into a temporary directory and compares each file without replacing it. It also runs the Go route and HTTP package checks, frontend API tests and frontend typecheck. The route test compares methods and paths. Exercise authentication, status codes and domain rules in the backend integration suite.

| Command | Output | Configuration |
| --- | --- | --- |
| `just generate-api-go` | [Go models](../backend/internal/api/types.gen.go) | [oapi-codegen.yaml](oapi-codegen.yaml) |
| `just generate-api-ts` | [Zod schemas](../frontend/lib/api/schemas.gen.ts) | [openapi-ts.config.ts](../frontend/openapi-ts.config.ts) |

The Go generator version is pinned in [generate.sh](generate.sh). The frontend pins `@hey-api/openapi-ts` in its package manifest and Bun lockfile. From `backend/`, `go generate ./internal/api` and the local `just generate-api` and `just check-api` recipes work on Go alone.

## Changing an endpoint

1. Update the path, operation, security and component schemas. Describe IDs, timestamps, enums and required properties explicitly. The `x-go-type: string` overrides preserve existing Go fields for user IDs, email and membership workspace IDs while exposing their formats to Zod.
2. Regenerate and inspect both outputs. Go preserves initialisms, maps other UUIDs to `uuid.UUID` and derives Gin required tags. Zod accepts ISO timestamps with offsets.
3. Register routes in [router.go](../backend/internal/waypoint/router.go). Gin handlers parse path parameters and use `httpx.BindJSON` for JSON bodies. It rejects unknown fields and trailing content. Services enforce business rules. The error middleware renders public errors as plain text.
4. Use generated Zod schemas at the frontend HTTP boundary. Keep field renaming, date conversions and form messages in handwritten adapters. Infer application types from those adapters. Add tests in [schemas.test.ts](../frontend/lib/api/schemas.test.ts) and run the checks above.
