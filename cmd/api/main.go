package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"

	"github.com/deividr/zion-api/internal/application/use-cases/upload"
	"github.com/deividr/zion-api/internal/controller"
	domainServices "github.com/deividr/zion-api/internal/domain/services"
	"github.com/deividr/zion-api/internal/infra/database"
	ordersControllers "github.com/deividr/zion-api/internal/infra/factory/controllers/orders"
	"github.com/deividr/zion-api/internal/infra/factory/services"
	"github.com/deividr/zion-api/internal/infra/logger"
	"github.com/deividr/zion-api/internal/infra/repository/postgres"
	"github.com/deividr/zion-api/internal/middleware"
	"github.com/deividr/zion-api/internal/usecase"
)

func main() {
	log := logger.New()

	if err := godotenv.Load(); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			log.Info("no .env file found, using the process environment")
		} else {
			log.Error("failed to load .env file", err)
		}
	}

	dbPool, err := database.GetConnection(context.Background(), os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatal("failed to connect to the database", err)
	}
	defer dbPool.Close()

	authMiddleware, err := middleware.AuthMiddleware(os.Getenv("CLERK_PEM_PUBLIC_KEY"))
	if err != nil {
		log.Fatal("invalid CLERK_PEM_PUBLIC_KEY", err)
	}

	uploadRepo, err := services.NewTigrisUploadRepository()
	if err != nil {
		log.Fatal("failed to set up the upload storage", err)
	}

	r := gin.New()
	r.Use(gin.Recovery(), gin.LoggerWithConfig(gin.LoggerConfig{Formatter: accessLogWithoutQuery}))

	corsConfig := cors.Config{
		AllowOrigins:     strings.Split(os.Getenv("ALLOWED_ORIGINS"), ","),
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}

	r.Use(cors.New(corsConfig))

	protected := r.Group("")
	protected.Use(authMiddleware)

	productRoutes(protected, dbPool)
	customerRoutes(protected, dbPool)
	categoryRoutes(protected, dbPool)
	orderRoutes(protected, dbPool)
	reportRoutes(protected, dbPool)
	uploadRoutes(protected, uploadRepo)

	if err := r.Run(":8000"); err != nil {
		log.Fatal("server stopped", err)
	}
}

func productRoutes(router *gin.RouterGroup, pool *pgxpool.Pool) {
	productRepo := postgres.NewPgProductRepository(pool)
	productUseCase := usecase.NewProductUseCase(productRepo)
	productController := controller.NewProductController(productUseCase)
	router.GET("/products", productController.GetAll)
	router.GET("/products/:id", productController.GetById)
	router.PUT("/products/:id", productController.Update)
	router.DELETE("/products/:id", productController.Delete)
	router.POST("/products", productController.Create)
}

func uploadRoutes(router *gin.RouterGroup, uploadRepo domainServices.UploadRepository) {
	uploadUseCase := upload.NewUploadUseCase(uploadRepo)
	uploadController := controller.NewUploadController(uploadUseCase)

	router.GET("/pre-signed-url", uploadController.GetPresignedURL)
}

func customerRoutes(router *gin.RouterGroup, pool *pgxpool.Pool) {
	customerRepo := postgres.NewPgCustomerRepository(pool)
	addressRepo := postgres.NewPgAddressRepository(pool)

	customerUseCase := usecase.NewCustomerUseCase(customerRepo)
	addressUseCase := usecase.NewAddressUseCase(addressRepo)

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
	categoryRepo := postgres.NewPgCategoryProductRepository(pool)

	categoryUseCase := usecase.NewCategoryProductUseCase(categoryRepo)

	categoryController := controller.NewCategoryProductController(categoryUseCase)

	router.GET("/categories", categoryController.GetAll)
	router.GET("/categories/:id", categoryController.GetById)
	router.PUT("/categories/:id", categoryController.Update)
	router.DELETE("/categories/:id", categoryController.Delete)
	router.POST("/categories", categoryController.Create)
}

func orderRoutes(router *gin.RouterGroup, pool *pgxpool.Pool) {
	orderRepo := postgres.NewPgOrderRepository(pool)
	addressRepo := postgres.NewPgAddressRepository(pool)
	customerRepo := postgres.NewPgCustomerRepository(pool)

	orderUseCase := usecase.NewOrderUseCase(orderRepo, addressRepo, customerRepo)

	orderController := controller.NewOrderController(orderUseCase)

	orderByIdController := ordersControllers.GetOrderByIdControllerFactory(pool)

	router.GET("/orders", orderController.GetAll)
	router.GET("/orders/:id", orderByIdController.Handle)
	router.PUT("/orders/:id", orderController.Update)
	router.DELETE("/orders/:id", orderController.Delete)
	router.POST("/orders", orderController.Create)
	router.PUT("/orders/:id/pickup", orderController.SetPickedUp)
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

func accessLogWithoutQuery(p gin.LogFormatterParams) string {
	path, _, _ := strings.Cut(p.Path, "?")
	return fmt.Sprintf("[GIN] %s | %3d | %13v | %15s | %-7s %s\n",
		p.TimeStamp.Format(time.RFC3339), p.StatusCode, p.Latency, p.ClientIP, p.Method, path)
}
