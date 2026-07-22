# Contributing to TesAPI Sync

TesAPI Sync is the independently released cloud synchronization backend for
TesAPI. Read this file before changing the repository.

## Principles

- Keep the `/v1` HTTP contract backward compatible through additive changes.
- Prefer Go's standard library before adding dependencies.
- Keep packages focused and files below roughly 300 lines.
- Treat enrollment secrets, device credentials, request content, and local
  environment values as sensitive.
- Never log authorization headers, enrollment tokens, entity payloads, or
  database credentials.
- Validate authorization, workspace ownership, schema, size, and secret policy
  at every HTTP boundary.
- Keep the Go server and React dashboard independently testable, but ship them
  as one server binary and Docker image.

## Required Checks

```bash
go test -race ./...
go vet ./...
npm --prefix web run lint
npm --prefix web run build
docker compose config
```

Run `gofmt` on Go changes and `git diff --check` before handoff. Do not commit,
push, publish images, deploy, or change external services unless explicitly
requested.

