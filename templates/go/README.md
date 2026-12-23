# ${{SERVICE_NAME}}

You created this service from the `go` golden path template. The platform owns
the pipeline, the infrastructure, and the deployment. Your team owns the code
and the contract in `platform.yaml`.

## What the template gives you

| File | Purpose |
|---|---|
| `platform.yaml` | The service contract. The only infrastructure file you edit. |
| `routes.go` | Your endpoints. Start here. |
| `platform.go` | What the platform relies on: `/healthz`, `/readyz`, `/metrics`, and one log line for each request. |
| `main.go` | Startup and graceful shutdown. On `SIGTERM`, requests in flight get 10 seconds to finish. |
| `telemetry.go` | OpenTelemetry traces. The platform sets the exporter endpoint and resource attributes. |
| `logger.go` | Structured JSON logs. Pass the request's context to add its trace and span IDs. |
| `migrate.go` | Database migration entry point, `/service migrate`. |
| `main_test.go` | Tests for the behavior that the platform relies on. |
| `Dockerfile` | Chainguard multi-stage build. The runtime image holds one static binary and runs as non-root. |
| `.github/workflows/ci.yml` | Calls the platform's golden-path workflow, pinned to `@v1`. |

## Run locally

```bash
go test ./...
go run .
```

In another terminal, run the following command:

```bash
curl localhost:8080/readyz
```

`go.mod` names an exact Go release. If yours is older, the `go` command
downloads the right one.

## Change infrastructure

Edit `platform.yaml` and open a pull request. CI validates the contract,
comments the plan, and applies it after merge. Don't add Terraform or
Kubernetes manifests to this repository.
