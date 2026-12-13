/*
User module composition root.

Wires the repository, service and controller of the user feature together and
exposes them to the application through the modules.Module interface. This is the
only file the app needs to know about to enable the whole user feature.
*/
package user

import (
	"github.com/go-grpc-next-monorepo/apps/api/internal/modules"
)

const Name = "users"

type Module struct {
	repository Repository
	controller *Controller
}

func New(deps modules.Dependencies) *Module {
	repository := NewPostgresRepository(deps.DB)
	service := NewService(repository, deps.Cache)
	return &Module{
		repository: repository,
		controller: NewController(service),
	}
}

func (m *Module) Name() string {
	return Name
}
