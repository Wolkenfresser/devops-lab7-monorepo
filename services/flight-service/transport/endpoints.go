package transport

import (
	"context"

	"github.com/go-kit/kit/endpoint"

	"example.com/flight-service/flight"
)

// FlightDTO — копия flight.Flight для использования в эндпоинтах
type FlightDTO struct {
	ID             string `json:"id,omitempty"`
	FlightNumber   string `json:"flight_number"`
	Departure      string `json:"departure"`
	Arrival        string `json:"arrival"`
	DepartureTime  int64  `json:"departure_time,omitempty"`
	AvailableSeats int    `json:"available_seats"`
}

// DTO для запросов и ответов
type CreateRequest struct {
	Flight FlightDTO
}
type CreateResponse struct {
	ID  string `json:"id"`
	Err error  `json:"error,omitempty"`
}

type GetByIDRequest struct {
	ID string `json:"id"`
}
type GetByIDResponse struct {
	Flight FlightDTO `json:"flight"`
	Err    error     `json:"error,omitempty"`
}

type BookSeatRequest struct {
	ID string `json:"id"`
}
type BookSeatResponse struct {
	Err error `json:"error,omitempty"`
}

// Endpoints — набор эндпоинтов сервиса
type Endpoints struct {
	Create   endpoint.Endpoint
	GetByID  endpoint.Endpoint
	BookSeat endpoint.Endpoint
}

// MakeEndpoints создаёт эндпоинты
func MakeEndpoints(s flight.Service) Endpoints {
	return Endpoints{
		Create:   makeCreateEndpoint(s),
		GetByID:  makeGetByIDEndpoint(s),
		BookSeat: makeBookSeatEndpoint(s),
	}
}

func makeCreateEndpoint(s flight.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(CreateRequest)
		// Конвертируем DTO в доменную модель
		f := flight.Flight{
			FlightNumber:   req.Flight.FlightNumber,
			Departure:      req.Flight.Departure,
			Arrival:        req.Flight.Arrival,
			AvailableSeats: req.Flight.AvailableSeats,
		}
		id, err := s.Create(ctx, f)
		return CreateResponse{ID: id, Err: err}, nil
	}
}

func makeGetByIDEndpoint(s flight.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(GetByIDRequest)
		f, err := s.GetByID(ctx, req.ID)
		// Конвертируем доменную модель в DTO
		dto := FlightDTO{
			ID:             f.ID,
			FlightNumber:   f.FlightNumber,
			Departure:      f.Departure,
			Arrival:        f.Arrival,
			DepartureTime:  f.DepartureTime,
			AvailableSeats: f.AvailableSeats,
		}
		return GetByIDResponse{Flight: dto, Err: err}, nil
	}
}

func makeBookSeatEndpoint(s flight.Service) endpoint.Endpoint {
	return func(ctx context.Context, request interface{}) (interface{}, error) {
		req := request.(BookSeatRequest)
		err := s.BookSeat(ctx, req.ID)
		return BookSeatResponse{Err: err}, nil
	}
}
