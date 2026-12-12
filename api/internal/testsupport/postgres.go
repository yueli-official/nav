// Package testsupport owns schema-scoped fixtures for Nav integration tests.
package testsupport

import (
	"context"
	"crypto/rand"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/gogf/gf/contrib/drivers/pgsql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/lib/pq"
)

// Database requires an explicit target and keeps every connection, including
// the one used to apply migrations, on the test's private schema.
func Database(t *testing.T, prefix string) gdb.DB {
	t.Helper()
	host, database := os.Getenv(prefix+"_HOST"), os.Getenv(prefix+"_DATABASE")
	if host == "" || database == "" {
		t.Skipf("set %s_HOST and %s_DATABASE to run the Nav PostgreSQL tests", prefix, prefix)
	}
	port, user := os.Getenv(prefix+"_PORT"), os.Getenv(prefix+"_USER")
	if port == "" {
		port = "5432"
	}
	if user == "" {
		user = "postgres"
	}
	schema := "nav_test_" + strings.ToLower(rand.Text())
	db, err := gdb.New(gdb.ConfigNode{
		Type: "pgsql", Host: host, Port: port, User: user, Pass: os.Getenv(prefix + "_PASS"),
		Name: database, Namespace: schema, Extra: "search_path=" + schema + " sslmode=disable",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(context.Background()); err != nil {
			t.Error(err)
		}
	})
	raw, err := db.Master()
	if err != nil {
		t.Fatal(err)
	}
	quoted := pq.QuoteIdentifier(schema)
	if _, err := raw.ExecContext(t.Context(), "CREATE SCHEMA "+quoted); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if _, err := raw.ExecContext(ctx, "DROP SCHEMA "+quoted+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	var current string
	if err := raw.QueryRowContext(t.Context(), "SELECT current_schema()").Scan(&current); err != nil || current != schema {
		t.Fatalf("private schema is not active: got %q, error %v", current, err)
	}
	return db
}
