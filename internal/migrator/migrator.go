// Package migrator applies the SQL migrations in /migrations at application
// startup, using golang-migrate as a library. This keeps schema evolution
// in explicit, reviewable SQL files while avoiding a separate migration
// step/service — appropriate for a single-instance deployment.
package migrator

import (
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

const (
	maxConnectAttempts = 10
	retryDelay         = 2 * time.Second
)

// Run applies all pending "up" migrations from sourcePath against the
// database at postgresURL ("postgres://..." form). It is a no-op if the
// schema is already up to date.
//
// The initial connection is retried for a while: Postgres containers
// starting from an empty volume run initdb and briefly report ready on a
// temporary server before restarting on the real one, so a connection
// refused right after the health check passes is expected, not fatal.
func Run(postgresURL, sourcePath string, logger *slog.Logger) error {
	var m *migrate.Migrate
	var err error

	for attempt := 1; attempt <= maxConnectAttempts; attempt++ {
		m, err = migrate.New("file://"+sourcePath, postgresURL)
		if err == nil {
			break
		}
		if attempt == maxConnectAttempts {
			return fmt.Errorf("init migrator: %w", err)
		}
		logger.Warn("database not ready yet, retrying", "attempt", attempt, "err", err)
		time.Sleep(retryDelay)
	}
	defer m.Close()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}
