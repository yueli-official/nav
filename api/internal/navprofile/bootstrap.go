package navprofile

import (
	"context"
	"database/sql"
	"errors"

	"github.com/yueli-official/foundation/go/siteprofile"
)

// Bootstrap consumes the profile input prepared by migration 0018. Publishing
// the document and retiring that input commit together, so either can be retried.
func Bootstrap(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var id int
	if err := tx.QueryRowContext(ctx, "SELECT id FROM nav_site_settings WHERE id = 1 FOR UPDATE").Scan(&id); err != nil {
		return err
	}
	var published, hasSeedTable bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS (SELECT 1 FROM site_profile_state WHERE id = 1),
        to_regclass('nav_site_profile_seed') IS NOT NULL`).Scan(&published, &hasSeedTable); err != nil {
		return err
	}
	if !published {
		if !hasSeedTable {
			return errors.New("navigation site profile and its migration seed are both missing")
		}
		var profile siteprofile.Profile
		if err := tx.QueryRowContext(ctx, "SELECT name, title, description, footer_tagline FROM nav_site_profile_seed WHERE id = 1").
			Scan(&profile.Identity.Name, &profile.Identity.Tagline, &profile.Identity.Description, &profile.Footer.Tagline); err != nil {
			return err
		}
		manager, err := NewPostgres(db)
		if err != nil {
			return err
		}
		if _, err := manager.ReplaceTx(ctx, tx, siteprofile.ReplaceCommand{Profile: profile}); err != nil {
			return err
		}
	}
	if hasSeedTable {
		if _, err := tx.ExecContext(ctx, "DROP TABLE nav_site_profile_seed"); err != nil {
			return err
		}
	}
	return tx.Commit()
}
