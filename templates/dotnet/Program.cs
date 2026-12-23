// ${{SERVICE_NAME}}: generated from the dotnet golden path template.
// The platform Helm chart sets OTEL_SERVICE_NAME, OTEL_RESOURCE_ATTRIBUTES, and
// OTEL_EXPORTER_OTLP_ENDPOINT. DATABASE_URL and MESSAGING_ENDPOINT come from the
// ExternalSecret (Azure Key Vault).
using OpenTelemetry.Metrics;
using OpenTelemetry.Trace;

if (args.Length > 0 && args[0] == "migrate")
{
    // The platform runs `dotnet Service.dll migrate` as the sync-wave-1 Job.
    // Replace with EF Core migrations or another tool.
    Console.WriteLine(Environment.GetEnvironmentVariable("DATABASE_URL") is null
        ? "{\"level\":\"warn\",\"msg\":\"DATABASE_URL not set; nothing to migrate\"}"
        : "{\"level\":\"info\",\"msg\":\"migrations complete\"}");
    return;
}

var builder = WebApplication.CreateBuilder(args);
builder.WebHost.UseUrls($"http://+:{Environment.GetEnvironmentVariable("PORT") ?? "8080"}");

// Structured JSON logs, with trace and span IDs from the current activity.
builder.Logging.ClearProviders();
builder.Logging.AddJsonConsole(o => o.IncludeScopes = true);
builder.Logging.Configure(o => o.ActivityTrackingOptions =
    ActivityTrackingOptions.TraceId | ActivityTrackingOptions.SpanId);

// OpenTelemetry reads its exporter settings from the OTEL_* variables.
builder.Services.AddOpenTelemetry()
    .WithTracing(t => t.AddAspNetCoreInstrumentation().AddHttpClientInstrumentation().AddOtlpExporter())
    .WithMetrics(m => m.AddAspNetCoreInstrumentation().AddOtlpExporter());

var app = builder.Build();
var shuttingDown = false;
app.Lifetime.ApplicationStopping.Register(() => shuttingDown = true);

static DependencyStatus Dependency(string name, string envVar)
{
    var value = Environment.GetEnvironmentVariable(envVar);
    if (string.IsNullOrEmpty(value)) return new(name, "not_configured");
    return new(name, Uri.TryCreate(value, UriKind.Absolute, out _) ? "configured" : "invalid_url");
}

// Liveness: the process is up. Never checks dependencies.
app.MapGet("/healthz", () => Results.Ok(new { status = "ok" }));

// Readiness: valid configuration and not draining.
app.MapGet("/readyz", () =>
{
    var deps = new[] { Dependency("postgres", "DATABASE_URL"), Dependency("messaging", "MESSAGING_ENDPOINT") };
    var ready = !shuttingDown && deps.All(d => d.Status != "invalid_url");
    return Results.Json(new { status = ready ? "ready" : "not_ready", dependencies = deps }, statusCode: ready ? 200 : 503);
});

app.MapGet("/", () => Results.Ok(new { service = "${{SERVICE_NAME}}" }));
app.Run();

record DependencyStatus(string Name, string Status);
