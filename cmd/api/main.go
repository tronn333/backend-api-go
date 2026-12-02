// Command api is the entrypoint that starts the marketplace REST API server.
package main

import (
	"backend-api-go/internal/handlers"
	"backend-api-go/internal/repositories"
	"backend-api-go/internal/services"
	"backend-api-go/pkg/db"
	"backend-api-go/pkg/middleware"
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// main bootstraps the application: it loads configuration, connects to
// PostgreSQL, runs migrations, wires up the HTTP router, and starts the
// server with graceful shutdown.
func main() {
	// Load .env file (ignore error in production where env vars may be set directly)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	// Connect to PostgreSQL with retries; this is necessary when the DB is still
	// starting during the first docker compose boot sequence.
	database := db.Connect()

	// Run migrations
	if err := db.Migrate(database); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	// ── Repositories ──────────────────────────────────────────
	authRepo := repositories.NewAuthRepo(database)
	userRepo := repositories.NewUserRepo(database)
	productRepo := repositories.NewProductRepo(database)
	purchaseRepo := repositories.NewPurchaseRepo(database)

	// ── Services ──────────────────────────────────────────────
	authService := services.NewAuthService(authRepo)
	userService := services.NewUserService(userRepo)
	productService := services.NewProductService(productRepo)
	purchaseService := services.NewPurchaseService(purchaseRepo, productRepo)

	// ── Handlers ──────────────────────────────────────────────
	authHandler := handlers.NewAuthHandler(authService)
	userHandler := handlers.NewUserHandler(userService)
	productHandler := handlers.NewProductHandler(productService)
	purchaseHandler := handlers.NewPurchaseHandler(purchaseService)

	// ── Router ────────────────────────────────────────────────
	r := gin.Default()

	// Trust only loopback proxies (removes the "trusted all proxies" warning).
	// If you run behind a reverse-proxy (nginx, etc.) add its IP here instead.
	if err := r.SetTrustedProxies([]string{"127.0.0.1", "::1"}); err != nil {
		log.Fatalf("failed to set trusted proxies: %v", err)
	}

	// CORS: allow the React/Vite dev server running on localhost:3000 to call the API.
	r.Use(func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		allowedOrigins := map[string]struct{}{
			"http://localhost:3000": {},
			"http://127.0.0.1:3000": {},
		}

		if _, ok := allowedOrigins[origin]; ok {
			c.Header("Access-Control-Allow-Origin", origin)
			c.Header("Access-Control-Allow-Credentials", "true")
			c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		}

		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	})

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Auth (public)
	auth := r.Group("/auth")
	{
		auth.POST("/register", authHandler.Register)
		auth.POST("/login", authHandler.Login)
	}

	// Products – listing & detail are public; create/update/delete require auth
	r.GET("/products", productHandler.ListProducts)
	r.GET("/products/:id", productHandler.GetProduct)

	// Authenticated routes
	protected := r.Group("/")
	protected.Use(middleware.AuthRequired())
	{
		// User profile
		protected.GET("/users/me", userHandler.GetProfile)
		protected.PATCH("/users/me", userHandler.UpdateProfile)
		protected.DELETE("/users/me", userHandler.DeleteAccount)

		// Products (create / update / delete require login)
		protected.POST("/products", productHandler.CreateProduct)
		protected.PATCH("/products/:id", productHandler.UpdateProduct)
		protected.DELETE("/products/:id", productHandler.DeleteProduct)

		// Purchases / order history
		protected.POST("/purchases", purchaseHandler.CreatePurchase)
		protected.GET("/purchases", purchaseHandler.GetPurchaseHistory)
		protected.GET("/purchases/:id", purchaseHandler.GetPurchase)
		protected.PATCH("/purchases/:id/cancel", purchaseHandler.CancelPurchase)
	}

	// ── Start server ──────────────────────────────────────────
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// Run the server in a goroutine so the main goroutine can wait for
	// shutdown signals below (SIGINT / SIGTERM).
	serverErr := make(chan error, 1)
	go func() {
		log.Printf("Server starting on :%s", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serverErr <- err
		}
	}()

	// Graceful shutdown: block until an error or an interrupt signal.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		log.Fatalf("failed to start server: %v", err)
	case sig := <-quit:
		log.Printf("Received %s, shutting down gracefully...", sig)
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Fatalf("server forced to shutdown: %v", err)
		}
		log.Println("Server exited cleanly")
	}
}
