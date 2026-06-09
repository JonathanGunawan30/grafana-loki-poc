package config

import (
	"fmt"
	deliveryHttp "jonathangunawan30/rately/internal/delivery/http"
	"jonathangunawan30/rately/internal/delivery/http/middleware"
	"jonathangunawan30/rately/internal/delivery/http/router"
	"jonathangunawan30/rately/internal/repository"
	repositoryImpl "jonathangunawan30/rately/internal/repository/impl"
	txManager "jonathangunawan30/rately/internal/tx"
	usecaseImpl "jonathangunawan30/rately/internal/usecase/impl"

	"github.com/gofiber/fiber/v3"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

func Bootstrap(config *viper.Viper, log *logrus.Logger, db *gorm.DB) {
	validate, trans := NewValidator()

	tx := txManager.NewTx(db)

	base := repository.NewBaseRepository(db)

	userRepository := repositoryImpl.NewUserRepository(log, base)
	productRepository := repositoryImpl.NewProductRepository(log, base)
	reviewRepository := repositoryImpl.NewReviewRepository(log, base)

	userUsecase := usecaseImpl.NewUserUsecase(log, tx, userRepository)
	productUsecase := usecaseImpl.NewProductUsecase(log, tx, productRepository)
	reviewUsecase := usecaseImpl.NewReviewUsecase(log, tx, reviewRepository)

	userController := deliveryHttp.NewUserController(log, validate, userUsecase)
	productController := deliveryHttp.NewProductController(log, validate, productUsecase)
	reviewController := deliveryHttp.NewReviewController(log, validate, reviewUsecase)

	app := fiber.New(fiber.Config{
		ErrorHandler: middleware.NewErrorHandler(trans),
	})

	router.NewRouter(app, log, config, userController, productController, reviewController)

	port := config.GetInt("APP_PORT")
	if port == 0 {
		port = 3000
	}
	address := fmt.Sprintf(":%d", port)
	log.Infof("Server started at %s", address)
	if err := app.Listen(address); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
