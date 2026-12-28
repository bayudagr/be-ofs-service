package myspecimen

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/bayudagr/be-ofs-service/modules/myspecimen/model"
	"github.com/bayudagr/be-ofs-service/shared/request"
)

func decodeListMySpecimenRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req model.GetListPayload
	var payload request.RequestPayload
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return nil, err
	}

	payload.Body = req
	// payload.Header = request.GeneratePayloadHeader(r)

	return payload, nil
}

func decodeGetRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req model.GetPayload
	var payload request.RequestPayload
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return nil, err
	}

	payload.Body = req
	// payload.Header = request.GeneratePayloadHeader(r)

	return payload, nil
}

func decodeUpdateRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req model.MySpecimenData
	var payload request.RequestPayload
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return nil, err
	}

	payload.Body = req
	// payload.Header = request.GeneratePayloadHeader(r)

	return payload, nil
}
