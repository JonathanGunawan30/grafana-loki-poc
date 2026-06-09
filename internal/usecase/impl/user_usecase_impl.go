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
	"golang.org/x/crypto/bcrypt"
)

type UserUsecase struct {
	log            *logrus.Logger
	tx             tx.TxManager
	userRepository repository.UserRepository
}

func NewUserUsecase(log *logrus.Logger, tx tx.TxManager, userRepository repository.UserRepository) usecase.UserUsecase {
	return &UserUsecase{log: log, tx: tx, userRepository: userRepository}
}

func (u *UserUsecase) Register(ctx context.Context, request *request.UserRegisterRequest) (*response.UserResponse, error) {
	userResponse := &response.UserResponse{}
	err := u.tx.RunInTx(ctx, func(ctx context.Context) error {

		passwordHashed, err := bcrypt.GenerateFromPassword([]byte(request.Password), bcrypt.DefaultCost)
		if err != nil {
			u.log.Errorf("failed to hashing password: %v", err)
			return err
		}

		user := &model.User{
			ID:       0,
			Name:     request.Name,
			Email:    request.Email,
			Password: string(passwordHashed),
		}

		user, err = u.userRepository.Save(ctx, user)
		if err != nil {
			u.log.Errorf("failed to save user: %v", err)
			return err
		}

		userResponse = converter.ToUserResponse(user)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return userResponse, nil
}

func (u *UserUsecase) GetAll(ctx context.Context) ([]*response.UserResponse, error) {
	var userResponses []*response.UserResponse
	err := u.tx.RunInTx(ctx, func(ctx context.Context) error {
		users, err := u.userRepository.GetAll(ctx)
		if err != nil {
			u.log.Errorf("failed to get all users: %v", err)
			return err
		}

		userResponses = converter.ToUserResponses(users)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return userResponses, nil
}
