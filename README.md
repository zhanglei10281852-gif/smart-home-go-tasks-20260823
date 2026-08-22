# HomeGrid Smart Home Operations

HomeGrid is a production-oriented backend for managing homes, rooms, connected devices, automations, scenes, energy policies, audit trails, and durable worker jobs. It exposes authenticated HTTP APIs and uses an explicit repository boundary so deployments can run against a relational database.

## Run

```text
GOTOOLCHAIN=local go run ./cmd/server
```

The default listener is `:8080`. Configuration is injected with `HOMEGRID_ADDR`, `HOMEGRID_DATABASE_URL`, and `HOMEGRID_SESSION_TTL`.

## Verify

```text
GOTOOLCHAIN=local go build ./...
GOTOOLCHAIN=local go test ./... -count=1
GOTOOLCHAIN=local go test -race ./... -count=1
GOTOOLCHAIN=local go vet ./...
```
