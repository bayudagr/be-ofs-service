package general

import (
	"context"
	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/bayudagr/be-ofs-service/shared/response"
	"net/http"

	"github.com/go-kit/kit/endpoint"
)

type Endpoints struct {
	GetGeneralInfo endpoint.Endpoint
}

func MakeEndpoints(s Service) Endpoints {
	return Endpoints{

		GetGeneralInfo: func(s Service) endpoint.Endpoint {
			return func(ctx context.Context, request interface{}) (interface{}, error) {
				return GetGeneralInfoEndpoint(ctx, request, s)
			}
		}(s),
	}
}

func GetGeneralInfoEndpoint(ctx context.Context, req interface{}, s Service) (interface{}, error) {
	var errs []interface{}
	payload := req.(request.RequestPayload)
	msg, err := s.GetGeneralInfo(ctx, payload)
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
