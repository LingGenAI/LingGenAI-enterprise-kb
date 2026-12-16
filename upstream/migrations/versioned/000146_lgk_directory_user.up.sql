-- 企业平台目录用户只读缓存（T-PLAT-03，UP-031）
CREATE TABLE IF NOT EXISTS lgk_directory_user (
    id          VARCHAR(64) PRIMARY KEY,
    tenant_id   BIGINT       NOT NULL,
    external_id VARCHAR(128) NOT NULL,
    name        VARCHAR(255),
    email       VARCHAR(255),
    dept        VARCHAR(255),
    raw         TEXT,
    synced_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_lgk_dir_user_tenant ON lgk_directory_user (tenant_id, external_id);
