CREATE INDEX IF NOT EXISTS idx_rooms_building_floor_name
    ON rooms (building, floor, name);

CREATE UNIQUE INDEX IF NOT EXISTS idx_rooms_unique_identity
    ON rooms (lower(name), lower(building), floor);

CREATE INDEX IF NOT EXISTS idx_bookings_room_period_active
    ON bookings (room_id, starts_at, ends_at)
    WHERE status = 'active';

CREATE INDEX IF NOT EXISTS idx_bookings_starts_at
    ON bookings (starts_at);
