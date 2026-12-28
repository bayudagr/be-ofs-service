package sys

import (
	"context"
	"errors"

	"github.com/bayudagr/be-ofs-service/modules/setting/sys/common"
	"github.com/bayudagr/be-ofs-service/shared/connection"
	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/bayudagr/be-ofs-service/shared/response"
)

type service struct {
	repository           Repository
	docnumber_repository common.DocNumberRepository
	species_repository   common.SpeciesRepository
}

func NewService(repo Repository, docNumberRepo common.DocNumberRepository, speciesRepo common.SpeciesRepository) Service {
	return &service{
		repository:           repo,
		docnumber_repository: docNumberRepo,
		species_repository:   speciesRepo,
	}
}

func (s service) ListDocNumber(ctx context.Context, param request.RequestPayload) (output response.ListColumnResponse, err error) {
	db, err := connection.GetDBConnection(ctx)
	if err != nil {
		errDb := errors.New("failed processing request")
		return output, errDb
	}
	defer db.Close()

	result, err := s.docnumber_repository.ListDocNumber(ctx, param, db)
	output = result

	return output, err
}

func (s service) ListSpecies(ctx context.Context, param request.RequestPayload) (output response.ListColumnResponse, err error) {
	db, err := connection.GetDBConnection(ctx)
	if err != nil {
		errDb := errors.New("failed processing request")
		return output, errDb
	}
	defer db.Close()

	result, err := s.species_repository.ListSpecies(ctx, param, db)
	if err != nil {
		return output, err
	}
	output = result

	return output, nil
}

func (s service) ListOptionSpecies(ctx context.Context, param request.RequestPayload) (output response.ListColumnResponse, err error) {
	db, err := connection.GetDBConnection(ctx)
	if err != nil {
		errDb := errors.New("failed processing request")
		return output, errDb
	}
	defer db.Close()

	result, err := s.species_repository.ListOptionSpecies(ctx, param, db)
	if err != nil {
		return output, err
	}
	output = result

	return output, nil
}
