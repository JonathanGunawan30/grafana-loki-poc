package error

import "errors"

var (
	EmailAlreadyExists = errors.New("email already exists")
	ErrProductNotFound = errors.New("product not found")
	ErrReviewNotFound  = errors.New("review not found")
)
