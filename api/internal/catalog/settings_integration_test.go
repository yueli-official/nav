package catalog

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/yueli-official/nav/api/internal/dao"
	"github.com/yueli-official/nav/api/internal/navprofile"
	"github.com/yueli-official/nav/api/internal/testsupport"
)

func TestSiteProfileBootstrapAndDowngradeProjection(t *testing.T) {
	gfdb := testsupport.Database(t, "NAV_SITE_PROFILE_PG")
	sqldb, err := gfdb.Master()
	if err != nil {
		t.Fatal(err)
	}
	ctx := t.Context()
	migration := func(name string) string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join("..", "..", "manifest", "sql", "migrations", name+".sql"))
		if err != nil {
			t.Fatal(err)
		}
		return string(raw)
	}
	for _, name := range []string{"0002_site_settings.up", "0008_site_profile_v1.up", "0009_site_profile_cutover.up"} {
		if _, err := sqldb.ExecContext(ctx, migration(name)); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := sqldb.ExecContext(ctx, `INSERT INTO nav_site_settings
	    (id, name, title, description, search_placeholder, footer_tagline)
	    VALUES (1,'导航','工作台','站点说明','搜索入口','页脚说明')`); err != nil {
		t.Fatal(err)
	}
	if _, err := sqldb.ExecContext(ctx, migration("0018_retire_legacy_site_settings.up")); err != nil {
		t.Fatal(err)
	}
	if err := navprofile.Bootstrap(ctx, sqldb); err != nil {
		t.Fatal(err)
	}
	manager, err := navprofile.NewPostgres(sqldb)
	if err != nil {
		t.Fatal(err)
	}
	service := New(dao.NewPG(gfdb))
	service.SetSiteProfile(manager)
	settings, err := service.AdminSiteSettings(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if settings.Snapshot.Profile.Identity.Description != "站点说明" ||
		settings.Snapshot.Profile.Footer.Tagline != "页脚说明" ||
		settings.SearchPlaceholder != "搜索入口" {
		t.Fatalf("settings = %#v", settings)
	}
	if _, err := service.SaveAdminSiteSettings(
		context.Background(), settings.Snapshot.Revision, settings.RuntimeRevision,
		settings.Snapshot.Profile, "新的搜索入口",
	); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SaveAdminSiteSettings(
		context.Background(), settings.Snapshot.Revision, settings.RuntimeRevision,
		settings.Snapshot.Profile, "过期写入",
	); err == nil {
		t.Fatal("stale Nav runtime revision did not conflict")
	}
	if err := navprofile.Bootstrap(ctx, sqldb); err != nil {
		t.Fatal(err)
	}
	current, err := service.PublicSite(ctx)
	if err != nil || current.SearchPlaceholder != "新的搜索入口" || current.RuntimeRevision != settings.RuntimeRevision+1 {
		t.Fatalf("repeated bootstrap changed site: %+v (%v)", current, err)
	}
	var seedGone bool
	if err := sqldb.QueryRowContext(ctx, "SELECT to_regclass('nav_site_profile_seed') IS NULL").Scan(&seedGone); err != nil || !seedGone {
		t.Fatalf("seed not retired: %t, %v", seedGone, err)
	}
	downSQL := migration("0018_retire_legacy_site_settings.down") + "\n" + migration("0009_site_profile_cutover.down")
	tx, err := sqldb.BeginTx(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err := tx.ExecContext(context.Background(), string(downSQL)); err != nil {
		t.Fatal(err)
	}
	var restoredDescription string
	if err := tx.QueryRowContext(context.Background(), `
SELECT description FROM nav_site_settings WHERE id = 1
`).Scan(&restoredDescription); err != nil {
		t.Fatal(err)
	}
	if restoredDescription != "站点说明" {
		t.Fatalf("downgrade description = %q", restoredDescription)
	}
}
