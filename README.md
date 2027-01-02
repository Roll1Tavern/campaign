# campaign

Roll1Tavern microservice that stores everything that changes during play: campaigns, each character's progress, stats and inventory, homebrew content, monsters, combats and the DM's story.

The data model is documented in [docs/fields-and-types.md](docs/fields-and-types.md).

## Requirements

- [Go](https://go.dev/dl/). The minimum Go version is declared in `go.mod`.

## Running

```sh
cp .env.example .env   # optional: defaults are HOST=0.0.0.0 and PORT=8081
go run ./cmd/campaign
curl localhost:8081/health   # {"status":"ok"}
```

Environment variables:

| Variable | Default   | Description                          |
| -------- | --------- | ------------------------------------ |
| `HOST`   | `0.0.0.0` | Address the HTTP server binds to     |
| `PORT`   | `8081`    | Port the HTTP server listens on      |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error`; invalid values fall back to `info` with a warning |
| `GIN_MODE` | `release` | Gin mode: `release`, `debug` or `test` |

## Checks

The same checks run in CI on every pull request:

```sh
test -z "$(gofmt -l .)"
go vet ./...
go test ./...
```

## Project structure

```
cmd/campaign/
└── main.go           # reads config, starts the server, shuts down on SIGINT/SIGTERM
internal/
├── router/           # Gin engine: routes, middleware and wiring between layers
├── server/           # http.Server with timeouts and graceful shutdown
├── config/           # environment configuration
├── api/              # APIError, rendered as Problem Details (RFC 9457)
├── controllers/      # HTTP handlers, grouped by request, not by table
├── services/         # business logic, one per domain; services may call each other
├── repositories/     # data access, one per domain
└── models/           # data structures, one per domain
```

HTTP is handled with [Gin](https://gin-gonic.com/). A request flows `router → controller → service(s) → repository`. A controller may call several services to build a full response. `GET /health` is the reference example of the flow.

### Errors

Each layer has its own error type and converts into the one above:

| Layer      | Type                                                  | Describes                                | Lives in                          |
| ---------- | ----------------------------------------------------- | ---------------------------------------- | --------------------------------- |
| Repository | `ErrNotFound`, `DatabaseError`                        | Technical failures: not found, database  | `internal/repositories/errors.go` |
| Service    | `NotFoundError`, `ValidationError`                    | Business failures: not found, validation | `internal/services/errors.go`     |
| HTTP       | `APIError`                                            | Status code and response body            | `internal/api/errors.go`          |

```go
// repository → service: the service translates repository errors itself
campaign, err := repositories.FindCampaign(id)
if errors.Is(err, repositories.ErrNotFound) {
    return Campaign{}, &services.NotFoundError{Resource: fmt.Sprintf("campaign '%s'", id)}
}
if err != nil {
    return Campaign{}, fmt.Errorf("finding campaign %s: %w", id, err)
}

// service → HTTP: api.WriteError translates service errors and writes them
func GetCampaign(c *gin.Context) {
    campaign, err := services.GetCampaign(c.Param("id"))
    if err != nil {
        api.WriteError(c, err)
        return
    }
    c.JSON(http.StatusOK, campaign)
}
```

`APIError` is rendered as `application/problem+json`:

```json
{ "type": "about:blank", "title": "Not Found", "status": 404, "detail": "spell 'fire-bolt' not found" }
```

Unknown routes (404), unsupported methods (405) and recovered panics (500) are rendered the same way. The `api` package only knows service errors: repository errors always go through the service layer first.

Internal failures are logged with their full cause chain and returned to the client as a generic 500, so database details never leak. Logs use `log/slog`; the default level is `info`; set `LOG_LEVEL` (for example `LOG_LEVEL=debug`) to change it.
