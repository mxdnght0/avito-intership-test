package userservice

import "context"

type UserService interface {
	RegisterUser(ctx context.Context, req RegisterUserRequest) (RegisterUserResponse, error)
	LoginUser(ctx context.Context, req LoginUserRequest) (LoginUserResponse, error)
	DummyLogin(ctx context.Context, req DummyLoginRequest) (DummyLoginResponse, error)
}
