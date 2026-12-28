package auth

import (
	"context"

	"github.com/bayudagr/be-ofs-service/modules/auth/model"
	"github.com/bayudagr/be-ofs-service/shared/request"
)

type Service interface {
	CheckAuth(ctx context.Context, param request.RequestPayload) (model.LoginResponse, error)
}
