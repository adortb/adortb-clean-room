CREATE TABLE IF NOT EXISTS clean_rooms (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(128) NOT NULL UNIQUE,
    owner_tenant_id BIGINT NOT NULL,
    participant_tenants BIGINT[] NOT NULL,
    privacy_epsilon_daily DECIMAL(5,2) DEFAULT 1.0,
    min_k_anonymity INT DEFAULT 50,
    status VARCHAR(20) DEFAULT 'active',
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS clean_room_datasets (
    id BIGSERIAL PRIMARY KEY,
    room_id BIGINT REFERENCES clean_rooms(id),
    name VARCHAR(128) NOT NULL,
    owner_tenant_id BIGINT NOT NULL,
    schema_json JSONB NOT NULL,
    row_count BIGINT,
    loaded_at TIMESTAMPTZ,
    status VARCHAR(20) DEFAULT 'active'
);

CREATE TABLE IF NOT EXISTS clean_room_queries (
    id BIGSERIAL PRIMARY KEY,
    room_id BIGINT REFERENCES clean_rooms(id),
    name VARCHAR(128),
    sql_template TEXT,
    approvals JSONB,
    status VARCHAR(20) DEFAULT 'pending',
    created_by BIGINT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS clean_room_runs (
    id BIGSERIAL PRIMARY KEY,
    query_id BIGINT REFERENCES clean_room_queries(id),
    initiated_by BIGINT,
    params JSONB,
    result JSONB,
    epsilon_used DECIMAL(5,2),
    k_anonymity_achieved INT,
    status VARCHAR(20),
    started_at TIMESTAMPTZ DEFAULT NOW(),
    finished_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_clean_room_datasets_room_id ON clean_room_datasets(room_id);
CREATE INDEX IF NOT EXISTS idx_clean_room_queries_room_id ON clean_room_queries(room_id);
CREATE INDEX IF NOT EXISTS idx_clean_room_runs_query_id ON clean_room_runs(query_id);
