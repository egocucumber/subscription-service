CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS subscriptions (
    id           UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    service_name VARCHAR(255) NOT NULL,
    price        INT          NOT NULL CHECK (price > 0),
    user_id      UUID         NOT NULL,
    start_date   DATE         NOT NULL,
    end_date     DATE,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

    CONSTRAINT chk_end_after_start CHECK (end_date IS NULL OR end_date >= start_date)
);

CREATE INDEX IF NOT EXISTS idx_sub_user_id      ON subscriptions (user_id);
CREATE INDEX IF NOT EXISTS idx_sub_service_name ON subscriptions (service_name);
CREATE INDEX IF NOT EXISTS idx_sub_start_date   ON subscriptions (start_date);
-- composite index for the most common combined filter
CREATE INDEX IF NOT EXISTS idx_sub_user_service ON subscriptions (user_id, service_name);
