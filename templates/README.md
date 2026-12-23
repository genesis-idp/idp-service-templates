# Golden path templates

This directory represents the golden path template repository: one starter
per runtime, owned by that runtime's guild. The scaffolder copies a template
into a new service repository. Each template includes everything a
production service needs on day one, so teams start compliant instead of
retrofitting.

| Template | Version | Status | Includes |
|---|---|---|---|
| [`nodejs/`](nodejs/) | 1.0.0 | Stable. CI builds it, and `order-processor` uses it. | OpenTelemetry auto-instrumentation, JSON logs with trace IDs, `/healthz` and `/readyz`, migration entry point, Chainguard Dockerfile, caller workflow |
| [`dotnet/`](dotnet/) | 1.0.0 | Stable. Restore, Release build, HTTP smoke checks, and migration entry point run in validation. | The same capabilities on ASP.NET Core 10 LTS |
| [`go/`](go/) | 1.0.0 | Stable. Unit tests, HTTP smoke checks, graceful stop, and the migration entry point run in validation. CI also builds and probes the container. | The same capabilities on the Go standard library, with base images pinned by digest and the exact Go release pinned in `go.mod` |
| [`gitops/`](gitops/) | Shared | Stable | The GitOps overlay that the scaffolder renders for services on the `hybrid-k8s` blueprint |

## What every template provides

| Concern | How the template handles it | What the platform sets |
|---|---|---|
| Container | Chainguard multi-stage build, non-root runtime | Registry, signing, and SBOM in CI |
| Telemetry | OpenTelemetry SDK with auto-instrumentation | `OTEL_EXPORTER_OTLP_ENDPOINT` and resource attributes (`cost_center`, `owner_team`, environment) from the Helm chart |
| Logging | JSON to stdout with `trace_id` and `span_id` | Log collection on the cluster |
| Health | `/healthz` for liveness (never checks dependencies), `/readyz` for readiness (fails while draining) | Probe wiring in the Helm chart |
| Configuration | Reads `DATABASE_URL` and `MESSAGING_ENDPOINT` from the environment | Values from Azure Key Vault through External Secrets |
| Migrations | An entry point named in `platform.yaml` | A Job in Argo CD sync wave 1 |
| CI | A caller workflow pinned to `@v1` | Everything the workflow does |
| Local files | Runtime-specific `.gitignore` excludes build output, dependencies, and local environment files | A clean service repository from the first commit |

## Supported capabilities

| Capability | `nodejs` | `dotnet` | `go` |
|---|---|---|---|
| `hybrid-k8s` and `serverless` blueprints | Yes | Yes | Yes |
| Migration entry point (`hybrid-k8s` only) | `node src/migrate.js` | `dotnet Service.dll migrate` | `/service migrate` |
| Traces over OTLP | HTTP and libraries, automatic | HTTP server and client, automatic | HTTP server, automatic. Wrap clients with `otelhttp.NewTransport`. |
| Metrics | Prometheus at `/metrics` | OTLP | Prometheus at `/metrics` |
| SLO-gated canary (`rollout.enabled`) | Yes | Not yet: it needs the `/metrics` series | Yes |
| Trace ID in the request log | Yes | Yes | Yes |
| Container built and probed in CI | Yes | Not yet | Yes |
| Reference service | `order-processor`: PostgreSQL, migrations, a queue, and AI on `hybrid-k8s` | None | `inventory-api`: no dependencies, on `serverless` |

The migration entry points only log. Add your migration tool before you rely on
them. For the tested combinations of blueprint, dependencies, and data class,
see `docs/capability-matrix.md` in the IDP reference
architecture.

To see the two reference services at work, run the following commands in the IDP
reference architecture:

- `make demo-inventory-api` scaffolds the Go service, tests it, runs it, and
  follows one request's trace ID into the log.
- `make capability-matrix` runs the order processor's migration, and proves
  that reclassifying it as personal data is blocked until the contract keeps 30
  days of backups and uses only approved models.

## Create a service from a template

Run the scaffolder and pass the runtime with `--runtime`:

```bash
./scripts/scaffold-service.sh SERVICE COST_CENTER --runtime RUNTIME
```

Replace `RUNTIME` with `nodejs`, `dotnet`, or `go`. The default is `nodejs`.

## Add a runtime

1. Copy `nodejs/` to a new directory named after the runtime, as listed in the
   contract schema's `spec.runtime` enum.
1. Update `template.yaml`, the Dockerfile, source, and a runtime-specific
   `.gitignore` for generated output, dependencies, and local configuration.
   Keep `/healthz`, `/readyz`, JSON logs, and OpenTelemetry.
1. Add a `build_RUNTIME` function and a `Starter smoke: RUNTIME` check to
   `scripts/capability-matrix.sh`, and a supported use case to
   the capability matrix, as `docs/capability-matrix.md` describes.
1. Run `make validate`. It scaffolds a throwaway service from every template
   and validates its contract, Dockerfile policy, and runtime-specific checks.

## Keep services current

Templates change over time. Services created from older versions get updates
in two ways:

- **Most changes need no template update.** Pipeline, chart, and module
  improvements reach every service centrally.
- **Template changes reach existing services through pull requests.** In
  production, templates are Copier templates, and a scheduled job runs
  `copier update` across services and opens a pull request for each. That job
  isn't built yet.
- **Dependencies update through Renovate.** It opens pull requests for base
  image digests, npm packages, Go modules, and the Go release in `go.mod`.

### Apply a template update by hand

Until the sync job exists, a team can apply the template's changes as a patch.
The scaffolder writes the creation time in the first lines of `platform.yaml`,
which identifies the template version the service started from.

1. In the platform repository, write the template's changes since then to a
   patch, with your service's name filled in:

   ```bash
   template=templates/RUNTIME
   base=$(git rev-list --first-parent -1 --before=CREATED_AT HEAD)
   git diff --relative="$template" "$base" HEAD -- "$template" ":!$template/template.yaml" |
     sed 's/${{SERVICE_NAME}}/SERVICE/g' > /tmp/template-update.patch
   ```

   Replace the following:

   - `RUNTIME`: the service's runtime, for example `go`.
   - `CREATED_AT`: the time in `platform.yaml`, for example
     `2026-01-15T09:30:00Z`.
   - `SERVICE`: the service's name.

1. In the service repository, apply it on a new branch:

   ```bash
   git apply --reject /tmp/template-update.patch
   ```

   Git applies every change that fits, and writes the ones that conflict with
   your edits to `.rej` files. Resolve those by hand, and delete the files.

1. Run the service's tests, and open a pull request. CI runs the same checks as
   for any other change.

After a later update, use the time of the previous one as `CREATED_AT`.

## License of generated services

The templates are covered by this repository's Apache-2.0 license, but the
services they generate belong to the teams that create them. That is why the
Node.js template's `package.json` sets `"license": "UNLICENSED"`: each team
picks its own license when it scaffolds a service.
