// Command bootstrap installs Nav-owned initial records after schema
// migrations. It is idempotent and never overwrites operator changes.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"

	_ "github.com/lib/pq"

	"github.com/yueli-official/nav/api/internal/navprofile"
)

func main() {
	databaseURL := strings.TrimSpace(os.Getenv("NAV_DATABASE_URL"))
	if databaseURL == "" {
		fail("NAV_DATABASE_URL is required")
	}
	database, err := sql.Open("postgres", databaseURL)
	if err != nil {
		fail("open database: %v", err)
	}
	defer database.Close()

	ctx := context.Background()
	if err := database.PingContext(ctx); err != nil {
		fail("connect database: %v", err)
	}
	if err := navprofile.Bootstrap(ctx, database); err != nil {
		fail("install initial site settings: %v", err)
	}
	fmt.Println("Nav initial site records are ready")
}

func fail(format string, arguments ...any) {
	fmt.Fprintf(os.Stderr, "bootstrap: "+format+"\n", arguments...)
	os.Exit(1)
}
