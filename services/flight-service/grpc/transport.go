package grpc

import (
	"context"

	kitgrpc "github.com/go-kit/kit/transport/grpc"

	pb "example.com/flight-service/proto/flightpb"
	"example.com/flight-service/transport"
)

type grpcServer struct {
	pb.UnimplementedFlightServiceServer
	create   kitgrpc.Handler
	getByID  kitgrpc.Handler
	bookSeat kitgrpc.Handler
}

// NewGRPCServer регистрирует gRPC-сервис
func NewGRPCServer(endpoints transport.Endpoints, opts ...kitgrpc.ServerOption) pb.FlightServiceServer {
	return &grpcServer{
		create: kitgrpc.NewServer(
			endpoints.Create,
			decodeCreateRequest,
			encodeCreateResponse,
			opts...,
		),
		getByID: kitgrpc.NewServer(
			endpoints.GetByID,
			decodeGetByIDRequest,
			encodeGetByIDResponse,
			opts...,
		),
		bookSeat: kitgrpc.NewServer(
			endpoints.BookSeat,
			decodeBookSeatRequest,
			encodeBookSeatResponse,
			opts...,
		),
	}
}

func (s *grpcServer) Create(ctx context.Context, req *pb.CreateRequest) (*pb.CreateResponse, error) {
	_, resp, err := s.create.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.CreateResponse), nil
}

func (s *grpcServer) GetByID(ctx context.Context, req *pb.GetByIDRequest) (*pb.GetByIDResponse, error) {
	_, resp, err := s.getByID.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.GetByIDResponse), nil
}

func (s *grpcServer) BookSeat(ctx context.Context, req *pb.BookSeatRequest) (*pb.BookSeatResponse, error) {
	_, resp, err := s.bookSeat.ServeGRPC(ctx, req)
	if err != nil {
		return nil, err
	}
	return resp.(*pb.BookSeatResponse), nil
}

// --- Decoders ---
func decodeCreateRequest(_ context.Context, req interface{}) (interface{}, error) {
	r := req.(*pb.CreateRequest)
	return transport.CreateRequest{
		Flight: pbToFlightDTO(r.Flight),
	}, nil
}

func decodeGetByIDRequest(_ context.Context, req interface{}) (interface{}, error) {
	r := req.(*pb.GetByIDRequest)
	return transport.GetByIDRequest{ID: r.Id}, nil
}

func decodeBookSeatRequest(_ context.Context, req interface{}) (interface{}, error) {
	r := req.(*pb.BookSeatRequest)
	return transport.BookSeatRequest{ID: r.Id}, nil
}

// --- Encoders ---
func encodeCreateResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(transport.CreateResponse)
	errStr := ""
	if r.Err != nil {
		errStr = r.Err.Error()
	}
	return &pb.CreateResponse{Id: r.ID, Error: errStr}, nil
}

func encodeGetByIDResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(transport.GetByIDResponse)
	errStr := ""
	if r.Err != nil {
		errStr = r.Err.Error()
	}
	return &pb.GetByIDResponse{Flight: flightDTOToPb(r.Flight), Error: errStr}, nil
}

func encodeBookSeatResponse(_ context.Context, resp interface{}) (interface{}, error) {
	r := resp.(transport.BookSeatResponse)
	errStr := ""
	if r.Err != nil {
		errStr = r.Err.Error()
	}
	return &pb.BookSeatResponse{Error: errStr}, nil
}

// --- Helpers ---
func pbToFlightDTO(p *pb.Flight) transport.FlightDTO {
	if p == nil {
		return transport.FlightDTO{}
	}
	return transport.FlightDTO{
		ID:             p.Id,
		FlightNumber:   p.FlightNumber,
		Departure:      p.Departure,
		Arrival:        p.Arrival,
		DepartureTime:  p.DepartureTime,
		AvailableSeats: int(p.AvailableSeats),
	}
}

func flightDTOToPb(f transport.FlightDTO) *pb.Flight {
	return &pb.Flight{
		Id:             f.ID,
		FlightNumber:   f.FlightNumber,
		Departure:      f.Departure,
		Arrival:        f.Arrival,
		DepartureTime:  f.DepartureTime,
		AvailableSeats: int32(f.AvailableSeats),
	}
}
