package common

import (
	"context"

	"github.com/bayudagr/be-ofs-service/shared/connection"
	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/bayudagr/be-ofs-service/shared/response"
	"github.com/doug-martin/goqu/v9"
	"github.com/jmoiron/sqlx"
)

type SpeciesRepository interface {
	ListSpecies(ctx context.Context, param request.RequestPayload, db *sqlx.DB) (output response.ListColumnResponse, err error)
	ListOptionSpecies(ctx context.Context, param request.RequestPayload, db *sqlx.DB) (output response.ListColumnResponse, err error)
}

type speciesRepo struct {
}

func NewSpeciesRepo() SpeciesRepository {
	return &speciesRepo{}
}

func (r *speciesRepo) ListSpecies(ctx context.Context, param request.RequestPayload, db *sqlx.DB) (output response.ListColumnResponse, err error) {
	dialect := connection.New(db).GetDialect()
	dataBody := param.Body.(GetSpeciesCodePayload)

	query := dialect.Select(
		goqu.I("species_code"),
		goqu.I("scientific_name"),
		goqu.I("common_name"),
		goqu.I("lifespan"),
		goqu.I("lifespan_measurement"),
		goqu.I("size"),
		goqu.I("size_measurement"),
		goqu.I("is_venomous"),
		goqu.I("venom_level"),
		goqu.I("origin"),
		goqu.I("dwelling_type"),
		goqu.I("photo"),
		goqu.I("additional_info"),
	).From(
		goqu.T("tmspecies").As("a"),
	)

	if dataBody.SpeciesCode != "" {
		query = query.Where(goqu.I("species_code").Eq(dataBody.SpeciesCode))
	}

	sql, args, err := query.Prepared(true).ToSQL()

	if err != nil {
		output.Column = nil
		output.List = nil
		return output, err
	}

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

func (r *speciesRepo) ListOptionSpecies(ctx context.Context, param request.RequestPayload, db *sqlx.DB) (output response.ListColumnResponse, err error) {
	dialect := connection.New(db).GetDialect()
	dataBody := param.Body.(GetSpeciesCodePayload)

	query := dialect.Select(
		goqu.I("species_code").As("value"),
		goqu.I("scientific_name").As("label"),
	).From(
		goqu.T("tmspecies").As("a"),
	)

	if dataBody.SpeciesCode != "" {
		query = query.Where(goqu.I("species_code").Eq(dataBody.SpeciesCode))
	}

	sql, args, err := query.Prepared(true).ToSQL()

	if err != nil {
		output.Column = nil
		output.List = nil
		return output, err
	}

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
