/*
Package handler is the Go counterpart of the web app's asyncHandler.

Plain HTTP handlers are written as functions that return an error. Handle adapts
them to http.HandlerFunc, recovers from panics and turns every error into the
standard JSON error envelope, so handlers never write error responses by hand.
*/
package handler

import (
	"fmt"
	"log/slog"
	"net/http"

	"github.com/go-grpc-next-monorepo/apps/api/pkg/apperror"
	"github.com/go-grpc-next-monorepo/apps/api/pkg/response"
)

type Func func(w http.ResponseWriter, r *http.Request) error

func Handle(fn Func) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if recovered := recover(); recovered != nil {
				slog.ErrorContext(r.Context(), "http handler panic", "panic", recovered, "path", r.URL.Path)
				response.Error(w, apperror.Internal(fmt.Errorf("panic: %v", recovered)))
			}
		}()
		if err := fn(w, r); err != nil {
			appErr := apperror.From(err)
			if appErr.Code == apperror.CodeInternal {
				slog.ErrorContext(r.Context(), "http handler failed", "error", err, "path", r.URL.Path)
			}
			response.Error(w, appErr)
		}
	}
}
