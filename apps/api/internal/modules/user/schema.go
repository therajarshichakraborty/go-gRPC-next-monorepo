/*
User request schemas.

Input structs for every user operation together with their validation rules. The
controller builds these from incoming requests and validates them before any
business logic runs.
*/
package user

import (
	"strings"

	"github.com/go-grpc-next-monorepo/apps/api/pkg/pagination"
	"github.com/go-grpc-next-monorepo/apps/api/pkg/validator"
)

type SearchUsersInput struct {
	Query      string            `json:"query" validate:"max=100"`
	Pagination pagination.Params `json:"pagination"`
}

func (in *SearchUsersInput) Validate() error {
	in.Query = strings.TrimSpace(in.Query)
	return validator.Struct(in)
}

type GetUserInput struct {
	ID string `json:"id" validate:"required,uuid"`
}

func (in *GetUserInput) Validate() error {
	in.ID = strings.TrimSpace(in.ID)
	return validator.Struct(in)
}
