package myspecimen

import (
	"context"
	"net/http"

	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/bayudagr/be-ofs-service/shared/response"

	"github.com/go-kit/kit/endpoint"
)

type Endpoints struct {
	ListMySpecimen endpoint.Endpoint
	Get            endpoint.Endpoint
	Update         endpoint.Endpoint
	GetLabel       endpoint.Endpoint
}

func MakeEndpoints(s Service) Endpoints {
	return Endpoints{

		ListMySpecimen: func(s Service) endpoint.Endpoint {
			return func(ctx context.Context, request interface{}) (interface{}, error) {
				return ListMySpecimenEndpoint(ctx, request, s)
			}
		}(s),
		Get: func(s Service) endpoint.Endpoint {
			return func(ctx context.Context, request interface{}) (interface{}, error) {
				return GetEndpoint(ctx, request, s)
			}
		}(s),
		Update: func(s Service) endpoint.Endpoint {
			return func(ctx context.Context, request interface{}) (interface{}, error) {
				return UpdateEndpoint(ctx, request, s)
			}
		}(s),
		GetLabel: func(s Service) endpoint.Endpoint {
			return func(ctx context.Context, request interface{}) (interface{}, error) {
				return GetLabelEndpoint(ctx, request, s)
			}
		}(s),
	}
}

func ListMySpecimenEndpoint(ctx context.Context, req interface{}, s Service) (interface{}, error) {
	var errs []interface{}
	payload := req.(request.RequestPayload)
	msg, err := s.ListMySpecimen(ctx, payload)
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

func GetEndpoint(ctx context.Context, req interface{}, s Service) (interface{}, error) {
	var errs []interface{}
	payload := req.(request.RequestPayload)
	msg, err := s.Get(ctx, payload)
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

func UpdateEndpoint(ctx context.Context, req interface{}, s Service) (interface{}, error) {
	var errs []interface{}
	payload := req.(request.RequestPayload)
	msg, err := s.Update(ctx, payload)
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

func GetLabelEndpoint(ctx context.Context, req interface{}, s Service) (interface{}, error) {
	var errs []interface{}
	payload := req.(request.RequestPayload)
	msg, err := s.Update(ctx, payload)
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
