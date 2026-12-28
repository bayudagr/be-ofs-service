package specimen

import (
	"context"
	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/bayudagr/be-ofs-service/shared/response"
)

type Service interface {
	ListSpecimen(ctx context.Context, param request.RequestPayload) (response.ListResponse, error)
}
