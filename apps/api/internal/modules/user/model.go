/*
User domain models.

Plain Go structs that represent users inside the API. They are independent of the
database driver and of protobuf so that business logic never depends on transport
or storage details.
*/
package user

import (
	"time"

	"github.com/go-grpc-next-monorepo/apps/api/pkg/pagination"
)

type User struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Role      string    `json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type SearchResult struct {
	Users    []User          `json:"users"`
	PageInfo pagination.Info `json:"page_info"`
}
