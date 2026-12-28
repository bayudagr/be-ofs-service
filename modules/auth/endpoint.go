package auth

import (
	"context"
	"net/http"

	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/bayudagr/be-ofs-service/shared/response"

	"github.com/go-kit/kit/endpoint"
)

type Endpoints struct {
	CheckAuth endpoint.Endpoint
}

func MakeEndpoints(s Service) Endpoints {
	return Endpoints{

		CheckAuth: func(s Service) endpoint.Endpoint {
			return func(ctx context.Context, request interface{}) (interface{}, error) {
				return CheckAuthEndpoint(ctx, request, s)
			}
		}(s),
	}
}

func CheckAuthEndpoint(ctx context.Context, req interface{}, s Service) (interface{}, error) {
	var errs []interface{}
	payload := req.(request.RequestPayload)
	msg, err := s.CheckAuth(ctx, payload)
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
