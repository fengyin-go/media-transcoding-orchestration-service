# Media Transcoding Orchestration Service

This Go HTTP service accepts media-transcoding jobs, keeps their processing state,
and exposes health and job lookup endpoints. It is an independently generated
service used to exercise request lifecycles, worker coordination, and media state.

## Layout

- `cmd/server`: HTTP process entry point.
- `internal/api`: JSON HTTP handlers.
- `internal/service`: job orchestration.
- `internal/store`: concurrency-safe in-memory persistence.
- `internal/model`: public job state.

## Run

```bash
go run ./cmd/server
```

The server listens on `MEDIA_ADDR`, defaulting to `:8090`.

## Test

```bash
go test ./...
```
