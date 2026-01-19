package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
	"github.com/vijay/go-addressbook-api/internal/config"
	"github.com/vijay/go-addressbook-api/internal/handlers"
	"github.com/vijay/go-addressbook-api/internal/middleware"
	"github.com/vijay/go-addressbook-api/internal/repository"
	"github.com/vijay/go-addressbook-api/internal/service"

	_ "github.com/vijay/go-addressbook-api/docs"
)

// @title           User Address Directory API
// @version         1.0
// @description     A Go microservice for managing user address directory with full CRUD operations and search functionality.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.email  support@example.com

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize dependencies
	repo := repository.NewInMemoryAddressRepository()
	svc := service.NewAddressService(repo)
	addressHandler := handlers.NewAddressHandler(svc)
	healthHandler := handlers.NewHealthHandler()

	// Create router
	router := setupRouter(addressHandler, healthHandler)

	// Apply middleware
	handler := middleware.Logger(
		middleware.Recovery(
			middleware.CORS(
				middleware.ContentType(router),
			),
		),
	)

	// Create server
	server := &http.Server{
		Addr:         cfg.Address(),
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Printf("Starting server on %s", cfg.Address())
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed to start: %v", err)
		}
	}()

	// Wait for interrupt signal
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with 30 second timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exited gracefully")
}

// setupRouter creates and configures the router
func setupRouter(addressHandler *handlers.AddressHandler, healthHandler *handlers.HealthHandler) *mux.Router {
	router := mux.NewRouter()

	// Swagger UI endpoint
	router.PathPrefix("/swagger/").Handler(httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
		httpSwagger.DeepLinking(true),
		httpSwagger.DocExpansion("none"),
		httpSwagger.DomID("swagger-ui"),
	))

	// Health check endpoints
	router.HandleFunc("/actuator/health", healthHandler.Health).Methods("GET")
	router.HandleFunc("/actuator/info", healthHandler.Info).Methods("GET")

	// Address API endpoints
	api := router.PathPrefix("/api/addresses").Subrouter()

	// Search endpoints (must be registered before {id} to avoid conflicts)
	api.HandleFunc("/search", addressHandler.Search).Methods("GET")
	api.HandleFunc("/search/name", addressHandler.SearchByName).Methods("GET")
	api.HandleFunc("/search/city", addressHandler.SearchByCity).Methods("GET")

	// CRUD endpoints
	api.HandleFunc("", addressHandler.Create).Methods("POST")
	api.HandleFunc("", addressHandler.GetAll).Methods("GET")
	api.HandleFunc("/{id:[0-9]+}", addressHandler.GetByID).Methods("GET")
	api.HandleFunc("/{id:[0-9]+}", addressHandler.Update).Methods("PUT")
	api.HandleFunc("/{id:[0-9]+}", addressHandler.Delete).Methods("DELETE")

	return router
}
