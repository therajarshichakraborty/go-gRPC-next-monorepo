/*
User mappers.

Converts domain models into generated protobuf messages. Keeping the conversion in
one place stops protobuf types from leaking into the service and repository layers.
*/
package user

import (
	"google.golang.org/protobuf/types/known/timestamppb"

	commonv1 "github.com/go-grpc-next-monorepo/packages/proto/gen/go/common/v1"
	userv1 "github.com/go-grpc-next-monorepo/packages/proto/gen/go/user/v1"

	"github.com/go-grpc-next-monorepo/apps/api/pkg/pagination"
)

func toProtoUser(u User) *userv1.User {
	return &userv1.User{
		Id:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		Role:      u.Role,
		CreatedAt: timestamppb.New(u.CreatedAt),
		UpdatedAt: timestamppb.New(u.UpdatedAt),
	}
}

func toProtoPageInfo(info pagination.Info) *commonv1.PageInfo {
	return &commonv1.PageInfo{
		Page:        int32(info.Page),
		PageSize:    int32(info.PageSize),
		TotalItems:  info.TotalItems,
		TotalPages:  int32(info.TotalPages),
		HasNext:     info.HasNext,
		HasPrevious: info.HasPrevious,
	}
}

func toSearchUsersResponse(result SearchResult) *userv1.SearchUsersResponse {
	users := make([]*userv1.User, 0, len(result.Users))
	for _, u := range result.Users {
		users = append(users, toProtoUser(u))
	}
	return &userv1.SearchUsersResponse{Users: users, PageInfo: toProtoPageInfo(result.PageInfo)}
}
