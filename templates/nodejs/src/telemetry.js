'use strict';
// OpenTelemetry bootstrap. The Dockerfile loads it before the app with
// `node --require ./src/telemetry.js`, so instrumentation patches modules
// before they're first required.
//
// The platform Helm chart sets OTEL_SERVICE_NAME, OTEL_RESOURCE_ATTRIBUTES
// (cost_center, owner_team, deployment.environment), and
// OTEL_EXPORTER_OTLP_ENDPOINT, so services never hard-code telemetry
// settings. When the SDK isn't installed (for example, `node src/index.js`
// on a laptop without `npm ci`), the service runs without telemetry.

let sdk;
try {
  const { NodeSDK } = require('@opentelemetry/sdk-node');
  const { getNodeAutoInstrumentations } = require('@opentelemetry/auto-instrumentations-node');
  sdk = new NodeSDK({
    instrumentations: [
      getNodeAutoInstrumentations({
        '@opentelemetry/instrumentation-fs': { enabled: false }, // noisy, rarely useful
      }),
    ],
  });
  sdk.start();
} catch (err) {
  if (err.code !== 'MODULE_NOT_FOUND') throw err;
}

for (const sig of ['SIGTERM', 'SIGINT']) {
  process.once(sig, () => {
    if (sdk) sdk.shutdown().catch(() => {});
  });
}

module.exports = { enabled: Boolean(sdk) };
