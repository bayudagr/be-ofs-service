package specimen

import (
	"context"
	"errors"
	"github.com/bayudagr/be-ofs-service/shared/connection"
	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/bayudagr/be-ofs-service/shared/response"
)

type service struct {
	repository Repository
}

func NewService(repo Repository) Service {
	return &service{
		repository: repo,
	}
}

func (s service) ListSpecimen(ctx context.Context, param request.RequestPayload) (output response.ListResponse, err error) {
	db, err := connection.GetDBConnection(ctx)
	if err != nil {
		errDb := errors.New("failed processing request")
		return output, errDb
	}
	defer db.Close()

	result, err := s.repository.ListSpecimen(ctx, param, db)
	output.List = result

	return output, err
}
