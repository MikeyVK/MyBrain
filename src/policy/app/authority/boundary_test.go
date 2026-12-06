// pgmcp:v1 id=go_source pv=1.0.0 pf=2D1MeTCnP-d2PrjB sf=HGdpMOxjoeOCQZLf

package authority

import (
	"context"
	"database/sql"
	_ "github.com/jackc/pgx/v5/stdlib"
	"os"
	"testing"
)

// TestPostgresTransactionBoundary is an admission probe, not policy evidence.
func TestPostgresTransactionBoundary(t *testing.T) {
	dsn := os.Getenv("MYBRAIN_TEST_PG_DSN")
	if dsn == "" {
		t.Fatal("synthetic PostgreSQL configuration missing")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("synthetic PostgreSQL driver unavailable")
	}
	defer db.Close()
	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatal("synthetic PostgreSQL connection unavailable")
	}
	defer conn.Close()
	tx, err := conn.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal("could not begin synthetic transaction")
	}
	if _, err = tx.ExecContext(context.Background(), "CREATE TEMP TABLE mybrain_adapter_probe (value INTEGER)"); err != nil {
		_ = tx.Rollback()
		t.Fatal("could not create transactional probe")
	}
	if _, err = tx.ExecContext(context.Background(), "INSERT INTO mybrain_adapter_probe VALUES (7)"); err != nil {
		_ = tx.Rollback()
		t.Fatal("could not insert transactional probe")
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal("could not roll back synthetic transaction")
	}
	var missing bool
	if err = conn.QueryRowContext(context.Background(), "SELECT to_regclass('pg_temp.mybrain_adapter_probe') IS NULL").Scan(&missing); err != nil || !missing {
		t.Fatal("transaction rollback did not remove the temporary probe")
	}
}
