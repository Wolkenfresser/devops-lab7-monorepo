package repository

import (
	"context"
	"sync"

	"example.com/flight-service/flight"
)

type memoryRepo struct {
	mu      sync.RWMutex
	flights map[string]flight.Flight
}

// NewMemoryRepository создаёт in-memory хранилище рейсов
func NewMemoryRepository() flight.Repository {
	return &memoryRepo{flights: make(map[string]flight.Flight)}
}

func (r *memoryRepo) CreateFlight(ctx context.Context, f flight.Flight) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.flights[f.ID] = f
	return nil
}

func (r *memoryRepo) GetFlightByID(ctx context.Context, id string) (flight.Flight, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	f, ok := r.flights[id]
	if !ok {
		return flight.Flight{}, flight.ErrFlightNotFound
	}
	return f, nil
}

func (r *memoryRepo) BookFlightSeat(ctx context.Context, id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	f, ok := r.flights[id]
	if !ok {
		return flight.ErrFlightNotFound
	}
	if f.AvailableSeats <= 0 {
		return flight.ErrNoSeatsLeft
	}
	f.AvailableSeats--
	r.flights[id] = f
	return nil
}