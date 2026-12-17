package transport

import (
	"context"
	"github.com/go-kit/kit/endpoint"
	"lab7-monorepo/services/user-service/user"
)

type CreateRequest struct{ User user.User }
type CreateResponse struct {
	ID  string `json:"id"`
	Err error  `json:"error,omitempty"`
}

type GetByIDRequest struct{ ID string }
type GetByIDResponse struct {
	User user.User `json:"user"`
	Err  error     `json:"error,omitempty"`
}

type Endpoints struct {
	Create  endpoint.Endpoint
	GetByID endpoint.Endpoint
}

func MakeEndpoints(s user.Service) Endpoints {
	return Endpoints{
		Create: func(ctx context.Context, req interface{}) (interface{}, error) {
			r := req.(CreateRequest)
			id, err := s.Create(ctx, r.User)
			return CreateResponse{ID: id, Err: err}, nil
		},
		GetByID: func(ctx context.Context, req interface{}) (interface{}, error) {
			r := req.(GetByIDRequest)
			u, err := s.GetByID(ctx, r.ID)
			return GetByIDResponse{User: u, Err: err}, nil
		},
	}
}