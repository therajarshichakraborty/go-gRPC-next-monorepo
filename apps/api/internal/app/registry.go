/*
Module registry.

The one list of feature modules compiled into the API. To add a feature, create a
module under internal/modules and append it here. To drop the demo user search,
remove its line or leave it out of ENABLED_MODULES.
*/
package app

import (
	"github.com/go-grpc-next-monorepo/apps/api/internal/modules"
	"github.com/go-grpc-next-monorepo/apps/api/internal/modules/user"
)

func registry(deps modules.Dependencies) []modules.Module {
	return []modules.Module{
		user.New(deps),
	}
}
