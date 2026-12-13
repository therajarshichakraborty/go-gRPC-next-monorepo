/*
User routes.

Mounts the generated UserService handler on the shared router. The same handler
serves gRPC, gRPC-Web and Connect clients on one port.
*/
package user

import (
	"github.com/go-grpc-next-monorepo/packages/proto/gen/go/user/v1/userv1connect"

	"github.com/go-grpc-next-monorepo/apps/api/internal/modules"
)

func (m *Module) Routes(router *modules.Router) {
	path, handler := userv1connect.NewUserServiceHandler(m.controller, router.Options()...)
	router.Mount(userv1connect.UserServiceName, path, handler)
}
