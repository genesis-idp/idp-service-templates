# ${{SERVICE_NAME}}

You created this service from the `nodejs` golden path template. The
platform owns the pipeline, the infrastructure, and the Kubernetes manifests.
Your team owns the code in `src/` and the contract in `platform.yaml`.

## What the template gives you

| File | Purpose |
|---|---|
| `platform.yaml` | The service contract. The only infrastructure file you edit. |
| `Dockerfile` | Chainguard multi-stage build. The runtime image is distroless and runs as non-root. |
| `src/metrics.js` | Request rate, error, and latency metrics at `/metrics`, with no dependencies. The platform chart annotates the pod for Prometheus, and canary analyses query these series. |
| `src/telemetry.js` | OpenTelemetry SDK with auto-instrumentation. The platform sets the exporter endpoint and resource attributes. |
| `src/logger.js` | Structured JSON logs with trace and span IDs. |
| `src/index.js` | HTTP server with `/healthz` (liveness) and `/readyz` (readiness). |
| `src/migrate.js` | Database migration entry point. The platform runs it before each rollout. |
| `.github/workflows/ci.yml` | Calls the platform's golden-path workflow, pinned to `@v1`. |

## Run locally

```bash
npm ci
npm start
curl localhost:8080/readyz
```

Without `npm ci`, `node src/index.js` still runs, with telemetry disabled.

## Change infrastructure

Edit `platform.yaml` and open a pull request. CI validates the contract,
comments the plan, and applies it after merge. Don't add Terraform or
Kubernetes manifests to this repository.
