package event

import (
	"context"
	"github.com/bayudagr/be-ofs-service/modules/myspecimen/event/model"
	"github.com/bayudagr/be-ofs-service/shared/request"
)

type Service interface {
	GetEvent(ctx context.Context, param request.RequestPayload) ([]model.Event, error)
}
