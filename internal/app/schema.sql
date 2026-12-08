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


-- Hierarchical taxonomy: only second-level categories can be assigned to resources.
-- Keep resources.category temporarily for compatibility with the legacy API.
CREATE TABLE IF NOT EXISTS categories (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    parent_id BIGINT,
    level SMALLINT NOT NULL CHECK (level IN (1, 2)),
    parent_level SMALLINT GENERATED ALWAYS AS (CASE WHEN parent_id IS NOT NULL THEN 1::smallint END) STORED,
    name TEXT NOT NULL CHECK (name <> '' AND name = btrim(name)),
    sort_order INTEGER NOT NULL DEFAULT 0,
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    UNIQUE (id, level),
    CHECK ((level = 1 AND parent_id IS NULL) OR (level = 2 AND parent_id IS NOT NULL)),
    FOREIGN KEY (parent_id, parent_level) REFERENCES categories(id, level) ON DELETE RESTRICT
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_categories_root_name
    ON categories (name) WHERE parent_id IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_categories_child_name
    ON categories (parent_id, name) WHERE parent_id IS NOT NULL;
CREATE INDEX IF NOT EXISTS idx_categories_parent_order
    ON categories (parent_id, sort_order, id);

CREATE TABLE IF NOT EXISTS resource_categories (
    resource_id UUID NOT NULL REFERENCES resources(id) ON DELETE CASCADE,
    category_id BIGINT NOT NULL,
    category_level SMALLINT NOT NULL DEFAULT 2 CHECK (category_level = 2),
    PRIMARY KEY (resource_id, category_id),
    FOREIGN KEY (category_id, category_level) REFERENCES categories(id, level) ON DELETE RESTRICT
);
CREATE INDEX IF NOT EXISTS idx_resource_categories_category_resource
    ON resource_categories (category_id, resource_id);

-- Idempotent, one-time backfill. No virtual "未分类" entry: unassigned
-- resources have no relation rows. Existing category strings are preserved.
DO $taxonomy_migration$
DECLARE
    legacy_parent BIGINT;
BEGIN
    PERFORM pg_advisory_xact_lock(741138220);
    IF NOT EXISTS (SELECT 1 FROM app_settings WHERE key = 'migration.taxonomy.v1') THEN
        IF EXISTS (SELECT 1 FROM resources WHERE btrim(category) NOT IN ('', '未分类')) THEN
            INSERT INTO categories(level, name)
                VALUES (1, '原有分类') ON CONFLICT DO NOTHING;
            SELECT id INTO STRICT legacy_parent FROM categories
                WHERE level = 1 AND name = '原有分类';
            INSERT INTO categories(parent_id, level, name)
                SELECT DISTINCT legacy_parent, 2, btrim(category)
                FROM resources WHERE btrim(category) NOT IN ('', '未分类')
                ON CONFLICT DO NOTHING;
            INSERT INTO resource_categories(resource_id, category_id)
                SELECT r.id, c.id FROM resources r
                JOIN categories c ON c.parent_id = legacy_parent AND c.name = btrim(r.category)
                WHERE btrim(r.category) NOT IN ('', '未分类')
                ON CONFLICT DO NOTHING;
        END IF;
        INSERT INTO app_settings(key, value) VALUES ('migration.taxonomy.v1', '1');
    END IF;
END
$taxonomy_migration$;
