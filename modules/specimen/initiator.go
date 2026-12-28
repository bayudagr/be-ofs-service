package specimen

import (
	"context"

	"github.com/gorilla/mux"
)

func Init(ctx context.Context, r *mux.Router) Service {
	repo := NewRepo()

	service := NewService(repo)
	endpoints := MakeEndpoints(service)
	NewHTTPServer(ctx, endpoints, r)

	return service
}
