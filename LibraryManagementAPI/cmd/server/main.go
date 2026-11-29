package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/joho/godotenv"

	"library-management-api/internal/config"
	"library-management-api/internal/handlers"
	"library-management-api/internal/repository"
	"library-management-api/internal/router"
	"library-management-api/internal/services"
	"library-management-api/internal/storage"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println(".env file not found, using system environment variables")
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Configuration error: %v", err)
	}

	dbURL := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:   net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:   "/" + cfg.DBName,
	}

	query := url.Values{}
	query.Set("sslmode", cfg.DBSSLMode)
	dbURL.RawQuery = query.Encode()

	ctx := context.Background()

	postgresDB, err := storage.NewPostgres(ctx, dbURL.String())
	if err != nil {
		log.Fatalf("Database connection error: %v", err)
	}
	defer postgresDB.Close()

	log.Println("Подключение к PostgreSQL успешно")

	// Repositories
	bookRepo := repository.NewBookRepository(postgresDB)
	readerRepo := repository.NewReaderRepository(postgresDB)
	loanRepo := repository.NewLoanRepository(postgresDB)
	userRepo := repository.NewUserRepository(postgresDB)

	// Services
	bookService := services.NewPostgresBookService(bookRepo)
	readerService := services.NewPostgresReaderService(readerRepo)
	loanService := services.NewPostgresLoanService(loanRepo)
	authService := services.NewAuthService(
		userRepo,
		cfg.JWTSecret,
		cfg.JWTExpiry,
	)

	// Handlers
	h := handlers.New(
		bookService,
		readerService,
		loanService,
		postgresDB,
	)

	authHandler := handlers.NewAuthHandler(authService)

	// Router
	serverHandler := router.New(
		h,
		authHandler,
		cfg.JWTSecret,
	)

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%s", cfg.ServerPort),
		Handler:           serverHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf(
		"Library Management API запущен: http://localhost:%s",
		cfg.ServerPort,
	)

	if err := srv.ListenAndServe(); err != nil &&
		err != http.ErrServerClosed {
		log.Fatalf("Server error: %v", err)
	}
}
