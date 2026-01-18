package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"todo-backend/internal/config"
	"todo-backend/internal/database"
	"todo-backend/internal/handlers"
	"todo-backend/internal/logger"
	"todo-backend/internal/middleware"
	"todo-backend/internal/repository"
	"todo-backend/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Initialize logger with timestamped file
	appLogger, err := logger.Initialize()
	if err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}
	defer appLogger.Close()

	appLogger.Info("Starting ToDo Backend API Server")

	// Connect to database
	db, err := database.Connect(
		cfg.DBHost,
		cfg.DBPort,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBSSLMode,
	)
	if err != nil {
		appLogger.Error("Failed to connect to database: " + err.Error())
		log.Fatal("Failed to connect to database:", err)
	}
	defer database.Close()

	appLogger.Info("Database connection established")

	// Run migrations
	if err := runMigrations(db); err != nil {
		appLogger.Error("Failed to run migrations: " + err.Error())
		log.Fatal("Failed to run migrations:", err)
	}
	appLogger.Info("Database migrations completed")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	taskRepo := repository.NewTaskRepository(db)

	// Initialize services
	authService := services.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpirationHours)
	taskService := services.NewTaskService(taskRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService)
	taskHandler := handlers.NewTaskHandler(taskService)
	healthHandler := handlers.NewHealthHandler()

	// Set up router
	router := gin.Default()

	// Apply logging middleware to all routes
	router.Use(middleware.LoggingMiddleware())

	// Public routes
	router.GET("/health", healthHandler.HealthCheck)
	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "ToDo Backend API"})
	})

	// Auth routes (no authentication required)
	authRoutes := router.Group("/api/auth")
	{
		authRoutes.POST("/register", authHandler.Register)
		authRoutes.POST("/login", authHandler.Login)
	}

	// Protected routes (require authentication)
	apiRoutes := router.Group("/api")
	apiRoutes.Use(middleware.AuthMiddleware(cfg.JWTSecret))
	{
		// Task routes
		tasks := apiRoutes.Group("/tasks")
		{
			tasks.POST("", taskHandler.CreateTask)
			tasks.GET("/:id", taskHandler.GetTask)
			tasks.PUT("/:id", taskHandler.UpdateTask)
			tasks.DELETE("/:id", taskHandler.DeleteTask)
		}
	}

	// Create HTTP server with graceful shutdown
	srv := &http.Server{
		Addr:    ":" + cfg.ServerPort,
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		appLogger.Info("Server starting on port " + cfg.ServerPort)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			appLogger.Error("Failed to start server: " + err.Error())
			log.Fatal("Failed to start server:", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		appLogger.Error("Server forced to shutdown: " + err.Error())
		log.Fatal("Server forced to shutdown:", err)
	}

	appLogger.Info("Server exited")
}

// runMigrations executes SQL migration files
func runMigrations(db *sql.DB) error {
	// Read migration file
	migrationSQL, err := os.ReadFile("internal/database/migrations/001_create_tables.sql")
	if err != nil {
		return err
	}

	// Execute migration
	_, err = db.Exec(string(migrationSQL))
	return err
}
