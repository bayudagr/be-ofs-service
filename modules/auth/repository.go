package auth

import (
	"context"
	"fmt"

	"github.com/bayudagr/be-ofs-service/modules/auth/model"
	"github.com/bayudagr/be-ofs-service/shared/connection"
	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/doug-martin/goqu/v9"

	"github.com/jmoiron/sqlx"
)

type Repository interface {
	GetUserCredential(ctx context.Context, param request.RequestPayload, db *sqlx.DB) (output []model.GetUserCredentialResponse, err error)
}

type repo struct {
}

func NewRepo() Repository {
	return &repo{}
}

func (r *repo) GetUserCredential(ctx context.Context, param request.RequestPayload, db *sqlx.DB) (output []model.GetUserCredentialResponse, err error) {
	dialect := connection.New(db).GetDialect()

	dataBody := param.Body.(model.GetUserCredentialPayload)
	if dataBody.UserName == "" || dataBody.UserPassword == "" {
		err = fmt.Errorf("username and password must be provided")
		return nil, err
	}
	sql, args, err := dialect.Select(
		goqu.I("user_name"),
		goqu.I("user_password"),
	).From(
		goqu.T("tmuser").As("a"),
	).Where(
		goqu.I("user_name").Eq(dataBody.UserName),
	).Prepared(true).ToSQL()

	if err != nil {
		return nil, fmt.Errorf("failed to build SQL query: %w", err)
	}

	result, _, _, err := connection.QueryMapScan(db, sql, args)
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	output = make([]model.GetUserCredentialResponse, len(result))
	for i, row := range result {
		output[i] = model.GetUserCredentialResponse{
			UserName:     row["USER_NAME"].(string),
			UserPassword: row["USER_PASSWORD"].(string),
		}
	}

	return output, nil
}
