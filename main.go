package main

import (
	"log"

	"rajaswa/iti-doors/config"
	"rajaswa/iti-doors/database"
	_ "rajaswa/iti-doors/docs"
	"rajaswa/iti-doors/handlers"
	"rajaswa/iti-doors/repository"
	"rajaswa/iti-doors/services"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title ITI Doorz API
// @version 1.0
// @description Room Booking Management System API
// @host localhost:8080
// @basePath /api
// @schemes http
// @securityDefinitions.apikey BearerAuth
// @type apiKey
// @in header
// @name Authorization
// @description Type 'Bearer TOKEN' to authorize

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Could not load config: %v", err)
	}

	// Initialize database
	db, err := database.InitDatabase(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.CloseDatabase(db)
	// Initialize repositories
	handlers.SetRepositories(
		repository.NewUserRepository(db),
		repository.NewRoomRepository(db),
		repository.NewBookingRepository(db),
	)

	router := gin.Default()

	// Swagger documentation
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Enable CORS for frontend
	router.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, PATCH, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// Auth routes
	router.POST("/api/auth/login", handlers.Login)
	router.POST("/api/auth/register", handlers.Register)
	router.POST("/api/auth/logout", services.AuthMiddleware(), handlers.Logout)

	// User routes
	router.GET("/api/users", handlers.GetAllUsers)
	router.GET("/api/users/:id", handlers.GetUserByID)
	router.POST("/api/users", services.AuthMiddleware(), handlers.CreateUser)
	router.PUT("/api/users/:id", services.AuthMiddleware(), handlers.UpdateUser)
	router.DELETE("/api/users/:id", services.AdminMiddleware(), handlers.DeleteUser)

	// Room routes
	router.GET("/api/rooms", handlers.GetAllRooms)
	router.GET("/api/rooms/:id", handlers.GetRoomByID)
	router.POST("/api/rooms", services.AdminMiddleware(), handlers.CreateRoom)
	router.PUT("/api/rooms/:id", services.AdminMiddleware(), handlers.UpdateRoom)
	router.DELETE("/api/rooms/:id", services.AdminMiddleware(), handlers.DeleteRoom)

	// Booking routes
	router.GET("/api/bookings", services.AuthMiddleware(), handlers.GetAllBookings)
	router.GET("/api/bookings/:id", services.AuthMiddleware(), handlers.GetBookingByID)
	router.POST("/api/bookings", services.AuthMiddleware(), handlers.CreateBooking)
	router.PUT("/api/bookings/:id", services.AuthMiddleware(), handlers.UpdateBooking)
	router.PATCH("/api/bookings/:id/approve", services.AuthMiddleware(), handlers.ApproveBooking)
	router.PATCH("/api/bookings/:id/reject", services.AuthMiddleware(), handlers.RejectBooking)
	router.DELETE("/api/bookings/:id", services.AuthMiddleware(), handlers.DeleteBooking)

	// Report routes
	router.GET("/api/reports/monthly", services.AdminMiddleware(), handlers.GenerateMonthlyReport)
	router.GET("/api/reports/monthly/export/json", services.AdminMiddleware(), handlers.ExportMonthlyReportJSON)
	router.GET("/api/reports/monthly/export/csv", services.AdminMiddleware(), handlers.ExportMonthlyReportCSV)

	// Dashboard routes
	router.GET("/api/dashboard", services.AdminMiddleware(), handlers.GetDashboardData)

	router.Run(cfg.URL)
}