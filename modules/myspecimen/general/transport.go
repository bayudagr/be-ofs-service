package general

import (
	"context"
	"github.com/bayudagr/be-ofs-service/shared/response"
	"github.com/bayudagr/be-ofs-service/shared/utils/auth"

	httpTransport "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
)

func NewHTTPServer(ctx context.Context, endpoints Endpoints, r *mux.Router) {
	apiV1 := r.PathPrefix("/v1").Subrouter()
	apiV1myspecimen := apiV1.PathPrefix("/ofs/myspecimen").Subrouter()
	apiV1myspecimen.Methods("POST").Path("/get-generalinfo").Handler(httpTransport.NewServer(
		auth.Middleware(endpoints.GetGeneralInfo),
		decodeListSpecimenRequest,
		response.EncodeJsonWithStatusCode,
	))
}
