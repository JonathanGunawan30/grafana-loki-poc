package repository

import (
	"context"
	"jonathangunawan30/rately/internal/model"
)

type ProductRepository interface {
	Save(ctx context.Context, product *model.Product) (*model.Product, error)
	GetAll(ctx context.Context) ([]*model.Product, error)
	GetDetail(ctx context.Context, productID int) (*model.Product, error)
	Update(ctx context.Context, product *model.Product) (*model.Product, error)
	Delete(ctx context.Context, productID, userID int) error
}
