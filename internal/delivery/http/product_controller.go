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

type ProductController struct {
	log            *logrus.Logger
	validate       *validator.Validate
	productUsecase usecase.ProductUsecase
}

func NewProductController(log *logrus.Logger, validate *validator.Validate, productUsecase usecase.ProductUsecase) *ProductController {
	return &ProductController{log: log, validate: validate, productUsecase: productUsecase}
}

func (p *ProductController) Create(c fiber.Ctx) error {
	req := &request.ProductCreateRequest{}
	if err := c.Bind().Body(req); err != nil {
		p.log.Errorf("failed to bind request body: %v", err)
		return err
	}

	userID, err := strconv.Atoi(c.Get("X-User-ID"))
	if err != nil {
		return err
	}

	req.UserID = userID

	if err = p.validate.Struct(req); err != nil {
		p.log.Errorf("failed to validate request: %v", err)
		return err
	}

	productResponse, err := p.productUsecase.Create(c.Context(), req)
	if err != nil {
		return err
	}

	status := fiber.StatusCreated
	return c.Status(status).JSON(
		response.WebResponse[*response.ProductResponse]{
			Code:   status,
			Status: fasthttp.StatusMessage(status),
			Data:   productResponse,
		},
	)
}

func (p *ProductController) GetAll(c fiber.Ctx) error {
	productResponses, err := p.productUsecase.GetAll(c.Context())
	if err != nil {
		return err
	}

	status := fiber.StatusOK
	return c.Status(status).JSON(
		response.WebResponse[[]*response.ProductResponse]{
			Code:   status,
			Status: fasthttp.StatusMessage(status),
			Data:   productResponses,
		},
	)
}

func (p *ProductController) GetDetail(c fiber.Ctx) error {
	productID, err := strconv.Atoi(c.Params("productID"))
	if err != nil {
		return err
	}

	productResponse, err := p.productUsecase.GetDetail(c.Context(), productID)
	if err != nil {
		return err
	}

	status := fiber.StatusOK
	return c.Status(status).JSON(
		response.WebResponse[*response.ProductResponse]{
			Code:   status,
			Status: fasthttp.StatusMessage(status),
			Data:   productResponse,
		},
	)
}

func (p *ProductController) Update(c fiber.Ctx) error {
	productID, err := strconv.Atoi(c.Params("productID"))
	if err != nil {
		return err
	}

	userID, err := strconv.Atoi(c.Get("X-User-ID"))
	if err != nil {
		return err
	}

	req := &request.ProductUpdateRequest{}
	if err = c.Bind().Body(req); err != nil {
		p.log.Errorf("failed to bind request body: %v", err)
		return err
	}

	req.ID = productID
	req.UserID = userID

	if err = p.validate.Struct(req); err != nil {
		p.log.Errorf("failed to validate request: %v", err)
		return err
	}

	productResponse, err := p.productUsecase.Update(c.Context(), req)
	if err != nil {
		return err
	}

	status := fiber.StatusOK
	return c.Status(status).JSON(
		response.WebResponse[*response.ProductResponse]{
			Code:   status,
			Status: fasthttp.StatusMessage(status),
			Data:   productResponse,
		},
	)
}

func (p *ProductController) Delete(c fiber.Ctx) error {
	productID, err := strconv.Atoi(c.Params("productID"))
	if err != nil {
		return err
	}

	userID, err := strconv.Atoi(c.Get("X-User-ID"))
	if err != nil {
		return err
	}

	if err = p.productUsecase.Delete(c.Context(), productID, userID); err != nil {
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
