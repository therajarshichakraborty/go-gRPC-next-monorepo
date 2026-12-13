/*
User repository layer.

Defines the persistence contract for users and its PostgreSQL implementation. All
SQL for the user feature lives here, so swapping the storage engine or adding a
read replica only changes this file.
*/
package user

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/go-grpc-next-monorepo/apps/api/pkg/apperror"
	"github.com/go-grpc-next-monorepo/apps/api/pkg/pagination"
)

type Repository interface {
	Search(ctx context.Context, query string, page pagination.Params) ([]User, int64, error)
	FindByID(ctx context.Context, id string) (User, error)
	InsertMany(ctx context.Context, users []User) error
}

type PostgresRepository struct {
	db *pgxpool.Pool
}

func NewPostgresRepository(db *pgxpool.Pool) *PostgresRepository {
	return &PostgresRepository{db: db}
}

const searchFilter = `$1 = '' OR name ILIKE $2 ESCAPE '\' OR email ILIKE $2 ESCAPE '\' OR role ILIKE $2 ESCAPE '\'`

func (r *PostgresRepository) Search(ctx context.Context, query string, page pagination.Params) ([]User, int64, error) {
	pattern := "%" + escapeLike(query) + "%"

	var total int64
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM users WHERE `+searchFilter, query, pattern).Scan(&total); err != nil {
		return nil, 0, apperror.Internal(err)
	}
	if total == 0 {
		return []User{}, 0, nil
	}

	rows, err := r.db.Query(ctx,
		`SELECT id, name, email, role, created_at, updated_at FROM users
		 WHERE `+searchFilter+`
		 ORDER BY name ASC, id ASC
		 LIMIT $3 OFFSET $4`,
		query, pattern, page.Limit(), page.Offset(),
	)
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	users, err := pgx.CollectRows(rows, pgx.RowToStructByPos[User])
	if err != nil {
		return nil, 0, apperror.Internal(err)
	}
	return users, total, nil
}

func (r *PostgresRepository) FindByID(ctx context.Context, id string) (User, error) {
	rows, err := r.db.Query(ctx, `SELECT id, name, email, role, created_at, updated_at FROM users WHERE id = $1`, id)
	if err != nil {
		return User{}, apperror.Internal(err)
	}
	found, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[User])
	if errors.Is(err, pgx.ErrNoRows) {
		return User{}, apperror.NotFound("user")
	}
	if err != nil {
		return User{}, apperror.Internal(err)
	}
	return found, nil
}

func (r *PostgresRepository) InsertMany(ctx context.Context, users []User) error {
	batch := &pgx.Batch{}
	for _, u := range users {
		batch.Queue(
			`INSERT INTO users (name, email, role) VALUES ($1, $2, $3)
			 ON CONFLICT (email) DO NOTHING`,
			u.Name, u.Email, u.Role,
		)
	}
	if err := r.db.SendBatch(ctx, batch).Close(); err != nil {
		return apperror.Internal(err)
	}
	return nil
}

func escapeLike(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}
