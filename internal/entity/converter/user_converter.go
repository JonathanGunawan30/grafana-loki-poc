package converter

import (
	"jonathangunawan30/rately/internal/entity/response"
	"jonathangunawan30/rately/internal/model"
)

func ToUserResponse(user *model.User) *response.UserResponse {
	return &response.UserResponse{
		ID:        user.ID,
		Name:      user.Name,
		Email:     user.Email,
		CreatedAt: user.CreatedAt,
		UpdatedAt: user.UpdatedAt,
	}
}

func ToUserResponses(users []*model.User) []*response.UserResponse {
	var userResponse []*response.UserResponse
	for _, user := range users {
		userResponse = append(userResponse, ToUserResponse(user))
	}
	return userResponse
}
