package routes

import (
	"jasaapp/config"
	"jasaapp/controllers"
	"jasaapp/middleware"
	"jasaapp/models"
	"jasaapp/repository"
	"jasaapp/services"
	"log"
	"strings"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(db *gorm.DB) *gin.Engine {
	r := gin.Default()

	// Alamat IP dari X-Forwarded-For hanya dipercaya bila datang dari proxy ini, supaya batas login tidak bisa diakali
	proxies := strings.Split(config.GetEnv("TRUSTED_PROXIES", "127.0.0.1,::1"), ",")
	if err := r.SetTrustedProxies(proxies); err != nil {
		log.Fatal("TRUSTED_PROXIES tidak valid: ", err)
	}

	// CORS middleware sederhana
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		c.Next()
	})

	// Inisiasi repository
	userRepo := repository.NewUserRepository(db)
	serviceRepo := repository.NewServiceRepository(db)
	bookingRepo := repository.NewBookingRepository(db)

	// Inisiasi service
	userSvc := services.NewUserService(userRepo)
	serviceSvc := services.NewServiceService(serviceRepo)
	bookingSvc := services.NewBookingService(bookingRepo, serviceRepo)

	// Inisiasi controller
	authCtrl := controllers.NewAuthController(userSvc)
	userCtrl := controllers.NewUserController(userSvc)
	serviceCtrl := controllers.NewServiceController(serviceSvc)
	bookingCtrl := controllers.NewBookingController(bookingSvc)
	reviewCtrl := controllers.NewReviewController(db)
	paymentCtrl := controllers.NewPaymentController(db)

	api := r.Group("/api/v1")

	// === Auth Routes (public) ===
	auth := api.Group("/auth")
	{
		auth.POST("/register", authCtrl.Register)
		auth.POST("/login", authCtrl.Login)
	}

	// === Service Routes ===
	// Public: GET
	api.GET("/services", serviceCtrl.GetAll)
	api.GET("/services/:id", serviceCtrl.GetByID)
	api.GET("/services/:id/reviews", reviewCtrl.GetByService)
	api.GET("/services/:id/slots", bookingCtrl.GetSlots)

	// Protected: POST, PUT, DELETE
	servicesProtected := api.Group("/services")
	servicesProtected.Use(middleware.AuthMiddleware())
	{
		servicesProtected.POST("", middleware.RequireRole(string(models.RoleProvider)), serviceCtrl.Create)
		servicesProtected.PUT("/:id", serviceCtrl.Update)
		servicesProtected.DELETE("/:id", serviceCtrl.Delete)
	}

	// === User Routes (protected) ===
	user := api.Group("/user")
	user.Use(middleware.AuthMiddleware())
	{
		user.GET("/profile", userCtrl.GetProfile)
		user.GET("/services", serviceCtrl.GetMine)
	}

	// === Booking Routes (protected) ===
	booking := api.Group("/booking")
	booking.Use(middleware.AuthMiddleware())
	{
		booking.POST("", bookingCtrl.Create)
		booking.GET("", bookingCtrl.GetMyBookings)
		booking.GET("/incoming", bookingCtrl.GetIncoming)
		booking.PUT("/:id/status", bookingCtrl.UpdateStatus)
		booking.PUT("/:id/duration", bookingCtrl.UpdateDuration)
	}

	// === Review Routes (protected: POST) ===
	reviews := api.Group("/reviews")
	reviews.Use(middleware.AuthMiddleware())
	{
		reviews.POST("", reviewCtrl.Create)
	}

	// === Payment Routes (protected) ===
	payments := api.Group("/payments")
	payments.Use(middleware.AuthMiddleware())
	{
		payments.POST("", paymentCtrl.Create)
		payments.GET("", paymentCtrl.GetMyPayments)
		payments.PUT("/:id/status", paymentCtrl.UpdateStatus)
	}

	return r
}
