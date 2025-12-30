package main

import (
	"log"
	"time" // <--- ADDED THIS

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"

	"github.com/shamodhas/flashmart-pro/internal/handler"
	"github.com/shamodhas/flashmart-pro/internal/middleware"
	"github.com/shamodhas/flashmart-pro/internal/repository"
	"github.com/shamodhas/flashmart-pro/internal/service"
	"github.com/shamodhas/flashmart-pro/pkg/database"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	// 1. Load Config
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️  No .env file found")
	}

	// 2. Connect DB
	db := database.Connect()

	// 3. Initialize Layers
	userRepo := repository.NewUserRepository(db)
	prodRepo := repository.NewProductRepository(db)

	authService := service.NewAuthService(userRepo)
	prodService := service.NewProductService(prodRepo)

	h := handler.NewMasterHandler(authService, prodService)

	// 4. Seed Admin
	hashed, _ := bcrypt.GenerateFromPassword([]byte("1234"), 14)
	userRepo.EnsureAdmin("admin@flashmart.com", string(hashed))

	// 5. Setup Router
	r := gin.Default()

	// 🔴 REMOVED: r.Use(cors.Default())

	// 🟢 ADDED: ROBUST CORS CONFIG
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173"}, // Only allow Frontend
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"}, // <--- CRITICAL for JWT
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Public Routes
	r.POST("/register", h.Register)
	r.POST("/login", h.Login)
	r.GET("/products", h.GetAll)

	protected := r.Group("/")
	protected.Use(middleware.AuthRequired)
	{
		protected.POST("/buy/:id", h.Buy)
	}

	admin := r.Group("/")
	admin.Use(middleware.AuthRequired, middleware.AdminOnly)
	{
		admin.POST("/products", h.Create)
		admin.DELETE("/products/:id", h.Delete)
	}

	log.Println("🚀 Server running on port 8080")
	r.Run(":8080")
}