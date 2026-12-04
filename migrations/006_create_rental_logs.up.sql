CREATE TABLE IF NOT EXISTS rental_logs (
    id BIGSERIAL PRIMARY KEY,
    rental_id BIGINT NOT NULL REFERENCES rentals(id),
    actor_id BIGINT NOT NULL REFERENCES users(id),
    from_status VARCHAR(20),
    to_status VARCHAR(20) NOT NULL CHECK (
        to_status IN (
            'pending',
            'approved',
            'rejected',
            'cancelled',
            'ended'
        )
    ),
    note TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_rental_logs_rental_id
    ON rental_logs(rental_id);

CREATE INDEX IF NOT EXISTS idx_rental_logs_actor_id
    ON rental_logs(actor_id);
