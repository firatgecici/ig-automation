CREATE TABLE ig_accounts (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ig_user_id       TEXT NOT NULL UNIQUE,
    username         TEXT,
    display_name     TEXT,
    access_token     TEXT NOT NULL,
    token_expires_at TIMESTAMPTZ,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE automations (
    id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ig_account_id      BIGINT NOT NULL REFERENCES ig_accounts(id) ON DELETE CASCADE,
    media_id           TEXT NOT NULL,
    keywords           JSONB,
    dm_message         TEXT NOT NULL,
    active             BOOLEAN NOT NULL DEFAULT true,
    next_variant_index SMALLINT NOT NULL DEFAULT 0,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at         TIMESTAMPTZ
);
CREATE INDEX idx_automations_account_media ON automations (ig_account_id, media_id) WHERE deleted_at IS NULL;
CREATE INDEX idx_automations_active ON automations (active) WHERE deleted_at IS NULL;

CREATE TABLE automation_reply_variants (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    automation_id BIGINT NOT NULL REFERENCES automations(id) ON DELETE CASCADE,
    variant_index SMALLINT NOT NULL,
    reply_text    TEXT NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (automation_id, variant_index)
);

CREATE TABLE comments (
    id                    BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    ig_comment_id         TEXT NOT NULL UNIQUE,
    media_id              TEXT NOT NULL,
    commenter_ig_user_id  TEXT NOT NULL,
    comment_text          TEXT NOT NULL,
    matched_automation_id BIGINT REFERENCES automations(id) ON DELETE SET NULL,
    received_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    comment_created_at    TIMESTAMPTZ,
    created_at            TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_comments_media_id ON comments (media_id);
CREATE INDEX idx_comments_matched_automation ON comments (matched_automation_id);
CREATE INDEX idx_comments_received_at ON comments (received_at DESC);

CREATE TYPE reply_channel AS ENUM ('public_reply', 'dm');
CREATE TYPE reply_status AS ENUM (
    'pending', 'sent', 'failed',
    'skipped_duplicate', 'skipped_no_match', 'skipped_own_comment', 'skipped_window_expired'
);

CREATE TABLE reply_log (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    comment_id   BIGINT NOT NULL REFERENCES comments(id) ON DELETE CASCADE,
    channel      reply_channel NOT NULL,
    status       reply_status NOT NULL,
    error_detail TEXT,
    attempted_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (comment_id, channel)
);
CREATE INDEX idx_reply_log_channel_status_time ON reply_log (channel, status, attempted_at DESC);
