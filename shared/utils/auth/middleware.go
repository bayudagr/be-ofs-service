package auth

import (
	"context"
	"github.com/bayudagr/be-ofs-service/shared/request"

	"github.com/go-kit/kit/endpoint"
)

func Middleware(next endpoint.Endpoint) endpoint.Endpoint {
	return func(ctx context.Context, req interface{}) (interface{}, error) {
		payload := req.(request.RequestPayload)
		return next(ctx, payload)
	}
}
