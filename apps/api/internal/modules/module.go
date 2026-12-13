/*
Package modules defines the contract every feature module implements.

A module is a self-contained vertical slice (model, schema, repository, service,
controller, routes). The app only talks to modules through this interface, so a
feature can be added, disabled with ENABLED_MODULES, or extracted into its own
microservice without touching any other code.
*/
package modules

import (
	"context"
	"log/slog"
	"net/http"

	"connectrpc.com/connect"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/go-grpc-next-monorepo/apps/api/internal/cache"
	"github.com/go-grpc-next-monorepo/apps/api/internal/config"
)

type Dependencies struct {
	Config *config.Config
	Logger *slog.Logger
	DB     *pgxpool.Pool
	Cache  *cache.Cache
}

type Module interface {
	Name() string
	Routes(router *Router)
}

type Seeder interface {
	Seed(ctx context.Context) error
}

type Router struct {
	mux      *http.ServeMux
	options  []connect.HandlerOption
	services []string
}

func NewRouter(mux *http.ServeMux, options ...connect.HandlerOption) *Router {
	return &Router{mux: mux, options: options}
}

func (r *Router) Mount(serviceName, path string, handler http.Handler) {
	r.mux.Handle(path, handler)
	r.services = append(r.services, serviceName)
}

func (r *Router) Options() []connect.HandlerOption {
	return r.options
}

func (r *Router) Services() []string {
	return r.services
}
