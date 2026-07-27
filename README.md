# TesAPI Sync

TesAPI Sync is the self-hosted cloud synchronization server for
[TesAPI](https://github.com/ridhomujizat/TesAPI). It provides accountless
workspace enrollment, device-scoped authorization, offline-safe entity sync,
conflict detection, and a React operations dashboard from one deployable image.

## Status

Early development. Use only in a development environment until the security
and compatibility checklist is complete.

## Local Development

```bash
cp .env.example .env
npm --prefix web install
npm --prefix web run build
docker compose up -d postgres
go run ./cmd/server
```

Create the first workspace and owner connection URL:

```bash
go run ./cmd/tesapi-sync create-workspace --name "My Workspace"
```

## Self-Hosting

Set a public HTTPS domain and strong PostgreSQL password in `.env`, then run:

```bash
docker compose up -d --build
docker compose exec sync-server /app/tesapi-sync-admin create-workspace --name "My Workspace"
```

Caddy obtains HTTPS automatically. The CLI prints a short-lived, one-time
connection URL that can be pasted into TesAPI.

To enable the dashboard's enrollment-key exchange form, set a long random
`TESAPI_OPERATOR_TOKEN` in `.env`. Create an enrollment key in TesAPI,
paste it into the dashboard, then copy the generated one-time sync URL back to
TesAPI. The operator token is never sent to TesAPI desktop and is kept in the
browser memory only. If it is unset, use the CLI provisioning flow.

## API

- `GET /healthz`
- `GET /v1/capabilities`
- `POST /v1/enrollments/exchange`
- `GET /v1/workspaces/{workspaceId}/snapshot`
- `GET /v1/workspaces/{workspaceId}/changes`
- `POST /v1/workspaces/{workspaceId}/mutations`
- Owner invitation and device-management endpoints under `/v1/workspaces/`

The desktop and server are independently versioned. Compatibility is based on
the `/v1` protocol and capability response, never matching release numbers.

## License

MIT
