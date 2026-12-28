package sys

import (
	"context"

	"github.com/bayudagr/be-ofs-service/shared/response"
	"github.com/bayudagr/be-ofs-service/shared/utils/auth"

	httpTransport "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
)

func NewHTTPServer(ctx context.Context, endpoints Endpoints, r *mux.Router) {
	apiV1 := r.PathPrefix("/v1").Subrouter()
	apiV1DocNumber := apiV1.PathPrefix("/ofs/setting/sys/docnumber").Subrouter()
	apiV1DocNumber.Methods("POST").Path("/list").Handler(httpTransport.NewServer(
		auth.Middleware(endpoints.ListDocNumber),
		decodeListDocnoRequest,
		response.EncodeJsonWithStatusCode,
	))

	apiV1Species := apiV1.PathPrefix("/ofs/setting/species").Subrouter()
	apiV1Species.Methods("POST").Path("/list").Handler(httpTransport.NewServer(
		auth.Middleware(endpoints.ListSpecies),
		decodeListSpeciesRequest,
		response.EncodeJsonWithStatusCode,
	))
	apiV1Species.Methods("POST").Path("/listoption").Handler(httpTransport.NewServer(
		auth.Middleware(endpoints.ListOptionSpecies),
		decodeListSpeciesRequest,
		response.EncodeJsonWithStatusCode,
	))
}
