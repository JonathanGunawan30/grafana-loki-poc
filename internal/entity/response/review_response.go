package response

import "time"

type ReviewResponse struct {
	ID        int        `json:"id"`
	UserID    int        `json:"user_id"`
	ProductID int        `json:"product_id"`
	Rating    int8       `json:"rating"`
	Comment   *string    `json:"comment"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
