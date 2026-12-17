-- +goose Up
CREATE TABLE user_cache_versions (
    user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    version BIGINT NOT NULL DEFAULT 0 CHECK (version >= 0)
);

-- +goose Down
DROP TABLE IF EXISTS user_cache_versions;
