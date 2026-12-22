package main

import (
	"os"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/deividr/zion-api/internal/application/use-cases/upload"
	"github.com/deividr/zion-api/internal/controller"
	"github.com/deividr/zion-api/internal/infra/database"
	ordersControllers "github.com/deividr/zion-api/internal/infra/factory/controllers/orders"
	"github.com/deividr/zion-api/internal/infra/factory/services"
	"github.com/deividr/zion-api/internal/infra/repository/postgres"
	"github.com/deividr/zion-api/internal/middleware"
	"github.com/deividr/zion-api/internal/usecase"
)

func main() {
	godotenv.Load()

	// Setup database connection
	dbPool := database.GetConnection()
	defer dbPool.Close()

	// Setup router
	r := gin.Default()

	// CORS configuration
	corsConfig := cors.Config{
		AllowOrigins:     strings.Split(os.Getenv("ALLOWED_ORIGINS"), ","),
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}

	r.Use(cors.New(corsConfig))

	// Grupo de rotas protegidas
	protected := r.Group("")
	protected.Use(middleware.AuthMiddleware(os.Getenv("CLERK_PEM_PUBLIC_KEY")))

	productRoutes(protected, dbPool)
	customerRoutes(protected, dbPool)
	categoryRoutes(protected, dbPool)
	orderRoutes(protected, dbPool)
	reportRoutes(protected, dbPool)
	uploadRoutes(protected)

	r.Run(":8000")
}

func productRoutes(router *gin.RouterGroup, pool *pgxpool.Pool) {
	// Setup repositories
	productRepo := postgres.NewPgProductRepository(pool)
	// Setup use cases
	productUseCase := usecase.NewProductUseCase(productRepo)
	// Setup controllers
	productController := controller.NewProductController(productUseCase)
	router.GET("/products", productController.GetAll)
	router.GET("/products/:id", productController.GetById)
	router.PUT("/products/:id", productController.Update)
	router.DELETE("/products/:id", productController.Delete)
	router.POST("/products", productController.Create)
}

func uploadRoutes(router *gin.RouterGroup) {
	// Setup repositories
	uploadRepo, err := services.NewTigrisUploadRepository()
	if err != nil {
		panic(err)
	}

	// Setup use cases
	uploadUseCase := upload.NewUploadUseCase(uploadRepo)

	// Setup controllers
	uploadController := controller.NewUploadController(uploadUseCase)

	router.GET("/pre-signed-url", uploadController.GetPresignedURL)
}

func customerRoutes(router *gin.RouterGroup, pool *pgxpool.Pool) {
	// Setup repositories
	customerRepo := postgres.NewPgCustomerRepository(pool)
	addressRepo := postgres.NewPgAddressRepository(pool)

	// Setup use cases
	customerUseCase := usecase.NewCustomerUseCase(customerRepo)
	addressUseCase := usecase.NewAddressUseCase(addressRepo)

	// Setup controllers
	customerController := controller.NewCustomerController(customerUseCase, addressUseCase)
	addressController := controller.NewAddressController(addressUseCase)

	router.GET("/customers", customerController.GetAll)
	router.GET("/customers/:id", customerController.GetById)
	router.PUT("/customers/:id", customerController.Update)
	router.DELETE("/customers/:id", customerController.Delete)
	router.POST("/customers", customerController.Create)

	router.GET("customers/:id/addresses", addressController.GetByCustomerId)
	router.PUT("customers/:id/addresses/:addressId", addressController.Update)
	router.DELETE("customers/:id/addresses/:addressId", addressController.Delete)
	router.POST("customers/:id/addresses", addressController.Create)
}

func categoryRoutes(router *gin.RouterGroup, pool *pgxpool.Pool) {
	// Setup repositories
	categoryRepo := postgres.NewPgCategoryProductRepository(pool)

	// Setup use cases
	categoryUseCase := usecase.NewCategoryProductUseCase(categoryRepo)

	// Setup controllers
	categoryController := controller.NewCategoryProductController(categoryUseCase)

	router.GET("/categories", categoryController.GetAll)
	router.GET("/categories/:id", categoryController.GetById)
	router.PUT("/categories/:id", categoryController.Update)
	router.DELETE("/categories/:id", categoryController.Delete)
}

func orderRoutes(router *gin.RouterGroup, pool *pgxpool.Pool) {
	// Setup repositories
	orderRepo := postgres.NewPgOrderRepository(pool)
	addressRepo := postgres.NewPgAddressRepository(pool)
	customerRepo := postgres.NewPgCustomerRepository(pool)

	// Setup use cases
	orderUseCase := usecase.NewOrderUseCase(orderRepo, addressRepo, customerRepo)

	// Setup controllers
	orderController := controller.NewOrderController(orderUseCase)

	orderByIdController := ordersControllers.GetOrderByIdControllerFactory(pool)

	router.GET("/orders", orderController.GetAll)
	router.GET("/orders/:id", orderByIdController.Handle)
	router.PUT("/orders/:id", orderController.Update)
	router.DELETE("/orders/:id", orderController.Delete)
	router.POST("/orders", orderController.Create)
	router.POST("/orders/:id/print-result", orderController.SetPrintResult)
	router.POST("/orders/:id/reprint", orderController.RequestPrint)
	router.POST("/print-queue/claim", orderController.ClaimNextPrint)
}

func reportRoutes(router *gin.RouterGroup, pool *pgxpool.Pool) {
	reportRepo := postgres.NewPgReportRepository(pool)
	reportUseCase := usecase.NewReportUseCase(reportRepo)
	reportController := controller.NewReportController(reportUseCase)

	router.GET("/reports/sales", reportController.GetSales)
}
