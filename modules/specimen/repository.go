package specimen

import (
	"context"
	"fmt"
	"github.com/bayudagr/be-ofs-service/modules/specimen/model"
	"github.com/bayudagr/be-ofs-service/shared/request"

	"github.com/jmoiron/sqlx"
)

type Repository interface {
	ListSpecimen(ctx context.Context, param request.RequestPayload, db *sqlx.DB) (output []model.ListDTO, err error)
}

type repo struct {
}

func NewRepo() Repository {
	return &repo{}
}

func (r *repo) ListSpecimen(ctx context.Context, param request.RequestPayload, db *sqlx.DB) (output []model.ListDTO, err error) {
	err = db.Select(&output, "SELECT * FROM tmspecimen")
	if err != nil {
		fmt.Printf("error: %v", err)
	}

	return output, err
}
