/*
Package interceptor holds the gRPC/Connect middleware chain shared by every module.

Recovery turns panics into INTERNAL errors, Errors converts *apperror.Error values
into proper status codes with field violation details, and Logging records the
procedure, outcome and latency of every call.
*/
package interceptor

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"connectrpc.com/connect"

	"github.com/go-grpc-next-monorepo/apps/api/pkg/apperror"
)

func Recovery(log *slog.Logger) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (res connect.AnyResponse, err error) {
			defer func() {
				if recovered := recover(); recovered != nil {
					log.ErrorContext(ctx, "rpc panic", "procedure", req.Spec().Procedure, "panic", recovered)
					err = apperror.Internal(fmt.Errorf("panic: %v", recovered)).ToConnect()
				}
			}()
			return next(ctx, req)
		}
	}
}

func Errors(log *slog.Logger) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			res, err := next(ctx, req)
			if err == nil {
				return res, nil
			}
			appErr := apperror.From(err)
			if appErr.Code == apperror.CodeInternal {
				log.ErrorContext(ctx, "rpc internal error", "procedure", req.Spec().Procedure, "error", err)
			}
			return nil, appErr.ToConnect()
		}
	}
}

func Logging(log *slog.Logger) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			start := time.Now()
			res, err := next(ctx, req)
			attrs := []any{
				"procedure", req.Spec().Procedure,
				"protocol", req.Peer().Protocol,
				"duration_ms", time.Since(start).Milliseconds(),
				"code", "ok",
			}
			if err != nil {
				attrs[len(attrs)-1] = connect.CodeOf(err).String()
			}
			log.InfoContext(ctx, "rpc", attrs...)
			return res, err
		}
	}
}

func Timeout(duration time.Duration) connect.UnaryInterceptorFunc {
	return func(next connect.UnaryFunc) connect.UnaryFunc {
		return func(ctx context.Context, req connect.AnyRequest) (connect.AnyResponse, error) {
			if _, ok := ctx.Deadline(); ok || duration <= 0 {
				return next(ctx, req)
			}
			ctx, cancel := context.WithTimeout(ctx, duration)
			defer cancel()
			return next(ctx, req)
		}
	}
}
