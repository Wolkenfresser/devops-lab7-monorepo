@echo off
grpcurl -plaintext -import-path ./proto -proto flight.proto -d "{\"flight\":{\"flight_number\":\"SU777\",\"departure\":\"Moscow\",\"arrival\":\"Dubai\",\"available_seats\":300}}" localhost:9090 flightpb.FlightService/Create
