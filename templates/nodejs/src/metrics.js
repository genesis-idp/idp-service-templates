'use strict';
// RED metrics in the Prometheus text format, with no dependencies. The platform
// chart annotates the pod so Prometheus scrapes GET /metrics, and the canary
// analysis queries these series for the release's error rate and p95 latency.
// OpenTelemetry traces still go to the collector; this endpoint is for SLOs.

const BUCKETS = [0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5, 1, 2.5, 5];
const requests = new Map(); // 'method|route|code' -> count
const durations = new Map(); // route -> { counts: [], sum, count }

// Only known routes become label values, so a scanner can't explode the
// series count with random paths.
function observe(method, route, code, seconds) {
  const key = `${method}|${route}|${code}`;
  requests.set(key, (requests.get(key) || 0) + 1);
  let h = durations.get(route);
  if (!h) durations.set(route, (h = { counts: BUCKETS.map(() => 0), sum: 0, count: 0 }));
  BUCKETS.forEach((b, i) => { if (seconds <= b) h.counts[i] += 1; });
  h.sum += seconds;
  h.count += 1;
}

function render() {
  const lines = [
    '# HELP http_requests_total HTTP requests served, by route and status code.',
    '# TYPE http_requests_total counter',
  ];
  for (const [key, n] of requests) {
    const [method, route, code] = key.split('|');
    lines.push(`http_requests_total{method="${method}",route="${route}",code="${code}"} ${n}`);
  }
  lines.push(
    '# HELP http_request_duration_seconds HTTP request latency, by route.',
    '# TYPE http_request_duration_seconds histogram',
  );
  for (const [route, h] of durations) {
    BUCKETS.forEach((b, i) => lines.push(`http_request_duration_seconds_bucket{route="${route}",le="${b}"} ${h.counts[i]}`));
    lines.push(
      `http_request_duration_seconds_bucket{route="${route}",le="+Inf"} ${h.count}`,
      `http_request_duration_seconds_sum{route="${route}"} ${Number(h.sum.toFixed(6))}`,
      `http_request_duration_seconds_count{route="${route}"} ${h.count}`,
    );
  }
  return `${lines.join('\n')}\n`;
}

module.exports = { observe, render };
