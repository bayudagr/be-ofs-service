package specimen

import (
	"context"
	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/bayudagr/be-ofs-service/shared/response"
	"net/http"

	"github.com/go-kit/kit/endpoint"
)

type Endpoints struct {
	ListSpecimen endpoint.Endpoint
}

func MakeEndpoints(s Service) Endpoints {
	return Endpoints{

		ListSpecimen: func(s Service) endpoint.Endpoint {
			return func(ctx context.Context, request interface{}) (interface{}, error) {
				return ListSpecimenEndpoint(ctx, request, s)
			}
		}(s),
	}
}

func ListSpecimenEndpoint(ctx context.Context, req interface{}, s Service) (interface{}, error) {
	var errs []interface{}
	payload := req.(request.RequestPayload)
	msg, err := s.ListSpecimen(ctx, payload)
	httpCode := http.StatusOK
	if err != nil {
		errs = append(errs, err.Error())
		httpCode = http.StatusUnprocessableEntity
	}
	responseBody := response.Body{Message: "OK", Data: msg, Errors: errs}
	return response.CreateResponseWithStatusCode{
		ResponseJson: responseBody,
		StatusCode:   httpCode,
	}, nil
}
