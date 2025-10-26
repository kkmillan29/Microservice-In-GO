package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"google.golang.org/grpc"

	"github.com/sensor-microservices/microservice-b/internal/config"
	"github.com/sensor-microservices/microservice-b/internal/delivery/grpc/pb"
	httpDelivery "github.com/sensor-microservices/microservice-b/internal/delivery/http"
	grpcServer "github.com/sensor-microservices/microservice-b/internal/delivery/grpc"
	"github.com/sensor-microservices/microservice-b/internal/repository/mysql"
	"github.com/sensor-microservices/microservice-b/internal/usecase"
)

func main() {
	// Load configuration
	cfg := config.LoadConfig()

	// Set up logger
	logger := log.New(os.Stdout, "[MICROSERVICE-B] ", log.LstdFlags)
	logger.Println("Starting Microservice B...")

	// Connect to database
	logger.Println("Connecting to database...")
	db, err := connectToDatabase(cfg)
	if err != nil {
		logger.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()
	logger.Println("Database connection established")

	// Initialize repositories
	sensorRepo := mysql.NewMySQLSensorRepository(db)
	userRepo := mysql.NewMySQLUserRepository(db)

	// Initialize use cases
	sensorUseCase := usecase.NewSensorDataUseCase(sensorRepo)
	authUseCase := usecase.NewAuthUseCase(userRepo, cfg.JWTSecret, cfg.TokenExpiry)

	// Start gRPC server in a goroutine
	go startGRPCServer(cfg, sensorUseCase, logger)

	// Start HTTP server
	startHTTPServer(cfg, sensorUseCase, authUseCase, logger)
}

func connectToDatabase(cfg *config.Config) (*sql.DB, error) {
	// Create a connection pool
	db, err := sql.Open("mysql", cfg.GetDSN())
	if err != nil {
		return nil, err
	}

	// Set connection pool parameters
	db.SetMaxOpenConns(cfg.MaxConnections)
	db.SetMaxIdleConns(cfg.MaxConnections / 2)
	db.SetConnMaxLifetime(time.Hour)

	// Verify connection
	err = db.Ping()
	if err != nil {
		return nil, err
	}

	return db, nil
}

func startGRPCServer(cfg *config.Config, sensorUseCase *usecase.SensorDataUseCase, logger *log.Logger) {
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", cfg.GRPCPort))
	if err != nil {
		logger.Fatalf("Failed to listen for gRPC: %v", err)
	}

	grpcServer := grpc.NewServer()
	sensorServer := grpcServer.NewSensorServer(sensorUseCase)
	pb.RegisterSensorServiceServer(grpcServer, sensorServer)

	logger.Printf("gRPC server starting on port %s", cfg.GRPCPort)
	if err := grpcServer.Serve(lis); err != nil {
		logger.Fatalf("Failed to serve gRPC: %v", err)
	}
}

func startHTTPServer(cfg *config.Config, sensorUseCase *usecase.SensorDataUseCase, authUseCase *usecase.AuthUseCase, logger *log.Logger) {
	// Create Echo instance
	e := echo.New()

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Create auth middleware
	authMiddleware := httpDelivery.NewAuthMiddleware(authUseCase)

	// Initialize HTTP handler
	httpHandler := httpDelivery.NewHandler(sensorUseCase, authUseCase, authMiddleware)
	httpHandler.RegisterRoutes(e)

	// Start server in a goroutine
	go func() {
		address := fmt.Sprintf(":%s", cfg.ServerPort)
		logger.Printf("HTTP server starting on port %s", cfg.ServerPort)
		if err := e.Start(address); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start HTTP server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shut down the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		logger.Fatalf("Server shutdown failed: %v", err)
	}
	logger.Println("Server gracefully stopped")
}