package sys

import (
	"context"
	"net/http"

	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/bayudagr/be-ofs-service/shared/response"

	"github.com/go-kit/kit/endpoint"
)

type Endpoints struct {
	ListDocNumber     endpoint.Endpoint
	ListSpecies       endpoint.Endpoint
	ListOptionSpecies endpoint.Endpoint
}

func MakeEndpoints(s Service) Endpoints {
	return Endpoints{

		ListDocNumber: func(s Service) endpoint.Endpoint {
			return func(ctx context.Context, request interface{}) (interface{}, error) {
				return ListDocNumberEndpoint(ctx, request, s)
			}
		}(s),
		ListSpecies: func(s Service) endpoint.Endpoint {
			return func(ctx context.Context, request interface{}) (interface{}, error) {
				return ListSpeciesEndpoint(ctx, request, s)
			}
		}(s),
		ListOptionSpecies: func(s Service) endpoint.Endpoint {
			return func(ctx context.Context, request interface{}) (interface{}, error) {
				return ListOptionSpeciesEndpoint(ctx, request, s)
			}
		}(s),
	}
}

func ListDocNumberEndpoint(ctx context.Context, req interface{}, s Service) (interface{}, error) {
	var errs []interface{}
	payload := req.(request.RequestPayload)
	msg, err := s.ListDocNumber(ctx, payload)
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

func ListSpeciesEndpoint(ctx context.Context, req interface{}, s Service) (interface{}, error) {
	var errs []interface{}
	payload := req.(request.RequestPayload)
	msg, err := s.ListSpecies(ctx, payload)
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

func ListOptionSpeciesEndpoint(ctx context.Context, req interface{}, s Service) (interface{}, error) {
	var errs []interface{}
	payload := req.(request.RequestPayload)
	msg, err := s.ListOptionSpecies(ctx, payload)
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
