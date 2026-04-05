CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE showers (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    dormitory_id UUID        NOT NULL,
    location     VARCHAR(255) NOT NULL DEFAULT '',
    schedule     JSONB       NOT NULL DEFAULT '[]'::jsonb,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_showers_dormitory ON showers(dormitory_id);

CREATE TABLE washing_machines (
    id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    dormitory_id UUID        NOT NULL,
    location     VARCHAR(255) NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_washing_machines_dormitory ON washing_machines(dormitory_id);

CREATE TABLE washing_machine_bookings (
    id                 UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
    washing_machine_id UUID        NOT NULL REFERENCES washing_machines(id) ON DELETE CASCADE,
    user_id            UUID        NOT NULL,
    booking_date       DATE        NOT NULL,
    from_minutes       SMALLINT    NOT NULL CHECK (from_minutes >= 0 AND from_minutes <= 1440),
    till_minutes       SMALLINT    NOT NULL CHECK (till_minutes >= 0 AND till_minutes <= 1440),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (washing_machine_id, booking_date, from_minutes)
);

CREATE INDEX idx_wm_bookings_machine_date ON washing_machine_bookings(washing_machine_id, booking_date);
