/*
Package response provides the standard JSON envelope for plain HTTP endpoints.

gRPC/Connect RPCs use protobuf messages, but operational endpoints such as health
checks respond with this envelope so that every JSON payload the API emits shares
one predictable shape with the web app's ApiResponse type.
*/
package response

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-grpc-next-monorepo/apps/api/pkg/apperror"
)

type Envelope struct {
	Success   bool            `json:"success"`
	Data      any             `json:"data,omitempty"`
	Error     *apperror.Error `json:"error,omitempty"`
	Meta      any             `json:"meta,omitempty"`
	Timestamp string          `json:"timestamp"`
}

func JSON(w http.ResponseWriter, status int, data any, meta any) {
	write(w, status, Envelope{Success: true, Data: data, Meta: meta, Timestamp: now()})
}

func OK(w http.ResponseWriter, data any) {
	JSON(w, http.StatusOK, data, nil)
}

func Error(w http.ResponseWriter, err error) {
	appErr := apperror.From(err)
	write(w, appErr.HTTPStatus(), Envelope{Success: false, Error: appErr, Timestamp: now()})
}

func write(w http.ResponseWriter, status int, body Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func now() string {
	return time.Now().UTC().Format(time.RFC3339)
}
