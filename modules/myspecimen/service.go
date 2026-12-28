package myspecimen

import (
	"context"

	"github.com/bayudagr/be-ofs-service/modules/myspecimen/model"
	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/bayudagr/be-ofs-service/shared/response"
)

type Service interface {
	ListMySpecimen(ctx context.Context, param request.RequestPayload) (response.ListResponse, error)
	Get(ctx context.Context, param request.RequestPayload) (model.GetResponse, error)
	Update(ctx context.Context, param request.RequestPayload) (model.UpdateResponse, error)
	GetLabel(ctx context.Context, param request.RequestPayload) (response.ListResponse, error)
}
