FROM node:24-alpine AS web
WORKDIR /src/web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.25-alpine AS go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/internal/dashboard/dist ./internal/dashboard/dist
ARG VERSION=dev
ARG COMMIT=none
RUN CGO_ENABLED=0 go build \
    -ldflags "-s -w -X github.com/ridhomujizat/TesAPI-Sync/internal/version.Version=${VERSION} -X github.com/ridhomujizat/TesAPI-Sync/internal/version.Commit=${COMMIT}" \
    -o /out/tesapi-sync ./cmd/server
RUN CGO_ENABLED=0 go build -o /out/tesapi-sync-admin ./cmd/tesapi-sync

FROM alpine:3.22
RUN apk add --no-cache ca-certificates wget
WORKDIR /app
COPY --from=go /out/tesapi-sync /app/tesapi-sync
COPY --from=go /out/tesapi-sync-admin /app/tesapi-sync-admin
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/app/tesapi-sync"]

