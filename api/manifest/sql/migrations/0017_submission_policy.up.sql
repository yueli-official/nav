CREATE TABLE nav_submission_policy (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    mode text NOT NULL DEFAULT 'user' CHECK (mode IN ('guest', 'user', 'admin')),
    guest_daily_limit integer NOT NULL DEFAULT 1 CHECK (guest_daily_limit BETWEEN 1 AND 1000),
    user_daily_limit integer NOT NULL DEFAULT 10 CHECK (user_daily_limit BETWEEN 1 AND 1000),
    admin_daily_limit integer NOT NULL DEFAULT 9999 CHECK (admin_daily_limit BETWEEN 1 AND 9999),
    revision bigint NOT NULL DEFAULT 1
);

INSERT INTO nav_submission_policy DEFAULT VALUES;
