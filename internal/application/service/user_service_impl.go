package service

import (
	"context"
	"errors"

	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/persistence"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/application/interfaces/service/userservice"
	"github.com/avito-internships/test-backend-1-mxdnght0/internal/model"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	dummyAdminEmail    = "dummyAdmin@example.com"
	dummyAdminPassword = "dummyAdmin"
	dummyUserEmail     = "dummyUser@example.com"
	dummyUserPassword  = "dummyUser"
)

type userServiceImpl struct {
	userRepo  persistence.UserRepository
	jwtSecret []byte
}

func NewUserService(userRepo persistence.UserRepository, jwtSecret string) userservice.UserService {
	return &userServiceImpl{
		userRepo:  userRepo,
		jwtSecret: []byte(jwtSecret),
	}
}

func (u *userServiceImpl) RegisterUser(ctx context.Context, req userservice.RegisterUserRequest) (userservice.RegisterUserResponse, error) {
	if req.Role != string(model.UserRoleAdmin) && req.Role != string(model.UserRoleUser) {
		return userservice.RegisterUserResponse{}, ErrInvalidRole
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return userservice.RegisterUserResponse{}, err
	}

	user, err := u.userRepo.CreateUser(ctx, req.Email, string(hashedPassword), req.Role)
	if err != nil {
		if errors.Is(err, persistence.ErrEmailIsAlreadyExists) {
			return userservice.RegisterUserResponse{}, ErrEmailIsAlreadyExists
		}

		return userservice.RegisterUserResponse{}, err
	}

	return mapRegisterUser(user), nil
}

func (u *userServiceImpl) LoginUser(ctx context.Context, req userservice.LoginUserRequest) (userservice.LoginUserResponse, error) {
	user, err := u.userRepo.GetUserByEmail(ctx, req.Email)
	if err != nil {
		if errors.Is(err, persistence.ErrUserNotFound) {
			return userservice.LoginUserResponse{}, ErrUserNotFound
		}

		return userservice.LoginUserResponse{}, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
			return userservice.LoginUserResponse{}, ErrInvalidCredentials
		}

		return userservice.LoginUserResponse{}, err
	}

	token, err := u.createToken(user.ID, string(user.Role))
	if err != nil {
		return userservice.LoginUserResponse{}, err
	}

	return userservice.LoginUserResponse{Token: token}, nil
}

func (u *userServiceImpl) DummyLogin(ctx context.Context, req userservice.DummyLoginRequest) (userservice.DummyLoginResponse, error) {
	var email string
	var password string

	if req.Role == string(model.UserRoleAdmin) {
		email = dummyAdminEmail
		password = dummyAdminPassword
	} else if req.Role == string(model.UserRoleUser) {
		email = dummyUserEmail
		password = dummyUserPassword
	} else {
		return userservice.DummyLoginResponse{}, ErrInvalidRole
	}

	_, err := u.RegisterUser(ctx, userservice.RegisterUserRequest{
		Email:    email,
		Password: password,
		Role:     req.Role,
	})

	if err != nil && !errors.Is(err, ErrEmailIsAlreadyExists) {
		return userservice.DummyLoginResponse{}, err
	}

	loginResponse, err := u.LoginUser(ctx, userservice.LoginUserRequest{
		Email:    email,
		Password: password,
	})

	if err != nil {
		return userservice.DummyLoginResponse{}, err
	}

	return userservice.DummyLoginResponse(loginResponse), nil
}

func (u *userServiceImpl) createToken(userID, role string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": userID,
		"role":    role,
	})

	tokenString, err := token.SignedString(u.jwtSecret)
	if err != nil {
		return "", err
	}
	return tokenString, nil
}

func mapRegisterUser(user model.User) userservice.RegisterUserResponse {
	return userservice.RegisterUserResponse{
		ID:        user.ID,
		Email:     user.Email,
		Role:      string(user.Role),
		CreatedAt: user.CreatedAt,
	}
}
