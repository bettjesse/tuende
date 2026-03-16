package api

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/jessebett/tuende/internal/service"
)

type Router struct {
	authService    *service.AuthService
	eventService   *service.EventService
	hangoutService *service.HangoutService
	rsvpService    *service.RSVPService
	paymentService *service.PaymentService
}

func NewRouter(
	authService *service.AuthService,
	eventService *service.EventService,
	hangoutService *service.HangoutService,
	rsvpService *service.RSVPService,
	paymentService *service.PaymentService,
) *Router {
	return &Router{
		authService:    authService,
		eventService:   eventService,
		hangoutService: hangoutService,
		rsvpService:    rsvpService,
		paymentService: paymentService,
	}
}

func (r *Router) Setup() *gin.Engine {
	router := gin.Default()

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:3000", "https://tuende.app"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	router.Use(cors.New(config))

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "tuende-api"})
	})

	// API v1
	api := router.Group("/api")
	{
		// Auth (public - no token needed)
		auth := api.Group("/auth")
		{
			auth.POST("/register", r.register)
			auth.POST("/login", r.login)
		}

		// Events (public - browsing doesn't need auth)
		events := api.Group("/events")
		{
			events.GET("", r.listEvents)
			events.GET("/featured", r.getFeaturedEvents)
			events.GET("/weekend", r.getWeekendEvents)
			events.GET("/:id", r.getEvent)
		}

		// Hangouts (public - viewing doesn't need auth, acting does)
		hangoutsPublic := api.Group("/hangouts")
		{
			hangoutsPublic.GET("/join/:code", r.getHangoutByCode)
			hangoutsPublic.GET("/:id", r.getHangoutByID)
			hangoutsPublic.GET("/:id/rsvps", r.getHangoutRSVPs)
		}

		// --- Protected routes (require JWT) ---
		protected := api.Group("")
		protected.Use(AuthMiddleware(r.authService))
		{
			// User profile
			protected.GET("/users/me", r.getMe)
			protected.PUT("/users/me", r.updateMe)

			// Event management (create/edit/delete)
			protected.POST("/events", r.createEvent)
			protected.PUT("/events/:id", r.updateEvent)
			protected.DELETE("/events/:id", r.deleteEvent)

			// Hangouts (actions - create, update, delete, RSVP)
			hangouts := protected.Group("/hangouts")
			{
				hangouts.POST("", r.createHangout)
				hangouts.POST("/from-event", r.createHangoutFromEvent)
				hangouts.GET("/mine", r.getMyHangouts)
				hangouts.PUT("/:id", r.updateHangout)
				hangouts.DELETE("/:id", r.deleteHangout)
				hangouts.POST("/:id/rsvp", r.createRSVP)
			}

			// RSVPs
			rsvps := protected.Group("/rsvps")
			{
				rsvps.DELETE("/:id", r.cancelRSVP)
			}

			// Payments
			payments := protected.Group("/payments")
			{
				payments.POST("/initiate", r.initiatePayment)
				payments.GET("/:id/status", r.getPaymentStatus)
			}
		}

		// M-Pesa callback (public - called by Safaricom servers)
		api.POST("/payments/callback", r.mpesaCallback)
	}

	return router
}
