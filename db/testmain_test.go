package db

import (
	"database/sql"
	"encoding/base64"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// TestMain acquires a PostgreSQL advisory lock (7337741002) for the entire
// db test suite. Packages agent and server hold the same lock, so parallel
// `go test ./...` runs serialize across packages on the shared dev DB and
// avoid cross-package cleanup races (e.g. DELETE FROM assets WHERE id > X
// from one package deleting assets created by another).
func TestMain(m *testing.M) {
	// run runs the suite and then cleanup: os.Exit runs no defer, so the advisory
	// lock would otherwise stay held until the process died. cleanup is where the
	// lock is released and its connection closed.
	run := func(cleanup func()) int {
		code := m.Run()
		if cleanup != nil {
			cleanup()
		}
		return code
	}
	// Own database per package (#80): with separate databases, packages stop
	// contending on shared tables and the advisory lock below stops
	// serializing go test ./... across packages.
	SuffixTestDatabase("db")
	key := testSecretKey
	if v := os.Getenv("ARTEX_SECRET_KEY"); v != "" {
		if raw, err := base64.StdEncoding.DecodeString(v); err == nil && len(raw) == 32 {
			key = raw
		}
	}
	box, _ := newSecretBox(key)
	activeSecretBox.Store(box)
	dsn, _, err := DSN()
	if err != nil {
		// No DB configured — tests that need PG will skip themselves.
		os.Exit(run(nil))
	}
	conn, err := sql.Open("pgx", dsn)
	if err != nil || conn.Ping() != nil {
		if conn != nil {
			conn.Close()
		}
		os.Exit(run(nil))
	}
	if _, err := conn.Exec(`SELECT pg_advisory_lock(7337741002)`); err != nil {
		conn.Close()
		os.Exit(run(nil))
	}
	os.Exit(run(func() {
		conn.Exec(`SELECT pg_advisory_unlock(7337741002)`) //nolint:errcheck
		conn.Close()
	}))
}
