package service

import (
	"context"
	"testing"
	"time"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/userservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/mocks"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
	"github.com/golang/mock/gomock"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/bcrypt"
)

func newUser(password, role string) (model.User, string) {
	hash, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return model.User{
		ID:           "42",
		Email:        "test@example.com",
		PasswordHash: string(hash),
		Role:         model.UserRole(role),
		CreatedAt:    time.Now(),
	}, string(hash)
}

func TestUserService_RegisterUser_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userRepo := mocks.NewMockUserRepository(ctrl)
	svc := NewUserService(userRepo, "secret")

	req := userservice.RegisterUserRequest{
		Email:    "foo@bar.com",
		Password: "testpass",
		Role:     string(model.UserRoleUser),
	}

	user := model.User{
		ID:        "100",
		Email:     req.Email,
		Role:      model.UserRoleUser,
		CreatedAt: time.Now(),
	}

	userRepo.EXPECT().
		CreateUser(gomock.Any(), req.Email, gomock.Any(), req.Role).
		Return(user, nil)

	resp, err := svc.RegisterUser(context.Background(), req)
	assert.NoError(t, err)
	assert.Equal(t, user.ID, resp.ID)
	assert.Equal(t, user.Email, resp.Email)
	assert.Equal(t, req.Role, resp.Role)
}

func TestUserService_RegisterUser_DuplicateEmail(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userRepo := mocks.NewMockUserRepository(ctrl)
	svc := NewUserService(userRepo, "secret")

	req := userservice.RegisterUserRequest{
		Email:    "foo@bar.com",
		Password: "pass",
		Role:     string(model.UserRoleUser),
	}
	userRepo.EXPECT().
		CreateUser(gomock.Any(), req.Email, gomock.Any(), req.Role).
		Return(model.User{}, persistence.ErrEmailIsAlreadyExists)

	resp, err := svc.RegisterUser(context.Background(), req)
	assert.ErrorIs(t, err, ErrEmailIsAlreadyExists)
	assert.Empty(t, resp.ID)
}

func TestUserService_RegisterUser_InvalidRole(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userRepo := mocks.NewMockUserRepository(ctrl)
	svc := NewUserService(userRepo, "secret")

	req := userservice.RegisterUserRequest{
		Email:    "foo@bar.com",
		Password: "pass",
		Role:     "badrole",
	}
	resp, err := svc.RegisterUser(context.Background(), req)
	assert.ErrorIs(t, err, ErrInvalidRole)
	assert.Empty(t, resp.ID)
}

func TestUserService_LoginUser_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	password := "p@ssword42"
	user, hash := newUser(password, string(model.UserRoleUser))

	userRepo := mocks.NewMockUserRepository(ctrl)
	userRepo.EXPECT().
		GetUserByEmail(gomock.Any(), user.Email).
		Return(model.User{
			ID:           user.ID,
			Email:        user.Email,
			Role:         user.Role,
			PasswordHash: hash,
			CreatedAt:    user.CreatedAt,
		}, nil)

	svc := NewUserService(userRepo, "jwtsecret")

	resp, err := svc.LoginUser(context.Background(), userservice.LoginUserRequest{
		Email:    user.Email,
		Password: password,
	})
	assert.NoError(t, err)
	assert.NotEmpty(t, resp.Token)
}

func TestUserService_LoginUser_NotFound(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userRepo := mocks.NewMockUserRepository(ctrl)
	userRepo.EXPECT().
		GetUserByEmail(gomock.Any(), "notfound@bar.com").
		Return(model.User{}, persistence.ErrUserNotFound)

	svc := NewUserService(userRepo, "jwtsecret")
	resp, err := svc.LoginUser(context.Background(), userservice.LoginUserRequest{
		Email:    "notfound@bar.com",
		Password: "ignored",
	})
	assert.ErrorIs(t, err, ErrUserNotFound)
	assert.Empty(t, resp.Token)
}

func TestUserService_LoginUser_WrongPassword(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	password := "real"
	user, hash := newUser(password, string(model.UserRoleUser))

	userRepo := mocks.NewMockUserRepository(ctrl)
	userRepo.EXPECT().
		GetUserByEmail(gomock.Any(), user.Email).
		Return(model.User{
			ID:           user.ID,
			Email:        user.Email,
			PasswordHash: hash,
			Role:         user.Role,
			CreatedAt:    user.CreatedAt,
		}, nil)

	svc := NewUserService(userRepo, "jwtsecret")

	resp, err := svc.LoginUser(context.Background(), userservice.LoginUserRequest{
		Email:    user.Email,
		Password: "WRONGPASSWORD",
	})
	assert.ErrorIs(t, err, ErrInvalidCredentials)
	assert.Empty(t, resp.Token)
}

func TestUserService_DummyLogin_Admin(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userRepo := mocks.NewMockUserRepository(ctrl)
	svc := NewUserService(userRepo, "jwtsecret")

	userRepo.EXPECT().
		CreateUser(gomock.Any(), dummyAdminEmail, gomock.Any(), string(model.UserRoleAdmin)).
		Return(model.User{ID: "adm", Email: dummyAdminEmail, Role: model.UserRoleAdmin, CreatedAt: time.Now()}, persistence.ErrEmailIsAlreadyExists)

	hash, _ := bcrypt.GenerateFromPassword([]byte(dummyAdminPassword), bcrypt.DefaultCost)
	userRepo.EXPECT().
		GetUserByEmail(gomock.Any(), dummyAdminEmail).
		Return(model.User{ID: "adm", Email: dummyAdminEmail, PasswordHash: string(hash), Role: model.UserRoleAdmin, CreatedAt: time.Now()}, nil)

	resp, err := svc.DummyLogin(context.Background(), userservice.DummyLoginRequest{Role: string(model.UserRoleAdmin)})
	assert.NoError(t, err)
	assert.NotEmpty(t, resp.Token)
}

func TestUserService_DummyLogin_WrongRole(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userRepo := mocks.NewMockUserRepository(ctrl)
	svc := NewUserService(userRepo, "jwtsecret")

	resp, err := svc.DummyLogin(context.Background(), userservice.DummyLoginRequest{Role: "broken"})
	assert.ErrorIs(t, err, ErrInvalidRole)
	assert.Empty(t, resp.Token)
}
