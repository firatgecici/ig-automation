ALTER TABLE ig_accounts
    DROP COLUMN seeded_token_hash,
    DROP COLUMN token_obtained_at,
    DROP COLUMN token_checked_at,
    DROP COLUMN token_error;
