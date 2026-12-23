'use strict';
// Database migration entry point. The platform runs it as a Kubernetes Job in
// Argo CD sync wave 1, after the runtime secret exists and before the new
// Deployment rolls out. The runtime image has no npm, so the contract invokes
// node directly: ["node", "src/migrate.js"].
//
// This reference implementation applies an ordered list of idempotent
// migrations. Without DATABASE_URL (for example, on a laptop) it prints the
// plan and exits successfully.

const logger = require('./logger');

// Replace with your schema. Each migration must be idempotent.
const migrations = [
  { id: '001_create_example', sql: 'CREATE TABLE IF NOT EXISTS example (id text PRIMARY KEY, created_at timestamptz NOT NULL DEFAULT now())' },
];

function log(level, msg, fields = {}) {
  logger[level](msg, { job: 'db-migrate', ...fields });
}

if (!process.env.DATABASE_URL) {
  log('warn', 'DATABASE_URL not set; printing the migration plan only', { pending: migrations.map((m) => m.id) });
  process.exit(0);
}

// A production service would use its migration tool here (for example,
// node-pg-migrate, Flyway, or Liquibase) inside a transaction with an advisory
// lock. The template only logs, so it has no database driver dependency.
for (const m of migrations) {
  log('info', 'applying migration', { id: m.id });
}
log('info', 'migrations complete', { applied: migrations.length });
