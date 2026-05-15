CREATE TABLE IF NOT EXISTS rooms (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL CHECK (char_length(name) BETWEEN 3 AND 80),
    building TEXT NOT NULL CHECK (char_length(building) BETWEEN 1 AND 60),
    floor INTEGER NOT NULL CHECK (floor BETWEEN -2 AND 50),
    capacity INTEGER NOT NULL CHECK (capacity BETWEEN 1 AND 300),
    equipment JSONB NOT NULL DEFAULT '[]',
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS bookings (
    id UUID PRIMARY KEY,
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,
    title TEXT NOT NULL CHECK (char_length(title) BETWEEN 3 AND 120),
    organizer_name TEXT NOT NULL CHECK (char_length(organizer_name) BETWEEN 2 AND 80),
    organizer_email TEXT NOT NULL CHECK (char_length(organizer_email) BETWEEN 5 AND 120),
    participants INTEGER NOT NULL CHECK (participants BETWEEN 1 AND 300),
    starts_at TIMESTAMPTZ NOT NULL,
    ends_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL CHECK (status IN ('active', 'cancelled', 'completed')),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL,
    CHECK (ends_at > starts_at),
    CHECK (ends_at - starts_at BETWEEN INTERVAL '30 minutes' AND INTERVAL '8 hours')
);
