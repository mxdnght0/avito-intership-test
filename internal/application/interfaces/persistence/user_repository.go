package persistence

import (
	"context"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
)

type UserRepository interface {
	CreateUser(ctx context.Context, email, password, role string) (model.User, error)
	GetUserByEmail(ctx context.Context, email string) (model.User, error)
}
