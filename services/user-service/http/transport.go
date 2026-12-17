package http

import (
	"context"
	"encoding/json"
	"net/http"
	"github.com/gorilla/mux"
	kithttp "github.com/go-kit/kit/transport/http"
	"lab7-monorepo/services/user-service/transport"
)

func NewService(endpoints transport.Endpoints) http.Handler {
	r := mux.NewRouter()
	r.Methods("POST").Path("/users").Handler(kithttp.NewServer(
		endpoints.Create,
		func(_ context.Context, req *http.Request) (interface{}, error) {
			var t transport.CreateRequest
			json.NewDecoder(req.Body).Decode(&t.User)
			return t, nil
		},
		func(_ context.Context, w http.ResponseWriter, resp interface{}) error {
			return json.NewEncoder(w).Encode(resp)
		},
	))
	r.Methods("GET").Path("/users/{id}").Handler(kithttp.NewServer(
		endpoints.GetByID,
		func(_ context.Context, req *http.Request) (interface{}, error) {
			return transport.GetByIDRequest{ID: mux.Vars(req)["id"]}, nil
		},
		func(_ context.Context, w http.ResponseWriter, resp interface{}) error {
			return json.NewEncoder(w).Encode(resp)
		},
	))
	return r
}