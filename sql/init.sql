CREATE TABLE IF NOT EXISTS courts (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    sport_type VARCHAR(50) NOT NULL,
    price_per_hour INT NOT NULL
);

CREATE TABLE IF NOT EXISTS bookings (
    id SERIAL PRIMARY KEY,
    court_id INT NOT NULL REFERENCES courts(id),
    customer_name VARCHAR(100) NOT NULL,
    booking_date DATE NOT NULL,
    start_hour INT NOT NULL CHECK (start_hour >= 0 AND start_hour <= 23),
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_court_date_hour UNIQUE (court_id, booking_date, start_hour)
);

INSERT INTO courts (name, sport_type, price_per_hour) VALUES
    ('Lapangan A', 'Badminton', 60000),
    ('Lapangan B', 'Badminton', 60000),
    ('Lapangan C', 'Futsal', 150000);