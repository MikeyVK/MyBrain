// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package endpoint

import (
	"database/sql"
	_ "modernc.org/sqlite"
	"os"
	"path/filepath"
	"testing"
)

// TestSQLiteReopenBoundary is an admission probe, not policy evidence.
func TestSQLiteReopenBoundary(t *testing.T) {
	dir := os.Getenv("MYBRAIN_TEST_SQLITE_DIR")
	if dir == "" {
		t.Fatal("synthetic SQLite scratch missing")
	}
	if os.Getenv("MYBRAIN_TEST_PG_DSN") != "" {
		t.Fatal("PostgreSQL environment reached SQLite")
	}
	path := filepath.Join(dir, "policy-test.sqlite")
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal("synthetic SQLite driver unavailable")
	}
	if _, err = db.Exec("CREATE TABLE durable_probe (value INTEGER)"); err != nil {
		_ = db.Close()
		t.Fatal("could not create SQLite probe")
	}
	if _, err = db.Exec("INSERT INTO durable_probe VALUES (7)"); err != nil {
		_ = db.Close()
		t.Fatal("could not persist SQLite probe")
	}
	if err = db.Close(); err != nil {
		t.Fatal("could not close SQLite probe")
	}
	reopened, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal("could not reopen SQLite probe")
	}
	defer reopened.Close()
	var value int
	if err = reopened.QueryRow("SELECT value FROM durable_probe").Scan(&value); err != nil || value != 7 {
		t.Fatal("reopened SQLite probe did not retain the committed value")
	}
}
