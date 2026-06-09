package usecase

import (
	"context"
	"jonathangunawan30/rately/internal/entity/request"
	"jonathangunawan30/rately/internal/entity/response"
)

type ReviewUsecase interface {
	Create(ctx context.Context, request *request.ReviewCreateRequest) (*response.ReviewResponse, error)
	GetAllByProduct(ctx context.Context, productID int) ([]*response.ReviewResponse, error)
	GetDetail(ctx context.Context, reviewID int) (*response.ReviewResponse, error)
	Update(ctx context.Context, request *request.ReviewUpdateRequest) (*response.ReviewResponse, error)
	Delete(ctx context.Context, reviewID, userID int) error
}
