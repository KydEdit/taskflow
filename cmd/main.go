package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"task-manager-api/internal/config"
	"task-manager-api/internal/database"
	"task-manager-api/internal/handler"
	"task-manager-api/internal/models"
	"task-manager-api/internal/repository"
	"task-manager-api/internal/service"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("config error: %v", err)
	}

	ctx := context.Background()
	conn, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}
	defer conn.Close()

	if err = conn.Ping(ctx); err != nil {
		log.Fatalf("database ping failed: %v", err)
	}
	if cfg.AutoMigrate {
		if err := database.Migrate(ctx, conn, "migrations"); err != nil {
			log.Fatalf("database migration failed: %v", err)
		}
	}

	authService := service.NewAuthService(cfg.JWTSecret)
	userRepo := repository.NewUserRepository(conn)
	companyRepo := repository.NewCompanyRepository(conn)
	taskRepo := repository.NewTaskRepository(conn)

	userService := service.NewUserService(userRepo, companyRepo)
	taskService := service.NewTaskUserService(taskRepo, userRepo)
	adminService := service.NewAdminService(userRepo, companyRepo, taskRepo)
	if err := adminService.Bootstrap(ctx, cfg.BootstrapCompanyName, cfg.BootstrapAdminEmail, cfg.BootstrapAdminPassword); err != nil {
		log.Fatalf("bootstrap admin failed: %v", err)
	}

	userHandler := handler.NewUserHandler(userService, authService)
	taskHandler := handler.NewTaskHandler(taskService)
	adminHandler := handler.NewAdminHandler(adminService)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handler.HealthHandler)
	mux.HandleFunc("POST /users/register", withTimeout(5*time.Second, userHandler.RegisterUser))
	mux.HandleFunc("POST /users/login", withTimeout(5*time.Second, userHandler.LoginUser))
	mux.HandleFunc("GET /users/me", protected(authService, withTimeout(3*time.Second, userHandler.GetMe)))
	mux.HandleFunc("GET /users", protected(authService, withTimeout(3*time.Second, userHandler.ListUsers)))

	mux.HandleFunc("POST /tasks", protected(authService, withTimeout(3*time.Second, taskHandler.CreateTask)))
	mux.HandleFunc("GET /tasks", protected(authService, withTimeout(3*time.Second, taskHandler.GetTask)))
	mux.HandleFunc("GET /tasks/{id}", protected(authService, withTimeout(3*time.Second, taskHandler.GetTask)))
	mux.HandleFunc("PUT /tasks/{id}", protected(authService, withTimeout(3*time.Second, taskHandler.EditTask)))
	mux.HandleFunc("DELETE /tasks/{id}", protected(authService, withTimeout(3*time.Second, taskHandler.DeleteTask)))

	adminOnly := func(next http.HandlerFunc) http.HandlerFunc {
		return protected(authService, handler.RequireRole(models.RoleAdmin, withTimeout(5*time.Second, next)))
	}
	mux.HandleFunc("POST /admin/users", adminOnly(adminHandler.CreateUser))
	mux.HandleFunc("PATCH /admin/users/{id}/role", adminOnly(adminHandler.UpdateRole))
	mux.HandleFunc("DELETE /admin/users/{id}", adminOnly(adminHandler.DeleteUser))
	mux.HandleFunc("GET /admin/stats", adminOnly(adminHandler.Stats))
	mux.HandleFunc("/", handler.SPAHandler(cfg.StaticDir))

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler.CORSMiddleware(cfg.AllowedOrigins, mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	go func() {
		log.Printf("server listening on :%s", cfg.Port)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server failed: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("graceful shutdown failed: %v", err)
	}
}

func protected(auth handler.AuthService, next http.HandlerFunc) http.HandlerFunc {
	return handler.AuthMiddleware(auth, next)
}

func withTimeout(timeout time.Duration, next http.HandlerFunc) http.HandlerFunc {
	return handler.TimeoutMiddleware(timeout, next)
}
