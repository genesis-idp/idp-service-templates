'use strict';
// Structured JSON logs: one object per line on stdout, with the active trace
// and span IDs so logs and traces correlate in any backend.

let trace;
try {
  ({ trace } = require('@opentelemetry/api'));
} catch {
  trace = null;
}

const base = {
  service: process.env.OTEL_SERVICE_NAME || '${{SERVICE_NAME}}',
  env: process.env.APP_ENV || 'local',
  version: process.env.APP_VERSION || '0.0.0-local',
};

function log(level, msg, fields = {}) {
  const span = trace && trace.getActiveSpan();
  const ctx = span ? span.spanContext() : null;
  const entry = { ts: new Date().toISOString(), level, ...base, msg, ...fields };
  if (ctx) Object.assign(entry, { trace_id: ctx.traceId, span_id: ctx.spanId });
  process.stdout.write(JSON.stringify(entry) + '\n');
}

module.exports = {
  info: (msg, fields) => log('info', msg, fields),
  warn: (msg, fields) => log('warn', msg, fields),
  error: (msg, fields) => log('error', msg, fields),
};
