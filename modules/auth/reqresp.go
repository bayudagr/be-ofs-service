package auth

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/bayudagr/be-ofs-service/modules/auth/model"
	"github.com/bayudagr/be-ofs-service/shared/request"
)

func decodeAuthRequest(_ context.Context, r *http.Request) (interface{}, error) {
	var req model.GetUserCredentialPayload
	var payload request.RequestPayload
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		return nil, err
	}

	payload.Body = req
	// payload.Header = request.GeneratePayloadHeader(r)

	return payload, nil
}
