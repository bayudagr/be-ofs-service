package general

import (
	"context"
	"errors"
	"fmt"
	"github.com/bayudagr/be-ofs-service/modules/myspecimen/general/model"
	"github.com/bayudagr/be-ofs-service/shared/connection"
	"github.com/bayudagr/be-ofs-service/shared/request"
)

type service struct {
	repository Repository
}

func NewService(repo Repository) Service {
	return &service{
		repository: repo,
	}
}

func (s service) GetGeneralInfo(ctx context.Context, param request.RequestPayload) (output model.GeneralInfo, err error) {
	db, err := connection.GetDBConnection(ctx)
	if err != nil {
		errDb := errors.New("failed processing request")
		return output, errDb
	}
	defer db.Close()

	dataBody := param.Body.(model.GetPayload)
	result, err := s.repository.GetGeneralInfo(ctx, dataBody.MySpecCode, db)
	fmt.Println(result)
	// output.List = result

	return output, err
}
