package router

import (
	"jonathangunawan30/rately/internal/delivery/http"
	"jonathangunawan30/rately/internal/delivery/http/middleware"

	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

func NewRouter(app *fiber.App, log *logrus.Logger, config *viper.Viper, userController *http.UserController, productController *http.ProductController, reviewController *http.ReviewController) *fiber.App {
	auth := middleware.AuthMiddleware(log, config)

	api := app.Group("/api")

	api.Post("/users/register", userController.Register)
	api.Get("/users", userController.GetAll)

	api.Post("/products", auth, productController.Create)
	api.Get("/products", productController.GetAll)
	api.Get("/products/:productID", productController.GetDetail)
	api.Put("/products/:productID", auth, productController.Update)
	api.Delete("/products/:productID", auth, productController.Delete)
	api.Get("/products/:productID/reviews", reviewController.GetAllByProduct)

	api.Post("/reviews", auth, reviewController.Create)
	api.Get("/reviews/:reviewID", reviewController.GetDetail)
	api.Put("/reviews/:reviewID", auth, reviewController.Update)
	api.Delete("/reviews/:reviewID", auth, reviewController.Delete)

	return app
}
