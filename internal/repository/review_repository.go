package repository

import (
	"context"
	"jonathangunawan30/rately/internal/model"
)

type ReviewRepository interface {
	Save(ctx context.Context, review *model.Review) (*model.Review, error)
	GetAllByProduct(ctx context.Context, productID int) ([]*model.Review, error)
	GetDetail(ctx context.Context, reviewID int) (*model.Review, error)
	Update(ctx context.Context, review *model.Review) (*model.Review, error)
	Delete(ctx context.Context, reviewID, userID int) error
}
