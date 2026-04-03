CREATE TABLE users (
    id UUID PRIMARY KEY,
    email TEXT NOT NULL UNIQUE,
    role TEXT NOT NULL CHECK (role IN ('admin', 'user')),
    created_at TIMESTAMPTZ DEFAULT NOW()
);


CREATE TABLE rooms (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    capacity INT,
    created_at TIMESTAMPTZ DEFAULT NOW()
);


CREATE TABLE schedules (
    id UUID PRIMARY KEY,
    room_id UUID NOT NULL UNIQUE REFERENCES rooms(id) ON DELETE CASCADE,

    days_of_week INT[] NOT NULL CHECK (
        array_length(days_of_week, 1) > 0
        AND days_of_week <@ ARRAY[1,2,3,4,5,6,7]
    ),

    start_time TIME NOT NULL,
    end_time TIME NOT NULL CHECK (end_time > start_time),

    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE slots (
    id UUID PRIMARY KEY,
    room_id UUID NOT NULL REFERENCES rooms(id) ON DELETE CASCADE,

    start_time TIMESTAMPTZ NOT NULL,
    end_time TIMESTAMPTZ NOT NULL CHECK (end_time > start_time),

    created_at TIMESTAMPTZ DEFAULT NOW(),

    UNIQUE (room_id, start_time)
);

CREATE TABLE bookings (
    id UUID PRIMARY KEY,
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    slot_id UUID NOT NULL REFERENCES slots(id) ON DELETE CASCADE,

    status TEXT NOT NULL CHECK (status IN ('active', 'cancelled')),

    conference_link TEXT,

    created_at TIMESTAMPTZ DEFAULT NOW()
);

CREATE UNIQUE INDEX unique_active_booking_per_slot
ON bookings(slot_id)
WHERE status = 'active';

CREATE INDEX idx_slots_room_time
ON slots(room_id, start_time);

CREATE INDEX idx_bookings_user
ON bookings(user_id);