'use strict';
// ${{SERVICE_NAME}}: generated from the nodejs golden path template.
// Configuration comes only from environment variables that the platform sets:
//   DATABASE_URL, MESSAGING_ENDPOINT    from the ExternalSecret (Azure Key Vault)
//   APP_ENV, APP_VERSION, COST_CENTER   from the platform Helm chart
//   OTEL_*                              from the platform Helm chart
// The service runs locally with no cloud resources: missing settings report
// "not_configured" instead of crashing.

const http = require('node:http');
const log = require('./logger');
const telemetry = require('./telemetry');
const metrics = require('./metrics');

const PORT = Number(process.env.PORT || 8080);
const startedAt = Date.now();
let shuttingDown = false;

function redact(url) {
  try {
    const u = new URL(url);
    if (u.password) u.password = '***';
    return u.toString();
  } catch {
    return '<unparseable>';
  }
}

function dependency(name, envVar) {
  const value = process.env[envVar];
  if (!value) return { name, status: 'not_configured' };
  try {
    new URL(value);
    return { name, status: 'configured', target: redact(value) };
  } catch {
    return { name, status: 'invalid_url' };
  }
}

function send(res, code, body) {
  res.writeHead(code, { 'content-type': 'application/json' });
  res.end(JSON.stringify(body));
}

const routes = {
  // Liveness: the process is up. Never checks dependencies, so an outage
  // downstream doesn't cause a restart loop.
  '/healthz': () => [200, { status: 'ok', uptime_s: Math.round((Date.now() - startedAt) / 1000) }],
  // Readiness: take traffic only when configuration is valid and the pod
  // isn't draining. Extend with real connection checks for your dependencies.
  '/readyz': () => {
    const deps = [dependency('postgres', 'DATABASE_URL'), dependency('messaging', 'MESSAGING_ENDPOINT')];
    const ready = !shuttingDown && deps.every((d) => d.status !== 'invalid_url');
    return [ready ? 200 : 503, { status: ready ? 'ready' : 'not_ready', dependencies: deps }];
  },
  '/': () => [200, { service: '${{SERVICE_NAME}}', telemetry: telemetry.enabled ? 'otlp' : 'disabled' }],
};

const server = http.createServer((req, res) => {
  const t0 = process.hrtime.bigint();
  const { pathname } = new URL(req.url, 'http://localhost');
  res.on('finish', () => {
    const ms = Number(process.hrtime.bigint() - t0) / 1e6;
    metrics.observe(req.method, routes[pathname] || pathname === '/metrics' ? pathname : 'other', res.statusCode, ms / 1000);
    log.info('request', { method: req.method, path: pathname, status: res.statusCode, duration_ms: +ms.toFixed(2) });
  });
  if (req.method !== 'GET') return send(res, 405, { error: 'method_not_allowed' });
  if (pathname === '/metrics') {
    res.writeHead(200, { 'content-type': 'text/plain; version=0.0.4' });
    return res.end(metrics.render());
  }
  const route = routes[pathname];
  if (!route) return send(res, 404, { error: 'not_found' });
  const [code, body] = route();
  return send(res, code, body);
});

server.listen(PORT, () => log.info('listening', { port: PORT, telemetry: telemetry.enabled }));

for (const sig of ['SIGTERM', 'SIGINT']) {
  process.on(sig, () => {
    shuttingDown = true; // readiness fails first, so the load balancer drains
    log.info('shutting_down', { signal: sig });
    server.close(() => process.exit(0));
    setTimeout(() => process.exit(1), 10_000).unref();
  });
}
