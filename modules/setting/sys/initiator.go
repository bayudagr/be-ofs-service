package sys

import (
	"context"

	"github.com/bayudagr/be-ofs-service/modules/setting/sys/common"

	"github.com/gorilla/mux"
)

func Init(ctx context.Context, r *mux.Router) Service {
	repo := NewRepo()
	docNumberRepo := common.NewDocNumberRepo()
	speciesRepo := common.NewSpeciesRepo()

	service := NewService(repo, docNumberRepo, speciesRepo)
	endpoints := MakeEndpoints(service)
	NewHTTPServer(ctx, endpoints, r)

	return service
}
