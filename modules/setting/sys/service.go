package sys

import (
	"context"

	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/bayudagr/be-ofs-service/shared/response"
)

type Service interface {
	ListDocNumber(ctx context.Context, param request.RequestPayload) (response.ListColumnResponse, error)
	ListSpecies(ctx context.Context, param request.RequestPayload) (response.ListColumnResponse, error)
	ListOptionSpecies(ctx context.Context, param request.RequestPayload) (response.ListColumnResponse, error)
}
