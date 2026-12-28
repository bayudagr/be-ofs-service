package general

import (
	"context"
	"github.com/bayudagr/be-ofs-service/modules/myspecimen/general/model"
	"github.com/bayudagr/be-ofs-service/shared/request"
)

type Service interface {
	GetGeneralInfo(ctx context.Context, param request.RequestPayload) (model.GeneralInfo, error)
}
