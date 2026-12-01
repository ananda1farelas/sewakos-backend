CREATE TABLE IF NOT EXISTS kos_rooms (
 id BIGSERIAL PRIMARY KEY,
 owner_id BIGINT NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 code VARCHAR(20) NOT NULL,
 name VARCHAR(120) NOT NULL,
 address VARCHAR(500) NOT NULL,
 gender_type VARCHAR(10) NOT NULL CHECK (gender_type IN ('putra','putri','campur')),
 price_per_month BIGINT NOT NULL CHECK (price_per_month > 0),
 facilities TEXT[] NOT NULL DEFAULT '{}',
 is_active BOOLEAN NOT NULL DEFAULT TRUE,
 version BIGINT NOT NULL DEFAULT 1 CHECK (version > 0),
 created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 UNIQUE(owner_id, code)
);