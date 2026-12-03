ALTER TABLE nav_site_settings
    ADD COLUMN name text, ADD COLUMN title text, ADD COLUMN description text, ADD COLUMN footer_tagline text;

-- A published profile remains authoritative under version 17. Restore the
-- previous input only if the bootstrap transaction has not run yet.
DO $$
BEGIN
    IF to_regclass('nav_site_profile_seed') IS NOT NULL THEN
        UPDATE nav_site_settings s SET
            name = seed.name, title = seed.title, description = seed.description, footer_tagline = seed.footer_tagline
        FROM nav_site_profile_seed seed WHERE s.id = seed.id;
        DROP TABLE nav_site_profile_seed;
    END IF;
END $$;
