package model

import (
	"errors"
	"time"
)

var (
	ErrCourtNotFound     = errors.New("lapangan tidak ditemukan")
	ErrBookingNotFound   = errors.New("booking tidak ditemukan")
	ErrSlotAlreadyBooked = errors.New("lapangan sudah dipesan pada tanggal dan jam tersebut")
	ErrInvalidInput      = errors.New("input tidak valid")
)

type Court struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	SportType    string `json:"sport_type"`
	PricePerHour int    `json:"price_per_hour"`
}

type Booking struct {
	ID           int       `json:"id"`
	CourtID      int       `json:"court_id"`
	CustomerName string    `json:"customer_name"`
	BookingDate  string    `json:"booking_date"`
	StartHour    int       `json:"start_hour"`
	CreatedAt    time.Time `json:"created_at"`
}

type CreateBookingRequest struct {
	CourtID      int    `json:"court_id"`
	CustomerName string `json:"customer_name"`
	BookingDate  string `json:"booking_date"`
	StartHour    int    `json:"start_hour"`
}