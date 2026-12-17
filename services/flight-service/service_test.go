package main

import (
	"context"
	"testing"

	"example.com/flight-service/flight"
	"example.com/flight-service/implementation"
	"example.com/flight-service/repository"
	"github.com/go-kit/kit/log"
)

func TestFlightService(t *testing.T) {
	// 1. Инициализация
	repo := repository.NewMemoryRepository()
	svc := implementation.NewService(repo, log.NewNopLogger()) // logger можно передать nil для теста
	ctx := context.Background()

	// 2. Тест создания рейса
	newFlight := flight.Flight{
		FlightNumber:   "SU999",
		Departure:      "Moscow",
		Arrival:        "Sochi",
		AvailableSeats: 2,
	}
	id, err := svc.Create(ctx, newFlight)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	if id == "" {
		t.Fatal("Expected non-empty ID")
	}

	// 3. Тест получения рейса
	f, err := svc.GetByID(ctx, id)
	if err != nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if f.FlightNumber != "SU999" {
		t.Errorf("Expected SU999, got %s", f.FlightNumber)
	}

	// 4. Тест бронирования места
	err = svc.BookSeat(ctx, id)
	if err != nil {
		t.Fatalf("BookSeat failed: %v", err)
	}

	// Проверка, что мест стало меньше
	f, _ = svc.GetByID(ctx, id)
	if f.AvailableSeats != 1 {
		t.Errorf("Expected 1 seat left, got %d", f.AvailableSeats)
	}

	// 5. Тест ошибки: рейс не найден
	_, err = svc.GetByID(ctx, "non-existent-id")
	if err == nil {
		t.Fatal("Expected error for non-existent ID")
	}
}
