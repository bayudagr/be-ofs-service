package event

import (
	"context"
	"errors"
	"github.com/bayudagr/be-ofs-service/modules/myspecimen/event/model"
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

func (s service) GetEvent(ctx context.Context, param request.RequestPayload) (output []model.Event, err error) {
	db, err := connection.GetDBConnection(ctx)
	if err != nil {
		errDb := errors.New("failed processing request")
		return output, errDb
	}
	defer db.Close()

	dataBody := param.Body.(model.GetPayload)
	var dataEvent []model.Event
	dataEvent, err = s.repository.GetEvent(ctx, dataBody.MySpecCode, db)

	for i, event := range dataEvent {
		dataUpcomingEvent, err := s.repository.GetUpcomingEvent(ctx, dataBody.MySpecCode, event.EventCode, db)
		if err != nil {
			return nil, err
		}

		dataEvent[i].UpcomingEvent = dataUpcomingEvent
	}
	output = dataEvent

	return output, err
}
