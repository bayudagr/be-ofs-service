package response

import (
	"context"
	"encoding/json"
	"net/http"
)

type ListResponse struct {
	List interface{} `json:"LIST"`
}

type ListColumnResponse struct {
	List   [][]interface{} `json:"DATA"`
	Column []string        `json:"COLUMN"`
}

type BooleanResponse struct {
	Success bool `json:"SUCCESS"`
}

type Body struct {
	Message     string      `json:"MESSAGE,omitempty"`
	Data        interface{} `json:"DATA"`
	Errors      interface{} `json:"ERRORS"`
	Error       interface{} `json:"ERROR"`
	TraceId     interface{} `json:"TRACE_ID,omitempty"`
	RequestTime interface{} `json:"REQUEST_TIME"`
	Xtime       interface{} `json:"XTIME,omitempty"`
	Status      interface{} `json:"STATUS,omitempty"`
	Hstatus     interface{} `json:"HSTATUS,omitempty"`
}

type CreateResponseWithStatusCode struct {
	ResponseJson Body
	StatusCode   int
}

func EncodeJsonWithStatusCode(ctx context.Context, w http.ResponseWriter, response interface{}) error {
	a, ok := response.(CreateResponseWithStatusCode)
	if !ok {
		a = CreateResponseWithStatusCode{
			ResponseJson: Body{Errors: []interface{}{http.StatusText(http.StatusInternalServerError)}},
			StatusCode:   http.StatusInternalServerError,
		}
	}
	w.Header().Set("Content-Type", "application/json")

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE")
	w.Header().Set("Access-Control-Allow-Credentials", "true")
	w.Header().Set("Access-Control-Allow-Headers", "*")
	statusCode := a.StatusCode
	w.WriteHeader(statusCode)
	return json.NewEncoder(w).Encode(a.ResponseJson)
}

func CommonMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE, UPDATE")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		// w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Token, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		w.Header().Set("Access-Control-Allow-Headers", "*")
		// if r.Method == "OPTIONS" {
		// 	w.Write([]byte("allowed"))
		// 	return
		// }

		next.ServeHTTP(w, r)
	})
}
