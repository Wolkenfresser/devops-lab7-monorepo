@echo off
grpcurl -plaintext -import-path ./proto -proto flight.proto -d "{\"id\":\"de20db4e-27fc-41b9-9c7c-52065371dd43\"}" localhost:9090 flightpb.FlightService/BookSeat
