-- VLApp initial schema (English table and column names)

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Legacy cleanup: replace scaffold users table from initial project version
DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'users' AND column_name = 'name'
    ) AND NOT EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = 'public' AND table_name = 'users' AND column_name = 'full_name'
    ) THEN
        DROP TABLE IF EXISTS users CASCADE;
    END IF;
END $$;

-- Catalogs
CREATE TABLE IF NOT EXISTS currencies (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    code            VARCHAR(3) NOT NULL UNIQUE,
    name            VARCHAR(100) NOT NULL,
    symbol          VARCHAR(10) NOT NULL,
    decimal_places  SMALLINT NOT NULL DEFAULT 2,
    active          BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS payment_statuses (
    id          SERIAL PRIMARY KEY,
    name        VARCHAR(50) NOT NULL UNIQUE,
    description VARCHAR(255)
);

INSERT INTO payment_statuses (id, name, description) VALUES
    (1, 'PENDING',    'Payment initiated but not completed'),
    (2, 'PROCESSING', 'Payment is being processed'),
    (3, 'PAID',       'Payment completed successfully'),
    (4, 'REJECTED',   'Payment was rejected'),
    (5, 'CANCELLED',  'Payment was cancelled'),
    (6, 'REFUNDED',   'Payment was refunded'),
    (7, 'EXPIRED',    'Payment session expired')
ON CONFLICT (id) DO NOTHING;

INSERT INTO currencies (code, name, symbol) VALUES
    ('MXN', 'Mexican Peso', '$'),
    ('USD', 'US Dollar', '$'),
    ('EUR', 'Euro', '€')
ON CONFLICT (code) DO NOTHING;

-- Users & profiles
CREATE TABLE IF NOT EXISTS users (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    full_name               VARCHAR(255) NOT NULL,
    email                   VARCHAR(255) NOT NULL UNIQUE,
    password_hash           TEXT,
    auth_provider           VARCHAR(50) NOT NULL DEFAULT 'email',
    provider_id             VARCHAR(255),
    is_email_private        BOOLEAN NOT NULL DEFAULT FALSE,
    email_verified          BOOLEAN NOT NULL DEFAULT FALSE,
    accepts_cookies         BOOLEAN NOT NULL DEFAULT FALSE,
    membership_points       INTEGER NOT NULL DEFAULT 0,
    accepts_terms           BOOLEAN NOT NULL DEFAULT FALSE,
    terms_accepted_at       TIMESTAMPTZ,
    registered_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_access_at          TIMESTAMPTZ,
    active                  BOOLEAN NOT NULL DEFAULT TRUE,
    CONSTRAINT users_auth_provider_check
        CHECK (auth_provider IN ('email', 'google', 'microsoft', 'apple'))
);

CREATE TABLE IF NOT EXISTS user_profiles (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    phone               VARCHAR(50),
    birth_date          DATE,
    nationality         VARCHAR(100),
    passport            VARCHAR(100),
    address             TEXT,
    city                VARCHAR(100),
    state               VARCHAR(100),
    country             VARCHAR(100),
    postal_code         VARCHAR(20),
    profile_photo_url   TEXT,
    profile_complete    BOOLEAN NOT NULL DEFAULT FALSE,
    updated_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    longitude           VARCHAR(50),
    latitude            VARCHAR(50),
    altitude            VARCHAR(50),
    location_precision  VARCHAR(50),
    location_accuracy   VARCHAR(50),
    altitude_accuracy   VARCHAR(50),
    heading             VARCHAR(50),
    speed               VARCHAR(50),
    location_timestamp  TIMESTAMPTZ,
    location_provider   VARCHAR(100)
);

-- Travel packages
CREATE TABLE IF NOT EXISTS packages (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name            VARCHAR(255) NOT NULL,
    destination     VARCHAR(255) NOT NULL,
    country         VARCHAR(100) NOT NULL,
    description     TEXT,
    days            INTEGER NOT NULL DEFAULT 1,
    nights          INTEGER NOT NULL DEFAULT 0,
    original_price  DECIMAL(12, 2),
    current_price   DECIMAL(12, 2) NOT NULL,
    rating          DECIMAL(3, 2) DEFAULT 0,
    active          BOOLEAN NOT NULL DEFAULT TRUE,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS package_images (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id  UUID NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
    image_url   TEXT NOT NULL,
    sort_order  INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS package_inclusions (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id  UUID NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
    description VARCHAR(500) NOT NULL
);

CREATE TABLE IF NOT EXISTS package_requirements (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id  UUID NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
    description VARCHAR(500) NOT NULL
);

CREATE TABLE IF NOT EXISTS package_clauses (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id  UUID NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
    title       VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    sort_order  INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS package_itinerary (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id  UUID NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
    day_number  INTEGER NOT NULL,
    title       VARCHAR(255) NOT NULL,
    description TEXT,
    UNIQUE (package_id, day_number)
);

CREATE TABLE IF NOT EXISTS package_reviews (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id  UUID NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    rating      INTEGER NOT NULL CHECK (rating BETWEEN 1 AND 5),
    comment     TEXT,
    reviewed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS package_hotels (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    package_id      UUID NOT NULL REFERENCES packages(id) ON DELETE CASCADE,
    hotel_name      VARCHAR(255) NOT NULL,
    star_rating     INTEGER CHECK (star_rating BETWEEN 1 AND 5),
    meal_plan       VARCHAR(100),
    zone            VARCHAR(255),
    description     TEXT
);

CREATE TABLE IF NOT EXISTS hotel_amenities (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    hotel_id    UUID NOT NULL REFERENCES package_hotels(id) ON DELETE CASCADE,
    name        VARCHAR(255) NOT NULL
);

-- Bookings
CREATE TABLE IF NOT EXISTS bookings (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    package_id      UUID NOT NULL REFERENCES packages(id) ON DELETE RESTRICT,
    booking_code    VARCHAR(50) NOT NULL UNIQUE,
    departure_date  DATE NOT NULL,
    return_date     DATE NOT NULL,
    adults          INTEGER NOT NULL DEFAULT 1,
    children        INTEGER NOT NULL DEFAULT 0,
    infants         INTEGER NOT NULL DEFAULT 0,
    total_amount    DECIMAL(12, 2) NOT NULL,
    status          VARCHAR(50) NOT NULL DEFAULT 'pending',
    booked_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (return_date >= departure_date)
);

CREATE TABLE IF NOT EXISTS booking_itinerary (
    id                      UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id              UUID NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    package_itinerary_id    UUID NOT NULL REFERENCES package_itinerary(id) ON DELETE RESTRICT,
    status                  VARCHAR(50) NOT NULL DEFAULT 'scheduled',
    starts_at               TIMESTAMPTZ,
    ends_at                 TIMESTAMPTZ,
    meeting_point           TEXT,
    notes                   TEXT,
    voucher_url             TEXT
);

CREATE TABLE IF NOT EXISTS booking_travelers (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id          UUID NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    full_name           VARCHAR(255) NOT NULL,
    first_name          VARCHAR(100),
    middle_name         VARCHAR(100),
    last_name           VARCHAR(100),
    maternal_last_name  VARCHAR(100),
    birth_date          DATE,
    nationality         VARCHAR(100),
    passport            VARCHAR(100),
    age                 INTEGER,
    visa                VARCHAR(100),
    traveler_type       VARCHAR(50) NOT NULL DEFAULT 'adult'
);

CREATE TABLE IF NOT EXISTS flight_tickets (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id          UUID NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    airline             VARCHAR(100) NOT NULL,
    flight_number       VARCHAR(50) NOT NULL,
    flight_booking_code VARCHAR(100),
    origin              VARCHAR(100) NOT NULL,
    destination         VARCHAR(100) NOT NULL,
    departure_at        TIMESTAMPTZ NOT NULL,
    arrival_at          TIMESTAMPTZ NOT NULL,
    seat                VARCHAR(20)
);

CREATE TABLE IF NOT EXISTS flight_ticket_layovers (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    flight_ticket_id    UUID NOT NULL REFERENCES flight_tickets(id) ON DELETE CASCADE,
    layover_order       INTEGER NOT NULL DEFAULT 1,
    airport             VARCHAR(100) NOT NULL,
    arrival_at          TIMESTAMPTZ,
    departure_at        TIMESTAMPTZ,
    duration_minutes    INTEGER,
    UNIQUE (flight_ticket_id, layover_order)
);

CREATE TABLE IF NOT EXISTS hotel_vouchers (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    booking_id          UUID NOT NULL REFERENCES bookings(id) ON DELETE CASCADE,
    hotel_name          VARCHAR(255) NOT NULL,
    address             TEXT,
    check_in_at         TIMESTAMPTZ NOT NULL,
    check_out_at        TIMESTAMPTZ NOT NULL,
    confirmation_code   VARCHAR(100),
    CHECK (check_out_at > check_in_at)
);

CREATE TABLE IF NOT EXISTS payment_history (
    id                  UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id             UUID NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    booking_id          UUID NOT NULL REFERENCES bookings(id) ON DELETE RESTRICT,
    package_id          UUID NOT NULL REFERENCES packages(id) ON DELETE RESTRICT,
    description         VARCHAR(500) NOT NULL,
    amount              DECIMAL(12, 2) NOT NULL,
    currency_id         UUID NOT NULL REFERENCES currencies(id) ON DELETE RESTRICT,
    status_id           INTEGER NOT NULL REFERENCES payment_statuses(id) ON DELETE RESTRICT,
    payment_reference   VARCHAR(255),
    paid_at             TIMESTAMPTZ,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Indexes
CREATE INDEX IF NOT EXISTS idx_user_profiles_user_id ON user_profiles(user_id);
CREATE INDEX IF NOT EXISTS idx_package_images_package_id ON package_images(package_id);
CREATE INDEX IF NOT EXISTS idx_package_reviews_package_id ON package_reviews(package_id);
CREATE INDEX IF NOT EXISTS idx_bookings_user_id ON bookings(user_id);
CREATE INDEX IF NOT EXISTS idx_bookings_package_id ON bookings(package_id);
CREATE INDEX IF NOT EXISTS idx_payment_history_user_id ON payment_history(user_id);
CREATE INDEX IF NOT EXISTS idx_payment_history_booking_id ON payment_history(booking_id);
