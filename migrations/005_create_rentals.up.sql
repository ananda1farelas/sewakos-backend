CREATE TABLE IF NOT EXISTS rentals (
    id BIGSERIAL PRIMARY KEY,
    tenant_id BIGINT NOT NULL REFERENCES users(id),
    room_id BIGINT NOT NULL REFERENCES kos_rooms(id),
    start_date DATE NOT NULL,
    duration_months INTEGER NOT NULL CHECK (duration_months >= 1),
    end_date DATE NOT NULL,
    total_price BIGINT NOT NULL CHECK (total_price >= 0),
    status VARCHAR(20) NOT NULL CHECK (
        status IN (
            'pending',
            'approved',
            'rejected',
            'cancelled',
            'ended'
        )
    ),
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT rentals_valid_period CHECK (end_date > start_date)
);

CREATE INDEX IF NOT EXISTS idx_rentals_tenant_status
    ON rentals(tenant_id, status);

CREATE INDEX IF NOT EXISTS idx_rentals_room_status_period
    ON rentals(room_id, status, start_date, end_date);