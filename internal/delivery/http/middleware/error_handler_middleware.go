package middleware

import (
	"errors"
	"jonathangunawan30/rately/internal/entity/response"
	errRepo "jonathangunawan30/rately/internal/error"
	"net/http"
	"strings"

	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/valyala/fasthttp"
)

func DomainErrorToHTTPStatus(err error) int {
	switch {
	case errors.Is(err, errRepo.ErrReviewNotFound):
		return http.StatusNotFound
	case errors.Is(err, errRepo.ErrProductNotFound):
		return http.StatusNotFound
	case errors.Is(err, errRepo.EmailAlreadyExists):
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func NewErrorHandler(trans ut.Translator) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		status := DomainErrorToHTTPStatus(err)

		var validationErrs validator.ValidationErrors
		if errors.As(err, &validationErrs) {
			status = fiber.StatusBadRequest

			errMessages := make([]string, 0, len(validationErrs))
			for _, e := range validationErrs {
				errMessages = append(errMessages, e.Translate(trans))
			}
			return c.Status(status).JSON(response.WebResponseError{
				Code:   status,
				Status: fasthttp.StatusMessage(status),
				Error:  strings.Join(errMessages, ", "),
			})
		}

		var fiberErr *fiber.Error
		if errors.As(err, &fiberErr) {
			status = fiberErr.Code
		}

		if !errors.As(err, &validationErrs) && !errors.As(err, &fiberErr) {
			status = DomainErrorToHTTPStatus(err)
		}

		return c.Status(status).JSON(response.WebResponseError{
			Code:   status,
			Status: fasthttp.StatusMessage(status),
			Error:  err.Error(),
		})
	}
}
