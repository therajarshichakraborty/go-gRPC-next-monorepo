/*
User controller layer.

Implements the generated UserService gRPC handler. Each method converts the protobuf
request into a validated schema, delegates to the service and maps the result back
to protobuf. No business logic lives here.
*/
package user

import (
	"context"

	"connectrpc.com/connect"

	userv1 "github.com/go-grpc-next-monorepo/packages/proto/gen/go/user/v1"
	"github.com/go-grpc-next-monorepo/packages/proto/gen/go/user/v1/userv1connect"

	"github.com/go-grpc-next-monorepo/apps/api/pkg/pagination"
)

type Controller struct {
	userv1connect.UnimplementedUserServiceHandler
	service Service
}

func NewController(service Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) SearchUsers(ctx context.Context, req *connect.Request[userv1.SearchUsersRequest]) (*connect.Response[userv1.SearchUsersResponse], error) {
	input := SearchUsersInput{
		Query:      req.Msg.GetQuery(),
		Pagination: pagination.New(int(req.Msg.GetPagination().GetPage()), int(req.Msg.GetPagination().GetPageSize())),
	}
	if err := input.Validate(); err != nil {
		return nil, err
	}

	result, err := c.service.Search(ctx, input)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(toSearchUsersResponse(result)), nil
}

func (c *Controller) GetUser(ctx context.Context, req *connect.Request[userv1.GetUserRequest]) (*connect.Response[userv1.GetUserResponse], error) {
	input := GetUserInput{ID: req.Msg.GetId()}
	if err := input.Validate(); err != nil {
		return nil, err
	}

	found, err := c.service.GetByID(ctx, input)
	if err != nil {
		return nil, err
	}
	return connect.NewResponse(&userv1.GetUserResponse{User: toProtoUser(found)}), nil
}
