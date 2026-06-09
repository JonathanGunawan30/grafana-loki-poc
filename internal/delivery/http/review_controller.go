package http

import (
	"jonathangunawan30/rately/internal/entity/request"
	"jonathangunawan30/rately/internal/entity/response"
	"jonathangunawan30/rately/internal/usecase"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
	"github.com/valyala/fasthttp"
)

type ReviewController struct {
	log           *logrus.Logger
	validate      *validator.Validate
	reviewUsecase usecase.ReviewUsecase
}

func NewReviewController(log *logrus.Logger, validate *validator.Validate, reviewUsecase usecase.ReviewUsecase) *ReviewController {
	return &ReviewController{log: log, validate: validate, reviewUsecase: reviewUsecase}
}

func (r *ReviewController) Create(c fiber.Ctx) error {
	userID, err := strconv.Atoi(c.Get("X-User-ID"))
	if err != nil {
		return err
	}

	req := &request.ReviewCreateRequest{}
	if err = c.Bind().Body(req); err != nil {
		r.log.Errorf("failed to bind request body: %v", err)
		return err
	}

	req.UserID = userID
	if err = r.validate.Struct(req); err != nil {
		r.log.Errorf("failed to validate request: %v", err)
		return err
	}

	reviewResponse, err := r.reviewUsecase.Create(c.Context(), req)
	if err != nil {
		return err
	}

	status := fiber.StatusCreated
	return c.Status(status).JSON(
		response.WebResponse[*response.ReviewResponse]{
			Code:   status,
			Status: fasthttp.StatusMessage(status),
			Data:   reviewResponse,
		},
	)
}

func (r *ReviewController) GetAllByProduct(c fiber.Ctx) error {
	productID, err := strconv.Atoi(c.Params("productID"))
	if err != nil {
		return err
	}

	reviewResponses, err := r.reviewUsecase.GetAllByProduct(c.Context(), productID)
	if err != nil {
		return err
	}

	status := fiber.StatusOK
	return c.Status(status).JSON(
		response.WebResponse[[]*response.ReviewResponse]{
			Code:   status,
			Status: fasthttp.StatusMessage(status),
			Data:   reviewResponses,
		},
	)
}

func (r *ReviewController) GetDetail(c fiber.Ctx) error {
	reviewID, err := strconv.Atoi(c.Params("reviewID"))
	if err != nil {
		return err
	}

	reviewResponse, err := r.reviewUsecase.GetDetail(c.Context(), reviewID)
	if err != nil {
		return err
	}

	status := fiber.StatusOK
	return c.Status(status).JSON(
		response.WebResponse[*response.ReviewResponse]{
			Code:   status,
			Status: fasthttp.StatusMessage(status),
			Data:   reviewResponse,
		},
	)
}

func (r *ReviewController) Update(c fiber.Ctx) error {
	reviewID, err := strconv.Atoi(c.Params("reviewID"))
	if err != nil {
		return err
	}

	userID, err := strconv.Atoi(c.Get("X-User-ID"))
	if err != nil {
		return err
	}

	req := &request.ReviewUpdateRequest{}
	if err = c.Bind().Body(req); err != nil {
		r.log.Errorf("failed to bind request body: %v", err)
		return err
	}

	req.ID = reviewID
	req.UserID = userID

	if err = r.validate.Struct(req); err != nil {
		r.log.Errorf("failed to validate request: %v", err)
		return err
	}

	reviewResponse, err := r.reviewUsecase.Update(c.Context(), req)
	if err != nil {
		return err
	}

	status := fiber.StatusOK
	return c.Status(status).JSON(
		response.WebResponse[*response.ReviewResponse]{
			Code:   status,
			Status: fasthttp.StatusMessage(status),
			Data:   reviewResponse,
		},
	)
}

func (r *ReviewController) Delete(c fiber.Ctx) error {
	reviewID, err := strconv.Atoi(c.Params("reviewID"))
	if err != nil {
		return err
	}

	userID, err := strconv.Atoi(c.Get("X-User-ID"))
	if err != nil {
		return err
	}

	if err = r.reviewUsecase.Delete(c.Context(), reviewID, userID); err != nil {
		return err
	}

	status := fiber.StatusOK
	return c.Status(status).JSON(
		response.WebResponse[any]{
			Code:   status,
			Status: fasthttp.StatusMessage(status),
			Data:   nil,
		},
	)
}
