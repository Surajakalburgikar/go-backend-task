package repository

import (
	"context"
	"time"

	"go-backend-task/db/sqlc"

	"github.com/jackc/pgx/v5/pgtype"
)

// UserRepository defines the database operations interface.
type UserRepository interface {
	CreateUser(ctx context.Context, name string, dob time.Time) (db.User, error)
	GetUserByID(ctx context.Context, id int32) (db.User, error)
	UpdateUser(ctx context.Context, id int32, name string, dob time.Time) (db.User, error)
	DeleteUser(ctx context.Context, id int32) error
	ListUsers(ctx context.Context, limit, offset int32) ([]db.User, error)
	CountUsers(ctx context.Context) (int64, error)
}

// SQLCUserRepository implements UserRepository using generated SQLC queries.
type SQLCUserRepository struct {
	queries *db.Queries
}

// NewSQLCUserRepository creates a new SQLCUserRepository.
func NewSQLCUserRepository(queries *db.Queries) *SQLCUserRepository {
	return &SQLCUserRepository{queries: queries}
}

func (r *SQLCUserRepository) CreateUser(ctx context.Context, name string, dob time.Time) (db.User, error) {
	params := db.CreateUserParams{
		Name: name,
		Dob:  pgtype.Date{Time: dob, Valid: true},
	}
	return r.queries.CreateUser(ctx, params)
}

func (r *SQLCUserRepository) GetUserByID(ctx context.Context, id int32) (db.User, error) {
	return r.queries.GetUserByID(ctx, id)
}

func (r *SQLCUserRepository) UpdateUser(ctx context.Context, id int32, name string, dob time.Time) (db.User, error) {
	params := db.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob:  pgtype.Date{Time: dob, Valid: true},
	}
	return r.queries.UpdateUser(ctx, params)
}

func (r *SQLCUserRepository) DeleteUser(ctx context.Context, id int32) error {
	return r.queries.DeleteUser(ctx, id)
}

func (r *SQLCUserRepository) ListUsers(ctx context.Context, limit, offset int32) ([]db.User, error) {
	params := db.ListUsersParams{
		Limit:  limit,
		Offset: offset,
	}
	return r.queries.ListUsers(ctx, params)
}

func (r *SQLCUserRepository) CountUsers(ctx context.Context) (int64, error) {
	return r.queries.CountUsers(ctx)
}
