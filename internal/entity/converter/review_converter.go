package converter

import (
	"jonathangunawan30/rately/internal/entity/response"
	"jonathangunawan30/rately/internal/model"
)

func ToReviewResponse(review *model.Review) *response.ReviewResponse {
	return &response.ReviewResponse{
		ID:        review.ID,
		UserID:    review.UserID,
		ProductID: review.ProductID,
		Rating:    review.Rating,
		Comment:   review.Comment,
		CreatedAt: review.CreatedAt,
		UpdatedAt: review.UpdatedAt,
	}
}

func ToReviewResponses(reviews []*model.Review) []*response.ReviewResponse {
	var reviewResponses []*response.ReviewResponse
	for _, review := range reviews {
		reviewResponses = append(reviewResponses, ToReviewResponse(review))
	}
	return reviewResponses
}
