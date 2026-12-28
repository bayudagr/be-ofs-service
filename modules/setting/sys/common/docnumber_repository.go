package common

import (
	"context"

	"github.com/bayudagr/be-ofs-service/shared/connection"
	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/bayudagr/be-ofs-service/shared/response"

	"github.com/doug-martin/goqu/v9"
	"github.com/jmoiron/sqlx"
)

type DocNumberRepository interface {
	ListDocNumber(ctx context.Context, param request.RequestPayload, db *sqlx.DB) (output response.ListColumnResponse, err error)
	GetSetting(ctx context.Context, code string, tx *sqlx.Tx) (output []ListDocNumberDTO, err error)
	IncSeq(ctx context.Context, code string, data map[string]interface{}, tx *sqlx.Tx) (err error)
	// GetDocNumber(ctx context.Context, docCode string, db *sqlx.DB) (docNo string, err error)
}

type docnoRepo struct {
}

func NewDocNumberRepo() DocNumberRepository {
	return &docnoRepo{}
}

func (r *docnoRepo) ListDocNumber(ctx context.Context, param request.RequestPayload, db *sqlx.DB) (output response.ListColumnResponse, err error) {
	dialect := connection.New(db).GetDialect()

	dataBody := param.Body.(GetDocNoPayload)

	query := dialect.Select(
		goqu.I("doc_code"),
		goqu.I("doc_pattern"),
		goqu.I("doc_desc"),
		goqu.I("sequence"),
	).From(
		goqu.T("tmdocnumber").As("a"),
	)

	if dataBody.DocCode != "" {
		query = query.Where(goqu.I("doc_code").Eq(dataBody.DocCode))
	}

	sql, args, err := query.Prepared(true).ToSQL()

	if err != nil {
		output.Column = nil
		output.List = nil
		return output, err
	}

	// err = db.Select(&output, sql)
	_, slices, column, err := connection.QueryMapScan(db, sql, args)

	if err != nil {
		output.Column = nil
		output.List = nil
		return output, err
	}

	output.Column = column
	output.List = slices

	return output, err
}

func (r *docnoRepo) GetSetting(ctx context.Context, code string, tx *sqlx.Tx) (output []ListDocNumberDTO, err error) {
	dialect := connection.NewTx(tx).GetDialect()

	query := dialect.Select(
		goqu.I("doc_code"),
		goqu.I("doc_pattern"),
		goqu.I("doc_desc"),
		goqu.I("sequence"),
	).From(
		goqu.T("tmdocnumber").As("a"),
	).Where(goqu.I("doc_code").Eq(code))

	sql, args, err := query.Prepared(true).ToSQL()

	if err != nil {
		return output, err
	}

	// err = db.Select(&output, sql)
	err = tx.Select(&output, sql, args...)

	if err != nil {
		return output, err
	}

	return output, err
}

func (r *docnoRepo) IncSeq(ctx context.Context, code string, data map[string]interface{}, tx *sqlx.Tx) (err error) {
	dialect := connection.NewTx(tx).GetDialect()

	sql, args, err := dialect.Update("tmdocnumber").Set(data).Where(goqu.I("doc_code").Eq(code)).Prepared(true).ToSQL()

	if err != nil {
		return err
	}

	_, err = tx.ExecContext(ctx, sql, args...)
	if err != nil {
		return err
	}

	return err
}
