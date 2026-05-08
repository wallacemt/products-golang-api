package main

import (
	"go-api/controller"
	"go-api/db"
	"go-api/middleware"
	"go-api/repository"
	"go-api/usecase"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	server := gin.Default()

	dbConnection, err := db.ConnectDb()
	if err != nil {
		log.Fatalf("Erro ao conectar ao banco de dados: %v", err)
	}

	// Repositories
	productRepository := repository.NewProductRepository(dbConnection)
	authRepository := repository.NewAuthRepository(dbConnection)

	// Use cases
	productUsecase := usecase.NewProductUseCase(productRepository)
	authUseCase := usecase.NewAuthUseCase(authRepository)

	// Controllers
	productController := controller.NewProductController(productUsecase)
	authController := controller.NewAuthController(authUseCase)

	server.GET("/ping", func(ctx *gin.Context) {
		ctx.JSON(200, gin.H{"message": "pong"})
	})

	// Auth routes
	server.POST("/register", authController.Register)
	server.POST("/login", authController.Login)

	// Protected routes
	protected := server.Group("/api")
	protected.Use(middleware.AuthMiddleware())

	protected.GET("/products", productController.GetProducts)
	protected.GET("/product/:id", productController.GetProductById)
	protected.POST("/product", productController.CreateProduct)
	protected.PUT("/product/:id", productController.UpdateProduct)
	protected.DELETE("/product/:id", productController.DeleteById)

	server.Run(":8080")
}
