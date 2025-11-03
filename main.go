package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Twin-Byte-Solution/employeelist-backend/internal/config"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/database"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/handlers"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/repositories"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/routes"
	"github.com/Twin-Byte-Solution/employeelist-backend/internal/services"
	"github.com/Twin-Byte-Solution/employeelist-backend/pkg/email"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Initialize database
	if err := database.InitDB(cfg); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}

	// Initialize repositories
	userRepo := repositories.NewUserRepository(database.DB)
	departmentRepo := repositories.NewDepartmentRepository(database.DB)
	tokenRepo := repositories.NewPasswordResetTokenRepository(database.DB)

	// Initialize email service
	emailService := email.NewEmailServiceFromEnv()
	log.Printf("[STARTUP] Email service initialized - Provider: %s, From: %s", cfg.EmailProvider, cfg.EmailFrom)

	// Initialize services
	authService := services.NewAuthService(userRepo, cfg)
	userService := services.NewUserService(userRepo, tokenRepo, emailService, cfg)
	departmentService := services.NewDepartmentService(departmentRepo)

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(authService, userService)
	userHandler := handlers.NewUserHandler(userService)
	departmentHandler := handlers.NewDepartmentHandler(departmentService)

    // Setup routes with swagger integration
    router := routes.SetupRoutes(authHandler, userHandler, departmentHandler, userRepo, cfg)

	// Create HTTP server
	server := &http.Server{
		Addr:    fmt.Sprintf(":%s", cfg.ServerPort),
		Handler: router,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on port %s", cfg.ServerPort)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// Give outstanding requests a deadline for completion
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("Server exited")
}