-- 专业术语词典（T-PARSE-03，REQ-07.4/08.3，UP-026）
CREATE TABLE IF NOT EXISTS lgk_term_entry (
    id                VARCHAR(36) PRIMARY KEY,
    tenant_id         BIGINT       NOT NULL,
    knowledge_base_id VARCHAR(36)  NOT NULL DEFAULT '',
    term              VARCHAR(255) NOT NULL,
    aliases           TEXT,
    category          VARCHAR(64),
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);
CREATE INDEX IF NOT EXISTS idx_lgk_term_kb ON lgk_term_entry (tenant_id, knowledge_base_id);
