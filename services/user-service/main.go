package main

import (
	"flag"
	"net/http" // ← стандартный пакет (для http.ListenAndServe)

	httptransport "lab7-monorepo/services/user-service/http" // ← АЛИАС!
	"lab7-monorepo/services/user-service/implementation"
	"lab7-monorepo/services/user-service/repository"
	"lab7-monorepo/services/user-service/transport"
)

func main() {
	addr := flag.String("addr", ":8081", "HTTP address")
	flag.Parse()

	repo := repository.NewMemoryRepository()
	svc := implementation.NewService(repo)
	endpoints := transport.MakeEndpoints(svc)
	handler := httptransport.NewService(endpoints) // ← используем алиас

	http.ListenAndServe(*addr, handler)
}
