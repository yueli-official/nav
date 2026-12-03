DROP VIEW review_notification_pending;
DROP VIEW review_notification_candidates;
DROP TABLE review_notification_dispatch;
DROP TRIGGER close_submitted_review ON nav_links;
DROP FUNCTION close_submitted_review();
ALTER TABLE nav_links DROP COLUMN submitted_for_review;
