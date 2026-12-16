-- Analytics 经营分析表（T-BI-01~06，UP-035）
CREATE TABLE IF NOT EXISTS lgk_dataset (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    name VARCHAR(255),
    source_type VARCHAR(32),
    source_ref TEXT,
    engine VARCHAR(16) DEFAULT 'duckdb',
    table_name VARCHAR(128),
    schema TEXT,
    refresh_cron VARCHAR(64),
    increment_field VARCHAR(128),
    dataset_version BIGINT DEFAULT 0,
    last_refresh_at TIMESTAMPTZ,
    last_status VARCHAR(16),
    last_error TEXT,
    created_at TIMESTAMPTZ DEFAULT NOW(),
    updated_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_lgk_dataset_tenant ON lgk_dataset (tenant_id);

CREATE TABLE IF NOT EXISTS lgk_metric (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    name VARCHAR(255),
    code VARCHAR(128),
    expression VARCHAR(512),
    agg VARCHAR(16),
    filter_def TEXT,
    time_dim VARCHAR(128),
    dimensions TEXT,
    synonyms TEXT,
    description TEXT
);
CREATE INDEX IF NOT EXISTS idx_lgk_metric_tenant ON lgk_metric (tenant_id, code);

CREATE TABLE IF NOT EXISTS lgk_report (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    name VARCHAR(255),
    definition TEXT,
    schedule_cron VARCHAR(64),
    last_generated_at TIMESTAMPTZ
);
CREATE INDEX IF NOT EXISTS idx_lgk_report_tenant ON lgk_report (tenant_id);

CREATE TABLE IF NOT EXISTS lgk_opportunity (
    id VARCHAR(36) PRIMARY KEY,
    tenant_id BIGINT NOT NULL,
    customer_ref VARCHAR(255),
    rule_code VARCHAR(64),
    metrics TEXT,
    evidence_refs TEXT,
    suggestion TEXT,
    status VARCHAR(16) DEFAULT 'open',
    created_at TIMESTAMPTZ DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_lgk_opp_tenant ON lgk_opportunity (tenant_id);
