package myspecimen

import (
	"context"
	"errors"

	"github.com/bayudagr/be-ofs-service/modules/global"
	"github.com/bayudagr/be-ofs-service/modules/myspecimen/event"
	"github.com/bayudagr/be-ofs-service/modules/myspecimen/general"
	"github.com/bayudagr/be-ofs-service/modules/myspecimen/model"

	// generalModel "github.com/bayudagr/be-ofs-service/modules/myspecimen/general/model"
	// eventModel "github.com/bayudagr/be-ofs-service/modules/myspecimen/event/model"
	"github.com/bayudagr/be-ofs-service/shared/connection"
	"github.com/bayudagr/be-ofs-service/shared/constant"
	"github.com/bayudagr/be-ofs-service/shared/request"
	"github.com/bayudagr/be-ofs-service/shared/response"
)

type service struct {
	repository        Repository
	generalRepository general.Repository
	eventRepository   event.Repository
}

func NewService(repo Repository, generalInfoRepo general.Repository, eventRepo event.Repository) Service {
	return &service{
		repository:        repo,
		generalRepository: generalInfoRepo,
		eventRepository:   eventRepo,
	}
}

func (s service) ListMySpecimen(ctx context.Context, param request.RequestPayload) (output response.ListResponse, err error) {
	db, err := connection.GetDBConnection(ctx)
	if err != nil {
		errDb := errors.New("failed processing request")
		return output, errDb
	}
	defer db.Close()

	dataBody := param.Body.(model.GetListPayload)

	result, err := s.repository.ListMySpecimen(ctx, dataBody, db)
	output.List = result

	return output, err
}

func (s service) Get(ctx context.Context, param request.RequestPayload) (output model.GetResponse, err error) {
	db, err := connection.GetDBConnection(ctx)
	if err != nil {
		errDb := errors.New("failed processing request")
		return output, errDb
	}
	defer db.Close()

	dataBody := param.Body.(model.GetPayload)

	//General Info
	generalInfo, err := s.generalRepository.GetGeneralInfo(ctx, dataBody.MySpecCode, db)
	if err != nil {
		return output, err
	}

	//Event
	event, err := s.eventRepository.GetEvent(ctx, dataBody.MySpecCode, db)
	if err != nil {
		return output, err
	}
	for i, dataEvent := range event {
		dataUpcomingEvent, err := s.eventRepository.GetUpcomingEvent(ctx, dataBody.MySpecCode, dataEvent.EventCode, db)
		if err != nil {
			return output, err
		}

		event[i].UpcomingEvent = dataUpcomingEvent
	}

	result := model.MySpecimenData{
		GeneralInfo: generalInfo,
		Event:       event,
	}
	output.List = result

	return output, err
}

func (s service) Update(ctx context.Context, param request.RequestPayload) (output model.UpdateResponse, err error) {
	db, err := connection.GetDBConnection(ctx)
	if err != nil {
		errDb := errors.New("failed processing request")
		return output, errDb
	}
	defer db.Close()

	dataBody := param.Body.(model.MySpecimenData)

	MySpecCode := dataBody.GeneralInfo.MySpecCode

	// General Info
	MySpecimenDto := model.MySpecimenDTO{
		SPCode:         dataBody.GeneralInfo.SPCode,
		SpeciesCode:    dataBody.GeneralInfo.SpeciesCode,
		ScientificName: dataBody.GeneralInfo.ScientificName,
		CommonName:     dataBody.GeneralInfo.CommonName,
		Gender:         dataBody.GeneralInfo.Gender,
	}

	MySpecimenGeneralDto := model.MySpecimenGeneralDTO{
		Name:         dataBody.GeneralInfo.Name,
		AcquireDate:  dataBody.GeneralInfo.AcquireDate,
		IsDeceased:   dataBody.GeneralInfo.IsDeceased,
		DeceasedDate: dataBody.GeneralInfo.DeceasedDate,
	}

	// Data
	MySpecimenDataDto := model.MySpecimenDataDTO{
		MySpecCode:  MySpecCode,
		Morph:       dataBody.Data.Morph,
		Dam:         dataBody.Data.Dam,
		Sire:        dataBody.Data.Sire,
		OriginType:  dataBody.Data.OriginType,
		DateOfBirth: dataBody.Data.DateOfBirth,
	}

	// Event
	var MySpecimenEventDto []model.MySpecimenEventDTO
	var MySpecimenUpcomingEventDto []model.MySpecimenUpcomingEventDTO

	for _, v := range dataBody.Event {
		eventCode, err := global.NewGlobalFunction().GetDocNumber(ctx, "EVENT", db)
		if err != nil {
			return output, err
		}
		newData := model.MySpecimenEventDTO{
			MySpecCode: MySpecCode,
			EventCode:  eventCode,
			EventType:  v.EventType,
			EventDate:  v.EventDate.Format(constant.FormatDate),
			Notes:      v.Notes,
		}

		for _, sv := range v.UpcomingEvent {
			upcEventCode, err := global.NewGlobalFunction().GetDocNumber(ctx, "UPCOMING_EVENT", db)
			if err != nil {
				return output, err
			}
			newSubData := model.MySpecimenUpcomingEventDTO{
				MySpecCode:        MySpecCode,
				EventCode:         upcEventCode,
				UpcomingEventCode: sv.UpcomingEventCode,
				EventType:         sv.EventType,
				EventDate:         sv.EventDate,
				Notes:             sv.Notes,
			}
			MySpecimenUpcomingEventDto = append(MySpecimenUpcomingEventDto, newSubData)
		}
		MySpecimenEventDto = append(MySpecimenEventDto, newData)
	}

	err = s.repository.Update(ctx, MySpecCode, MySpecimenDto, MySpecimenGeneralDto, MySpecimenDataDto, MySpecimenEventDto, MySpecimenUpcomingEventDto, db)
	if err != nil {
		return output, err
	}

	output.Success = true

	return output, err
}

func (s service) GetLabel(ctx context.Context, param request.RequestPayload) (output response.ListResponse, err error) {
	db, err := connection.GetDBConnection(ctx)
	if err != nil {
		errDb := errors.New("failed processing request")
		return output, errDb
	}
	defer db.Close()

	dataBody := param.Body.(model.GetLabelPayload)

	SpeciesCode := dataBody.SpeciesCode

	data, err := s.repository.GetLabel(ctx, SpeciesCode, db)

	if err != nil {
		output.List = nil
		return output, err
	}

	output.List = data

	return output, nil
}
