CREATE TABLE IF NOT EXISTS resources (
    id UUID PRIMARY KEY,
    source_id TEXT NOT NULL UNIQUE,
    slug TEXT NOT NULL UNIQUE,
    title TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    category TEXT NOT NULL DEFAULT '未分类',
    published BOOLEAN NOT NULL DEFAULT FALSE,
    featured BOOLEAN NOT NULL DEFAULT FALSE,
    metadata_locked BOOLEAN NOT NULL DEFAULT FALSE,
    cover_asset_id UUID,
    views BIGINT NOT NULL DEFAULT 0,
    source_modified_time TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS assets (
    id UUID PRIMARY KEY,
    resource_id UUID NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    drive_file_id TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    mime_type TEXT NOT NULL,
    size_bytes BIGINT NOT NULL DEFAULT 0,
    modified_time TIMESTAMPTZ,
    thumbnail_link TEXT,
    width INTEGER,
    height INTEGER,
    duration_ms BIGINT,
    sort_order INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_resources_public_created
    ON resources (published, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_resources_category
    ON resources (category, published);
CREATE INDEX IF NOT EXISTS idx_resources_featured
    ON resources (featured, published);
CREATE INDEX IF NOT EXISTS idx_assets_resource_order
    ON assets (resource_id, sort_order, created_at);
CREATE INDEX IF NOT EXISTS idx_assets_mime
    ON assets (mime_type);

CREATE TABLE IF NOT EXISTS admin_sessions (
    token_hash BYTEA PRIMARY KEY,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_admin_sessions_expiry ON admin_sessions (expires_at);

CREATE TABLE IF NOT EXISTS app_settings (
    key TEXT PRIMARY KEY,
    value TEXT NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS drive_credentials (
    id SMALLINT PRIMARY KEY CHECK (id = 1),
    encrypted_token BYTEA NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
