# ${{SERVICE_NAME}}

You created this service from the stable `dotnet` golden path template.
It targets ASP.NET Core 10 LTS and includes the same platform capabilities as
the Node.js template. Local validation restores and builds the rendered service,
then smoke-tests its HTTP endpoints and migration entry point.

| File | Purpose |
|---|---|
| `platform.yaml` | The service contract. The only infrastructure file you edit. |
| `Dockerfile` | Chainguard `dotnet-sdk` build and `aspnet-runtime` runtime, non-root. |
| `Program.cs` | Minimal API with OpenTelemetry, JSON logs, `/healthz`, and `/readyz`. |
| `Service.csproj` | Project file with the OpenTelemetry packages. |
| `.gitignore` | Excludes .NET build output, IDE state, and local environment files. |

To run the service locally, do the following:

1. Start the service:

   ```bash
   dotnet run
   ```

1. In another terminal, call the root, health, and readiness endpoints:

   ```bash
   curl localhost:8080/ && curl localhost:8080/healthz && curl localhost:8080/readyz
   ```
