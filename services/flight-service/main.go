// Тест paths-filter: изменён только flight-service
package main

import (
	"flag"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-kit/kit/log"
	"github.com/go-kit/kit/log/level"
	"google.golang.org/grpc"

	mygrpc "example.com/flight-service/grpc"
	myhttp "example.com/flight-service/http"
	"example.com/flight-service/implementation"
	pb "example.com/flight-service/proto/flightpb"
	"example.com/flight-service/repository"
	"example.com/flight-service/transport"
)

func main() {
	httpAddr := flag.String("http.addr", ":8080", "HTTP listen address")
	grpcAddr := flag.String("grpc.addr", ":9090", "gRPC listen address")
	flag.Parse()

	var logger log.Logger
	{
		logger = log.NewLogfmtLogger(os.Stderr)
		logger = log.NewSyncLogger(logger)
		logger = level.NewFilter(logger, level.AllowDebug())
		logger = log.With(logger, "svc", "flight", "ts", log.DefaultTimestampUTC, "caller", log.DefaultCaller)
	}

	level.Info(logger).Log("msg", "service started")
	defer level.Info(logger).Log("msg", "service ended")

	// Сборка слоёв
	repo := repository.NewMemoryRepository()
	svc := implementation.NewService(repo, logger)
	endpoints := transport.MakeEndpoints(svc)

	errs := make(chan error)

	// HTTP
	go func() {
		handler := myhttp.NewService(endpoints, logger)
		level.Info(logger).Log("transport", "HTTP", "addr", *httpAddr)
		errs <- (&http.Server{Addr: *httpAddr, Handler: handler}).ListenAndServe()
	}()

	// gRPC
	go func() {
		listener, err := net.Listen("tcp", *grpcAddr)
		if err != nil {
			errs <- err
			return
		}
		server := grpc.NewServer()
		pb.RegisterFlightServiceServer(server, mygrpc.NewGRPCServer(endpoints))
		level.Info(logger).Log("transport", "gRPC", "addr", *grpcAddr)
		errs <- server.Serve(listener)
	}()

	// Graceful shutdown
	go func() {
		c := make(chan os.Signal, 1)
		signal.Notify(c, syscall.SIGINT, syscall.SIGTERM)
		errs <- fmt.Errorf("%s", <-c)
	}()

	level.Error(logger).Log("exit", <-errs)
}
