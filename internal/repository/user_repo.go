package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *UserRepository {
	return &UserRepository{pool: pool}
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (*User, error) {
	query := `SELECT user_id, org_id, username, password_hash, role, created_at
              FROM users WHERE username=$1`
	var user User
	err := r.pool.QueryRow(ctx, query, username).
		Scan(&user.UserID, &user.OrgID, &user.Username, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("user: get by username: %w", err)
	}
	return &user, nil
}

func (r *UserRepository) Create(ctx context.Context, user *User) (*User, error) {
	query := `INSERT INTO users (org_id, username, password_hash, role)
              VALUES ($1, $2, $3, $4)
              RETURNING user_id, created_at`
	var created User
	err := r.pool.QueryRow(ctx, query, user.OrgID, user.Username, user.PasswordHash, user.Role).
		Scan(&created.UserID, &created.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("user: create: %w", err)
	}
	created.OrgID = user.OrgID
	created.Username = user.Username
	created.PasswordHash = user.PasswordHash
	created.Role = user.Role
	return &created, nil
}
