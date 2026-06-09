package usecase

import (
	"context"
	"jonathangunawan30/rately/internal/entity/request"
	"jonathangunawan30/rately/internal/entity/response"
)

type UserUsecase interface {
	Register(ctx context.Context, request *request.UserRegisterRequest) (*response.UserResponse, error)
	GetAll(ctx context.Context) ([]*response.UserResponse, error)
}
