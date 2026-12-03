-- The bootstrap command publishes the initial profile through Foundation's
-- validator and digest encoder, then removes this one-use input table.
INSERT INTO nav_site_settings (id, name, title, description, search_placeholder, footer_tagline)
VALUES (1, '月离导航', '把常用互联网，整理成工作台', '按任务浏览，也可以直接搜索名称、标签和域名。',
        '搜索工具、文档、社区或关键词', '月离导航，持续整理值得回访的互联网入口。')
ON CONFLICT (id) DO NOTHING;

CREATE TABLE nav_site_profile_seed (
    id smallint PRIMARY KEY CHECK (id = 1),
    name text NOT NULL,
    title text NOT NULL,
    description text NOT NULL,
    footer_tagline text NOT NULL
);

INSERT INTO nav_site_profile_seed
SELECT id, name, title, description, footer_tagline FROM nav_site_settings
WHERE id = 1 AND NOT EXISTS (SELECT 1 FROM site_profile_state WHERE id = 1);

ALTER TABLE nav_site_settings
    DROP COLUMN name, DROP COLUMN title, DROP COLUMN description, DROP COLUMN footer_tagline;
