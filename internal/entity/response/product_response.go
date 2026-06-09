package response

import "time"

type ProductResponse struct {
	ID          int              `json:"id"`
	UserID      int              `json:"user_id"`
	Name        string           `json:"name"`
	Description *string          `json:"description"`
	Price       int64            `json:"price"`
	Stock       int              `json:"stock"`
	Reviews     []*ProductReview `json:"reviews"`
	CreatedAt   *time.Time       `json:"created_at"`
	UpdatedAt   *time.Time       `json:"updated_at"`
}

type ProductReview struct {
	ID        int        `json:"id"`
	UserID    int        `json:"user_id"`
	Rating    int8       `json:"rating"`
	Comment   *string    `json:"comment"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`
}
