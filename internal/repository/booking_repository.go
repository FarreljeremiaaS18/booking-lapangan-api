package repository

import (
	"context"
	"errors"
	"time"

	"booking-lapangan-api/internal/model"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BookingRepository struct {
	db *pgxpool.Pool
}

func NewBookingRepository(db *pgxpool.Pool) *BookingRepository {
	return &BookingRepository{db: db}
}

func (r *BookingRepository) GetAllCourts(ctx context.Context) ([]model.Court, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, name, sport_type, price_per_hour
		FROM courts
		ORDER BY id ASC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	courts := make([]model.Court, 0)
	for rows.Next() {
		var c model.Court
		if err := rows.Scan(&c.ID, &c.Name, &c.SportType, &c.PricePerHour); err != nil {
			return nil, err
		}
		courts = append(courts, c)
	}
	return courts, rows.Err()
}

func (r *BookingRepository) GetBookingByID(ctx context.Context, id int) (*model.Booking, error) {
	var b model.Booking
	err := r.db.QueryRow(ctx, `
		SELECT id, court_id, customer_name, TO_CHAR(booking_date, 'YYYY-MM-DD'), start_hour, created_at
		FROM bookings
		WHERE id = $1
	`, id).Scan(&b.ID, &b.CourtID, &b.CustomerName, &b.BookingDate, &b.StartHour, &b.CreatedAt)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrBookingNotFound
		}
		return nil, err
	}
	return &b, nil
}

func (r *BookingRepository) CreateBooking(ctx context.Context, courtId int, customerName string, bookingDate time.Time, startHour int) (*model.Booking, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var existingcourtID int
	err = tx.QueryRow(ctx, `SELECT id FROM courts WHERE id = $1 FOR UPDATE`, courtId).Scan(&existingcourtID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, model.ErrCourtNotFound
		}
		return nil, err
	}

var b model.Booking
	err = tx.QueryRow(ctx, `
		INSERT INTO bookings (court_id, customer_name, booking_date, start_hour)
		VALUES ($1, $2, $3, $4)
		RETURNING id, court_id, customer_name, TO_CHAR(booking_date, 'YYYY-MM-DD'), start_hour, created_at
	`, courtId, customerName, bookingDate, startHour).Scan(
		&b.ID, &b.CourtID, &b.CustomerName, &b.BookingDate, &b.StartHour, &b.CreatedAt,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, model.ErrSlotAlreadyBooked
		}
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &b, nil
}


