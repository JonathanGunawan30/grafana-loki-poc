package request

type ReviewCreateRequest struct {
	UserID    int     `json:"user_id" validate:"required"`
	ProductID int     `json:"product_id" validate:"required"`
	Rating    int8    `json:"rating" validate:"required"`
	Comment   *string `json:"comment" validate:"omitempty,max=500"`
}
