CREATE INDEX IF NOT EXISTS idx_kos_rooms_owner_created ON kos_rooms(owner_id, created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_kos_rooms_active_price ON kos_rooms(is_active, price_per_month);