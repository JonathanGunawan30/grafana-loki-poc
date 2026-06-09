package request

type ProductCreateRequest struct {
	UserID      int     `json:"user_id" validate:"required"`
	Name        string  `json:"name" validate:"required,max=255"`
	Description *string `json:"description" validate:"omitempty,max=500"`
	Price       int64   `json:"price" validate:"required"`
	Stock       int     `json:"stock" validate:"required"`
}
