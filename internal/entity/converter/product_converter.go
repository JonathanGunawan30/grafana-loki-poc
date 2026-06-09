package converter

import (
	"jonathangunawan30/rately/internal/entity/response"
	"jonathangunawan30/rately/internal/model"
)

func ToProductResponse(product *model.Product) *response.ProductResponse {
	return &response.ProductResponse{
		ID:          product.ID,
		UserID:      product.UserID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Stock:       product.Stock,
		Reviews:     ToProductReviewResponses(product.Reviews),
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}
}

func ToProductResponses(products []*model.Product) []*response.ProductResponse {
	var productResponses []*response.ProductResponse
	for _, product := range products {
		productResponses = append(productResponses, ToProductResponse(product))
	}
	return productResponses
}

func ToProductReviewResponse(review *model.Review) *response.ProductReview {
	return &response.ProductReview{
		ID:        review.ID,
		UserID:    review.UserID,
		Rating:    review.Rating,
		Comment:   review.Comment,
		CreatedAt: review.CreatedAt,
		UpdatedAt: review.UpdatedAt,
	}
}

func ToProductReviewResponses(reviews []*model.Review) []*response.ProductReview {
	var productReviews []*response.ProductReview
	for _, review := range reviews {
		productReviews = append(productReviews, ToProductReviewResponse(review))
	}
	return productReviews
}
