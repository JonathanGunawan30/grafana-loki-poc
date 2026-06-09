package impl

import (
	"context"
	"errors"
	errRepo "jonathangunawan30/rately/internal/error"
	"jonathangunawan30/rately/internal/model"
	"jonathangunawan30/rately/internal/repository"

	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
)

type ReviewRepository struct {
	log  *logrus.Logger
	base *repository.BaseRepository
}

func NewReviewRepository(log *logrus.Logger, base *repository.BaseRepository) repository.ReviewRepository {
	return &ReviewRepository{log: log, base: base}
}

func (r *ReviewRepository) Save(ctx context.Context, review *model.Review) (*model.Review, error) {
	if err := r.base.GetDB(ctx).WithContext(ctx).Create(review).Error; err != nil {
		return nil, err
	}
	return review, nil
}

func (r *ReviewRepository) GetAllByProduct(ctx context.Context, productID int) ([]*model.Review, error) {
	var reviews []*model.Review
	if err := r.base.GetDB(ctx).WithContext(ctx).Where("product_id = ?", productID).Find(&reviews).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errRepo.ErrReviewNotFound
		}
		return nil, err
	}
	return reviews, nil
}

func (r *ReviewRepository) GetDetail(ctx context.Context, reviewID int) (*model.Review, error) {
	review := &model.Review{}
	if err := r.base.GetDB(ctx).WithContext(ctx).Where("id = ?", reviewID).First(review).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errRepo.ErrReviewNotFound
		}
		return nil, err
	}
	return review, nil
}

func (r *ReviewRepository) Update(ctx context.Context, review *model.Review) (*model.Review, error) {
	result := r.base.GetDB(ctx).WithContext(ctx).Where("id = ? AND user_id = ?", review.ID, review.UserID).Updates(review)

	if result.RowsAffected == 0 {
		return nil, errRepo.ErrReviewNotFound
	}

	if result.Error != nil {
		return nil, result.Error
	}

	detail, err := r.GetDetail(ctx, review.ID)
	if err != nil {
		return nil, err
	}

	return detail, nil

}

func (r *ReviewRepository) Delete(ctx context.Context, reviewID, userID int) error {
	result := r.base.GetDB(ctx).WithContext(ctx).Where("id = ? AND user_id = ?", reviewID, userID).Delete(&model.Review{})

	if result.RowsAffected == 0 {
		return errRepo.ErrReviewNotFound
	}

	return result.Error
}
