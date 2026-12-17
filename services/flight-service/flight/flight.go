package flight

import "context"

// Flight — сущность авиарейса
type Flight struct {
	ID             string `json:"id,omitempty"`
	FlightNumber   string `json:"flight_number"`
	Departure      string `json:"departure"`
	Arrival        string `json:"arrival"`
	DepartureTime  int64  `json:"departure_time,omitempty"`
	AvailableSeats int    `json:"available_seats"`
}

// Service — интерфейс бизнес-логики
type Service interface {
	Create(ctx context.Context, flight Flight) (string, error)
	GetByID(ctx context.Context, id string) (Flight, error)
	BookSeat(ctx context.Context, id string) error
}

// Repository — интерфейс хранилища
type Repository interface {
	CreateFlight(ctx context.Context, flight Flight) error
	GetFlightByID(ctx context.Context, id string) (Flight, error)
	BookFlightSeat(ctx context.Context, id string) error
}