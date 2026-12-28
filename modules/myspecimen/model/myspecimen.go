package model

import (
	dataModel "github.com/bayudagr/be-ofs-service/modules/myspecimen/data/model"
	eventModel "github.com/bayudagr/be-ofs-service/modules/myspecimen/event/model"
	generalModel "github.com/bayudagr/be-ofs-service/modules/myspecimen/general/model"
	"github.com/bayudagr/be-ofs-service/shared/response"
)

type GetPayload struct {
	MySpecCode string `json:"MYSPEC_CODE"`
}

type GetListPayload struct {
	Name     string `json:"NAME"`
	Specimen string `json:"SPECIMEN"`
	Status   int    `json:"STATUS"`
}

type GetResponse struct {
	response.ListResponse
}

type UpdateResponse struct {
	Success bool `json:"SUCCESS"`
}

type MySpecimenData struct {
	GeneralInfo generalModel.GeneralInfo `json:"GENERAL_INFO"`
	Data        dataModel.Data           `json:"DATA"`
	Event       []eventModel.Event       `json:"EVENT"`
}

type GetLabelPayload struct {
	SpeciesCode string `json:"SPECIES_CODE"`
}
