package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
	"github.com/lib/pq"
)

type postgresUserRepository struct {
	db Executor
}

func NewUserRepository(db Executor) persistence.UserRepository {
	return &postgresUserRepository{
		db: db,
	}
}

func (p *postgresUserRepository) CreateUser(ctx context.Context, email, password, role string) (model.User, error) {
	query := `
        INSERT INTO users (email, password_hash, role)
        VALUES ($1, $2, $3)
        RETURNING id, created_at
    `
	var user model.User
	err := p.db.QueryRowContext(ctx, query, email, password, role).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		var pqErr *pq.Error
		if errors.As(err, &pqErr) && pqErr.Code == pgErrCodeUniqueViolation {
			return model.User{}, persistence.ErrEmailIsAlreadyExists
		}
		return model.User{}, err
	}
	return user, nil
}

func (p *postgresUserRepository) GetUserByEmail(ctx context.Context, email string) (model.User, error) {
	var user model.User
	query := `SELECT id, email, password_hash, role, created_at FROM users WHERE email=$1`
	err := p.db.QueryRowContext(ctx, query, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, persistence.ErrUserNotFound
		}
		return model.User{}, err
	}
	return user, nil
}
