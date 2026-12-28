package sys

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/bayudagr/be-ofs-service/modules/setting/sys/common"
	"github.com/bayudagr/be-ofs-service/shared/request"
)

func decodeListDocnoRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req common.GetDocNoPayload
	var payload request.RequestPayload
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return nil, err
	}

	payload.Body = req
	// payload.Header = request.GeneratePayloadHeader(r)

	return payload, nil
}

func decodeListSpeciesRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req common.GetSpeciesCodePayload
	var payload request.RequestPayload
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return nil, err
	}

	payload.Body = req
	// payload.Header = request.GeneratePayloadHeader(r)

	return payload, nil
}
