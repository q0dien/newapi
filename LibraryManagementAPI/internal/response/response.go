package response

import (
	"encoding/json"
	"net/http"
)

type Envelope struct {
	StatusCode   int  `json:"statusCode"`
	IsSuccess    bool `json:"isSuccess"`
	Result       any  `json:"result"`
	ErrorCode    any  `json:"errorCode"`
	ErrorMessage any  `json:"errorMessage"`
}

func Write(w http.ResponseWriter, status int, result any, code, message any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(Envelope{status, status < 400, result, code, message})
}
func OK(w http.ResponseWriter, status int, result any) { Write(w, status, result, nil, nil) }
func Fail(w http.ResponseWriter, status int, code, message string) {
	Write(w, status, nil, code, message)
}
