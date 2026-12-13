/*
User service layer.

Holds the business logic of the user feature. It orchestrates the repository and
the cache and knows nothing about gRPC, HTTP or SQL, which keeps it easy to reuse
from other transports, jobs or services.
*/
package user

import (
	"context"
	"fmt"
	"strings"

	"github.com/go-grpc-next-monorepo/apps/api/internal/cache"
)

type Service interface {
	Search(ctx context.Context, input SearchUsersInput) (SearchResult, error)
	GetByID(ctx context.Context, input GetUserInput) (User, error)
}

type service struct {
	repository Repository
	cache      *cache.Cache
}

func NewService(repository Repository, c *cache.Cache) Service {
	return &service{repository: repository, cache: c}
}

func (s *service) Search(ctx context.Context, input SearchUsersInput) (SearchResult, error) {
	key := fmt.Sprintf("users:search:%s:%d:%d", strings.ToLower(input.Query), input.Pagination.Page, input.Pagination.PageSize)
	return cache.Remember(ctx, s.cache, key, func(ctx context.Context) (SearchResult, error) {
		users, total, err := s.repository.Search(ctx, input.Query, input.Pagination)
		if err != nil {
			return SearchResult{}, err
		}
		return SearchResult{Users: users, PageInfo: input.Pagination.Info(total)}, nil
	})
}

func (s *service) GetByID(ctx context.Context, input GetUserInput) (User, error) {
	return cache.Remember(ctx, s.cache, "users:id:"+input.ID, func(ctx context.Context) (User, error) {
		return s.repository.FindByID(ctx, input.ID)
	})
}
