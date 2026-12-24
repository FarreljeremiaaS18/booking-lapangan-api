package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"booking-lapangan-api/internal/model"
	"booking-lapangan-api/internal/service"
)

type BookingHandler struct {
	svc *service.BookingService
}

func NewBookingHandler(svc *service.BookingService) *BookingHandler {
	return &BookingHandler{svc: svc}
}

func (h *BookingHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /courts", h.GetCourts)
	mux.HandleFunc("GET /bookings/{id}", h.GetBookingByID)
	mux.HandleFunc("POST /bookings", h.CreateBooking)
}

func (h *BookingHandler) GetCourts(w http.ResponseWriter, r *http.Request) {
	courts, err := h.svc.ListCourts(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "gagal mengambil data lapangan"})
		return
	}
	writeJSON(w, http.StatusOK, courts)
}

func (h *BookingHandler) GetBookingByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "id booking harus berupa angka"})
		return
	}

	booking, err := h.svc.GetBooking(r.Context(), id)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrInvalidInput):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		case errors.Is(err, model.ErrBookingNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "terjadi kesalahan pada server"})
		}
		return
	}

	writeJSON(w, http.StatusOK, booking)
}

func (h *BookingHandler) CreateBooking(w http.ResponseWriter, r *http.Request) {
	var req model.CreateBookingRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "format JSON tidak valid"})
		return
	}

	booking, err := h.svc.CreateBooking(r.Context(), req)
	if err != nil {
		switch {
		case errors.Is(err, model.ErrInvalidInput):
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		case errors.Is(err, model.ErrCourtNotFound):
			writeJSON(w, http.StatusNotFound, map[string]string{"error": err.Error()})
		case errors.Is(err, model.ErrSlotAlreadyBooked):
			writeJSON(w, http.StatusConflict, map[string]string{"error": err.Error()})
		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "terjadi kesalahan pada server"})
		}
		return
	}

	writeJSON(w, http.StatusCreated, booking)
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}