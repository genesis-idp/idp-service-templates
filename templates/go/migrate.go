package main

import (
	"log/slog"
	"os"
)

// migrations is an ordered list. Replace it with your schema. Each migration
// must be idempotent, because the platform runs the job on every sync.
var migrations = []struct{ id, sql string }{
	{"001_create_example", "CREATE TABLE IF NOT EXISTS example (id text PRIMARY KEY, created_at timestamptz NOT NULL DEFAULT now())"},
}

// migrate is the database migration entry point: /service migrate. On the
// hybrid-k8s blueprint, the platform runs it as a Kubernetes Job in Argo CD
// sync wave 1, after the runtime secret exists and before the new version rolls
// out. The serverless blueprint doesn't run migrations.
//
// The template only logs, so it has no database driver dependency. A production
// service would use its migration tool here, such as golang-migrate or goose,
// with an advisory lock.
func migrate(log *slog.Logger) error {
	log = log.With("job", "db-migrate")
	if os.Getenv("DATABASE_URL") == "" {
		for _, m := range migrations {
			log.Warn("DATABASE_URL not set; migration not applied", "id", m.id)
		}
		return nil
	}
	for _, m := range migrations {
		log.Info("applying migration", "id", m.id, "sql", m.sql)
	}
	log.Info("migrations complete", "applied", len(migrations))
	return nil
}
