package main

import (
	"log"

	"github.com/jessebett/tuende/internal/api"
	"github.com/jessebett/tuende/internal/config"
	"github.com/jessebett/tuende/internal/database"
	"github.com/jessebett/tuende/internal/repository"
	"github.com/jessebett/tuende/internal/service"
	"github.com/jessebett/tuende/pkg/mpesa"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Connect to database
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Run migrations
	if err := database.Migrate(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	// Create indexes
	if err := database.CreateIndexes(db); err != nil {
		log.Fatalf("Failed to create indexes: %v", err)
	}

	// Initialize repositories
	userRepo := repository.NewUserRepository(db)
	eventRepo := repository.NewEventRepository(db)
	hangoutRepo := repository.NewHangoutRepository(db)
	rsvpRepo := repository.NewRSVPRepository(db)
	paymentRepo := repository.NewPaymentRepository(db)

	// Initialize M-Pesa client (only if credentials are set)
	var mpesaClient *mpesa.Client
	if cfg.MpesaConsumerKey != "" {
		mpesaClient = mpesa.NewClient(
			cfg.MpesaConsumerKey,
			cfg.MpesaConsumerSecret,
			cfg.MpesaShortcode,
			cfg.MpesaPasskey,
			cfg.MpesaCallbackURL,
			cfg.MpesaEnvironment,
		)
		log.Println(" M-Pesa client initialized")
	} else {
		log.Println("⚠️  M-Pesa credentials not set, payments will be simulated")
	}

	// Initialize services
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	eventService := service.NewEventService(eventRepo)
	hangoutService := service.NewHangoutService(hangoutRepo, eventRepo, rsvpRepo)
	rsvpService := service.NewRSVPService(rsvpRepo, hangoutRepo)
	paymentService := service.NewPaymentService(paymentRepo, rsvpRepo, hangoutRepo, mpesaClient)

	// Setup router
	router := api.NewRouter(authService, eventService, hangoutService, rsvpService, paymentService)
	r := router.Setup()

	// Start server
	log.Printf(" Tuende API starting on port %s", cfg.ServerPort)
	log.Printf(" Health check: http://localhost:%s/health", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
