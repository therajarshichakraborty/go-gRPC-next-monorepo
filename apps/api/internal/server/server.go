/*
Package server builds the single HTTP server that exposes the whole API.

One port serves gRPC, gRPC-Web and Connect over HTTP/1.1 and cleartext HTTP/2,
plus the standard gRPC health and reflection services and JSON liveness and
readiness probes for load balancers and Kubernetes.
*/
package server

import (
	"context"
	"net/http"
	"time"

	connectcors "connectrpc.com/cors"
	"connectrpc.com/grpchealth"
	"connectrpc.com/grpcreflect"
	"github.com/rs/cors"

	"github.com/go-grpc-next-monorepo/apps/api/internal/config"
	"github.com/go-grpc-next-monorepo/apps/api/internal/modules"
	"github.com/go-grpc-next-monorepo/apps/api/pkg/apperror"
	"github.com/go-grpc-next-monorepo/apps/api/pkg/handler"
	"github.com/go-grpc-next-monorepo/apps/api/pkg/response"
)

type ReadinessCheck func(ctx context.Context) error

func New(cfg *config.Config, mux *http.ServeMux, router *modules.Router, checks map[string]ReadinessCheck) *http.Server {
	services := append([]string{grpchealth.HealthV1ServiceName}, router.Services()...)
	mux.Handle(grpchealth.NewHandler(grpchealth.NewStaticChecker(router.Services()...)))
	if cfg.HTTP.EnableReflection {
		reflector := grpcreflect.NewStaticReflector(services...)
		mux.Handle(grpcreflect.NewHandlerV1(reflector))
		mux.Handle(grpcreflect.NewHandlerV1Alpha(reflector))
	}

	mux.HandleFunc("GET /healthz", handler.Handle(func(w http.ResponseWriter, r *http.Request) error {
		response.OK(w, map[string]string{"status": "ok", "service": cfg.App.Name})
		return nil
	}))
	mux.HandleFunc("GET /readyz", handler.Handle(func(w http.ResponseWriter, r *http.Request) error {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		status := make(map[string]string, len(checks))
		for name, check := range checks {
			if err := check(ctx); err != nil {
				return apperror.Unavailable(err, name+" is not ready")
			}
			status[name] = "ok"
		}
		response.OK(w, status)
		return nil
	}))

	protocols := new(http.Protocols)
	protocols.SetHTTP1(true)
	protocols.SetUnencryptedHTTP2(true)

	return &http.Server{
		Addr:              cfg.Address(),
		Handler:           withCORS(cfg.HTTP.CORSAllowedOrigins, mux),
		Protocols:         protocols,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.HTTP.ReadTimeout,
		WriteTimeout:      cfg.HTTP.WriteTimeout,
		IdleTimeout:       cfg.HTTP.IdleTimeout,
		MaxHeaderBytes:    1 << 20,
	}
}

func withCORS(origins []string, next http.Handler) http.Handler {
	return cors.New(cors.Options{
		AllowedOrigins: origins,
		AllowedMethods: connectcors.AllowedMethods(),
		AllowedHeaders: connectcors.AllowedHeaders(),
		ExposedHeaders: connectcors.ExposedHeaders(),
		MaxAge:         7200,
	}).Handler(next)
}
