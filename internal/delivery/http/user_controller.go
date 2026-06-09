package http

import (
	"jonathangunawan30/rately/internal/entity/request"
	"jonathangunawan30/rately/internal/entity/response"
	"jonathangunawan30/rately/internal/usecase"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
	"github.com/valyala/fasthttp"
)

type UserController struct {
	log         *logrus.Logger
	validate    *validator.Validate
	userUsecase usecase.UserUsecase
}

func NewUserController(log *logrus.Logger, validate *validator.Validate, userUsecase usecase.UserUsecase) *UserController {
	return &UserController{log: log, validate: validate, userUsecase: userUsecase}
}

func (u *UserController) Register(c fiber.Ctx) error {
	req := &request.UserRegisterRequest{}

	if err := c.Bind().Body(req); err != nil {
		u.log.Errorf("failed to bind request body: %v", err)
		return err
	}

	if err := u.validate.Struct(req); err != nil {
		u.log.Errorf("failed to validate request: %v", err)
		return err
	}

	userResponse, err := u.userUsecase.Register(c.Context(), req)
	if err != nil {
		return err
	}

	status := fiber.StatusCreated
	return c.Status(status).JSON(
		response.WebResponse[*response.UserResponse]{
			Code:   status,
			Status: fasthttp.StatusMessage(status),
			Data:   userResponse,
		},
	)
}

func (u *UserController) GetAll(c fiber.Ctx) error {
	userResponses, err := u.userUsecase.GetAll(c.Context())
	if err != nil {
		return err
	}

	status := fiber.StatusOK
	return c.Status(status).JSON(
		response.WebResponse[[]*response.UserResponse]{
			Code:   status,
			Status: fasthttp.StatusMessage(status),
			Data:   userResponses,
		},
	)
}
