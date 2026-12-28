package auth

import (
	"context"

	"github.com/bayudagr/be-ofs-service/shared/response"
	"github.com/bayudagr/be-ofs-service/shared/utils/auth"

	httpTransport "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
)

func NewHTTPServer(ctx context.Context, endpoints Endpoints, r *mux.Router) {
	apiV1 := r.PathPrefix("/v1").Subrouter()
	apiV1auth := apiV1.PathPrefix("/auth").Subrouter()
	apiV1auth.Methods("POST").Path("/login").Handler(httpTransport.NewServer(
		auth.Middleware(endpoints.CheckAuth),
		decodeAuthRequest,
		response.EncodeJsonWithStatusCode,
	))
}
