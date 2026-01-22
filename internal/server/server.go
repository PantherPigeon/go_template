package server

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"

	"go-rest-api/internal/config"
	"go-rest-api/internal/middleware"
	"go-rest-api/pkg/logger"

	"go-rest-api/internal/handler"
	"go-rest-api/internal/service"
	"go-rest-api/internal/store/postgres"
)

// Server encapsulates HTTP server and routing configuration
type Server struct {
	router      *chi.Mux
	config      *config.Config
	logger      *logger.Logger
	dbPool      *pgxpool.Pool
	userHandler *handler.UserHandler
}

// New creates a new Server with all routes configured
func New(cfg *config.Config, log *logger.Logger, dbPool *pgxpool.Pool) *Server {

	// Initialize stores
	userStore := postgres.NewUserStore(dbPool)

	// Initialize services
	userService := service.NewUserService(userStore)

	//Handlers
	userHandler := handler.NewUserHandler(userService, log)

	r := chi.NewRouter()

	// Global middleware
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger(log))
	r.Use(middleware.Recovery(log))
	r.Use(chimiddleware.Compress(5))

	// Health check endpoint
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})

	// API routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Route("/users", func(r chi.Router) {
			r.Post("/", userHandler.CreateUser)
			r.Get("/", userHandler.ListUsers)
			r.Get("/{id}", userHandler.GetUser)
			r.Put("/{id}", userHandler.UpdateUser)
			r.Delete("/{id}", userHandler.DeleteUser)
		})
	})

	return &Server{
		router:      r,
		config:      cfg,
		logger:      log,
		userHandler: userHandler,
	}
}

// Start starts the HTTP server and handles graceful shutdown
func (s *Server) Start(ctx context.Context) error {
	// Setup HTTP server
	addr := fmt.Sprintf("%s:%s", s.config.Server.Host, s.config.Server.Port)
	srv := &http.Server{
		Addr:         addr,
		Handler:      s.router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	serverErrors := make(chan error, 1)
	go func() {
		s.logger.Info("starting server", "address", addr)
		serverErrors <- srv.ListenAndServe()
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErrors:
		return fmt.Errorf("server error: %w", err)
	case sig := <-quit:
		s.logger.Info("shutting down server", "signal", sig.String())

		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			srv.Close()
			return fmt.Errorf("server shutdown error: %w", err)
		}

		s.logger.Info("server stopped gracefully")
	}

	return nil
}
