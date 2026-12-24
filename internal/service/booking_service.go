package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"booking-lapangan-api/internal/model"
	"booking-lapangan-api/internal/repository"
)

type BookingService struct {
	repo *repository.BookingRepository
}

func NewBookingService(repo *repository.BookingRepository) *BookingService {
	return &BookingService{repo: repo}
}

func (s *BookingService) ListCourts(ctx context.Context) ([]model.Court, error) {
	return s.repo.GetAllCourts(ctx)
}

func (s *BookingService) GetBooking(ctx context.Context, id int) (*model.Booking, error) {
	if id <= 0 {
		return nil, fmt.Errorf("%w: id booking harus lebih dari 0", model.ErrInvalidInput)
	}
	return s.repo.GetBookingByID(ctx, id)
}

func (s *BookingService) CreateBooking(ctx context.Context, req model.CreateBookingRequest) (*model.Booking, error) {
	req.CustomerName = strings.TrimSpace(req.CustomerName)
	if req.CourtID <= 0 {
		return nil, fmt.Errorf("%w: court_id harus lebih dari 0", model.ErrInvalidInput)
	}
	if req.CustomerName == "" {
		return nil, fmt.Errorf("%w: customer_name tidak boleh kosong", model.ErrInvalidInput)
	}
	if req.StartHour < 6 || req.StartHour > 22 {
		return nil, fmt.Errorf("%w: start_hour harus antara 6 sampai 22", model.ErrInvalidInput)
	}

	parsedDate, err := time.Parse("2006-01-02", req.BookingDate)
	if err != nil {
		return nil, fmt.Errorf("%w: format booking_date harus YYYY-MM-DD", model.ErrInvalidInput)
	}

	return s.repo.CreateBooking(ctx, req.CourtID, req.CustomerName, parsedDate, req.StartHour)
}