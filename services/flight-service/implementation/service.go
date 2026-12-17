package implementation

import (
	"context"
	"time"

	"github.com/go-kit/kit/log"
	"github.com/go-kit/kit/log/level"
	"github.com/google/uuid"

	"example.com/flight-service/flight"
)

type service struct {
	repository flight.Repository
	logger     log.Logger
}

// NewService создаёт экземпляр сервиса рейсов
func NewService(repo flight.Repository, logger log.Logger) flight.Service {
	return &service{repository: repo, logger: logger}
}

func (s *service) Create(ctx context.Context, f flight.Flight) (string, error) {
	logger := log.With(s.logger, "method", "Create")

	id := uuid.New().String()
	f.ID = id
	f.DepartureTime = time.Now().Unix()

	if err := s.repository.CreateFlight(ctx, f); err != nil {
		level.Error(logger).Log("err", err)
		return "", flight.ErrCmdRepository
	}
	return id, nil
}

func (s *service) GetByID(ctx context.Context, id string) (flight.Flight, error) {
	logger := log.With(s.logger, "method", "GetByID")

	f, err := s.repository.GetFlightByID(ctx, id)
	if err != nil {
		level.Error(logger).Log("err", err)
		return f, flight.ErrFlightNotFound
	}
	return f, nil
}

func (s *service) BookSeat(ctx context.Context, id string) error {
	logger := log.With(s.logger, "method", "BookSeat")

	if err := s.repository.BookFlightSeat(ctx, id); err != nil {
		level.Error(logger).Log("err", err)
		return err
	}
	return nil
}