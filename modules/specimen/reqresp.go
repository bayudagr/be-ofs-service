package specimen

import (
	"context"
	"encoding/json"
	"github.com/bayudagr/be-ofs-service/shared/request"
	"net/http"
)

func decodeListSpecimenRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req interface{}
	var payload request.RequestPayload
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return nil, err
	}

	payload.Body = req
	// payload.Header = request.GeneratePayloadHeader(r)

	return payload, nil
}
