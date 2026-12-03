CREATE INDEX IF NOT EXISTS idx_kos_rooms_active_gender_price ON kos_rooms(is_active, gender_type, price_per_month);
CREATE INDEX IF NOT EXISTS idx_kos_rooms_created_id ON kos_rooms(created_at DESC, id DESC);
CREATE INDEX IF NOT EXISTS idx_kos_rooms_facilities ON kos_rooms USING GIN(facilities);
