package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lucaaramos/boilerplate/backend/internal/core/auth"
	"github.com/lucaaramos/boilerplate/backend/internal/core/users"
	"github.com/lucaaramos/boilerplate/backend/internal/platform/billing"
	"github.com/lucaaramos/boilerplate/backend/internal/platform/config"
	"github.com/lucaaramos/boilerplate/backend/internal/platform/database"
	"github.com/lucaaramos/boilerplate/backend/internal/platform/logger"
	"github.com/lucaaramos/boilerplate/backend/internal/platform/middleware"
	"github.com/lucaaramos/boilerplate/backend/internal/platform/push"
	"github.com/lucaaramos/boilerplate/backend/internal/platform/response"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintf(os.Stderr, "configuration error: %v\n", err)
		os.Exit(1)
	}

	log := logger.New(cfg.Env)
	slog.SetDefault(log)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to connect to database", slog.Any("error", err))
		os.Exit(1)
	}
	defer pool.Close()

	// Dependency injection: Auth module
	authRepo := auth.NewPostgresRepository(pool)
	authService := auth.NewService(authRepo, cfg.JWTAccessSecret, cfg.JWTRefreshSecret)
	authHandler := auth.NewHandler(authService, log)

	// Dependency injection: Users & Device Tokens module
	usersRepo := users.NewPostgresRepository(pool)
	usersService := users.NewService(usersRepo)
	usersHandler := users.NewHandler(usersService, log)

	// Dependency injection: Billing (RevenueCat webhooks)
	billingRepo := billing.NewPostgresRepository(pool)
	billingService := billing.NewService(billingRepo, cfg.RevenueCatWebhookSecret, log)
	billingHandler := billing.NewHandler(billingService, log)

	// Dependency injection: Expo Push Notifications client (ready for niche modules)
	pushClient := push.NewExpoClient(usersRepo, log)
	_ = pushClient

	authMiddleware := middleware.AuthJWT(cfg.JWTAccessSecret)

	// HTTP Router (Go 1.22+ enhanced net/http ServeMux)
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		pingCtx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := pool.Ping(pingCtx); err != nil {
			log.Error("healthcheck database ping failed", slog.Any("error", err))
			response.Error(w, http.StatusServiceUnavailable, "DATABASE_UNAVAILABLE", "database connection check failed")
			return
		}

		response.JSON(w, http.StatusOK, map[string]string{
			"status":   "ok",
			"database": "up",
		})
	})

	mux.HandleFunc("POST /api/v1/auth/register", authHandler.Register)
	mux.HandleFunc("POST /api/v1/auth/login", authHandler.Login)
	mux.HandleFunc("POST /api/v1/auth/refresh", authHandler.Refresh)
	mux.Handle("GET /api/v1/users/me", authMiddleware(http.HandlerFunc(authHandler.Me)))
	mux.Handle("POST /api/v1/users/device-token", authMiddleware(http.HandlerFunc(usersHandler.RegisterDeviceToken)))
	mux.Handle("DELETE /api/v1/users/device-token", authMiddleware(http.HandlerFunc(usersHandler.DeleteDeviceToken)))
	mux.HandleFunc("POST /api/v1/webhooks/revenuecat", billingHandler.HandleRevenueCatWebhook)

	// Global middleware chain: Recovery -> CORS -> Router
	var handler http.Handler = mux
	handler = middleware.CORS()(handler)
	handler = middleware.Recovery(log)(handler)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Info("api server starting",
			slog.String("addr", server.Addr),
			slog.String("env", cfg.Env),
		)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
		close(serverErr)
	}()

	select {
	case err := <-serverErr:
		if err != nil {
			log.Error("http server error", slog.Any("error", err))
			os.Exit(1)
		}
	case <-ctx.Done():
		log.Info("shutdown signal received, draining connections")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			log.Error("graceful shutdown failed", slog.Any("error", err))
			os.Exit(1)
		}
		log.Info("api server stopped cleanly")
	}
}
