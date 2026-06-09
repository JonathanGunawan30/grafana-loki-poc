package impl

import (
	"context"
	"jonathangunawan30/rately/internal/entity/converter"
	"jonathangunawan30/rately/internal/entity/request"
	"jonathangunawan30/rately/internal/entity/response"
	"jonathangunawan30/rately/internal/model"
	"jonathangunawan30/rately/internal/repository"
	"jonathangunawan30/rately/internal/tx"
	"jonathangunawan30/rately/internal/usecase"

	"github.com/sirupsen/logrus"
)

type ReviewUsecase struct {
	log              *logrus.Logger
	tx               tx.TxManager
	reviewRepository repository.ReviewRepository
}

func NewReviewUsecase(log *logrus.Logger, tx tx.TxManager, reviewRepository repository.ReviewRepository) usecase.ReviewUsecase {
	return &ReviewUsecase{log: log, tx: tx, reviewRepository: reviewRepository}
}

func (r *ReviewUsecase) Create(ctx context.Context, request *request.ReviewCreateRequest) (*response.ReviewResponse, error) {
	reviewResponse := &response.ReviewResponse{}
	err := r.tx.RunInTx(ctx, func(ctx context.Context) error {

		review := &model.Review{
			UserID:    request.UserID,
			ProductID: request.ProductID,
			Rating:    request.Rating,
			Comment:   request.Comment,
		}

		review, err := r.reviewRepository.Save(ctx, review)
		if err != nil {
			r.log.Errorf("failed to save review: %v", err)
			return err
		}

		reviewResponse = converter.ToReviewResponse(review)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return reviewResponse, nil
}

func (r *ReviewUsecase) GetAllByProduct(ctx context.Context, productID int) ([]*response.ReviewResponse, error) {
	var reviewResponses []*response.ReviewResponse

	err := r.tx.RunInTx(ctx, func(ctx context.Context) error {
		reviews, err := r.reviewRepository.GetAllByProduct(ctx, productID)
		if err != nil {
			r.log.Errorf("failed to get all reviews: %v", err)
			return err
		}

		reviewResponses = converter.ToReviewResponses(reviews)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return reviewResponses, nil
}

func (r *ReviewUsecase) GetDetail(ctx context.Context, reviewID int) (*response.ReviewResponse, error) {
	reviewResponse := &response.ReviewResponse{}
	err := r.tx.RunInTx(ctx, func(ctx context.Context) error {
		review, err := r.reviewRepository.GetDetail(ctx, reviewID)
		if err != nil {
			r.log.Errorf("failed to get review detail: %v", err)
			return err
		}

		reviewResponse = converter.ToReviewResponse(review)
		return err
	})

	if err != nil {
		return nil, err
	}

	return reviewResponse, nil
}

func (r *ReviewUsecase) Update(ctx context.Context, request *request.ReviewUpdateRequest) (*response.ReviewResponse, error) {
	reviewResponse := &response.ReviewResponse{}

	err := r.tx.RunInTx(ctx, func(ctx context.Context) error {

		review := &model.Review{
			ID:        request.ID,
			UserID:    request.UserID,
			ProductID: request.ProductID,
			Rating:    request.Rating,
			Comment:   request.Comment,
		}

		review, err := r.reviewRepository.Update(ctx, review)
		if err != nil {
			r.log.Errorf("failed to update review: %v", err)
			return err
		}

		reviewResponse = converter.ToReviewResponse(review)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return reviewResponse, nil
}

func (r *ReviewUsecase) Delete(ctx context.Context, reviewID, userID int) error {
	return r.tx.RunInTx(ctx, func(ctx context.Context) error {
		err := r.reviewRepository.Delete(ctx, reviewID, userID)
		if err != nil {
			r.log.Errorf("failed to delete review: %v", err)
		}
		return err
	})
}
