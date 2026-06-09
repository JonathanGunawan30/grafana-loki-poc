package usecase

import (
	"context"
	"jonathangunawan30/rately/internal/entity/request"
	"jonathangunawan30/rately/internal/entity/response"
)

type ProductUsecase interface {
	Create(ctx context.Context, request *request.ProductCreateRequest) (*response.ProductResponse, error)
	GetAll(ctx context.Context) ([]*response.ProductResponse, error)
	GetDetail(ctx context.Context, productID int) (*response.ProductResponse, error)
	Update(ctx context.Context, updateRequest *request.ProductUpdateRequest) (*response.ProductResponse, error)
	Delete(ctx context.Context, productID, userID int) error
}
