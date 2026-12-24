package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"booking-lapangan-api/internal/handler"
	"booking-lapangan-api/internal/repository"
	"booking-lapangan-api/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:password123@127.0.0.1:5433/booking_lapangan?sslmode=disable"
	}

	ctx := context.Background()
	dbPool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("gagal membuat pool database: %v", err)
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		log.Fatalf("gagal terhubung ke database: %v", err)
	}
	log.Println("berhasil terhubung ke PostgreSQL")

	bookingRepo := repository.NewBookingRepository(dbPool)
	bookingSvc := service.NewBookingService(bookingRepo)
	bookingHandler := handler.NewBookingHandler(bookingSvc)

	mux := http.NewServeMux()
	bookingHandler.RegisterRoutes(mux)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("server berjalan di http://localhost:%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}