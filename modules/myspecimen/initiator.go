package myspecimen

import (
	"context"
	"github.com/bayudagr/be-ofs-service/modules/myspecimen/event"
	"github.com/bayudagr/be-ofs-service/modules/myspecimen/general"

	"github.com/gorilla/mux"
)

func Init(ctx context.Context, r *mux.Router) Service {
	repo := NewRepo()
	generalInfoRepo := general.NewRepo()
	eventRepo := event.NewRepo()

	service := NewService(repo, generalInfoRepo, eventRepo)
	endpoints := MakeEndpoints(service)
	NewHTTPServer(ctx, endpoints, r)

	return service
}
