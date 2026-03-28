package main

import (
	"log"
	"net/http"
	"os"
	"teftisistanMasterAPI/db"
	"teftisistanMasterAPI/handlers"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env only if it exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables.")
	}

	// Initialize database
	db.InitDB()

	r := gin.Default()

	// Load HTML templates
	r.LoadHTMLGlob("templates/*")

	// API Routes
	api := r.Group("/api")
	{
		api.GET("/tenant-discovery", handlers.TenantDiscoveryHandler)
	}

	// Dashboard Authentication Middleware
	adminUser := os.Getenv("ADMIN_USER")
	adminPass := os.Getenv("ADMIN_PASS")
	if adminUser == "" || adminPass == "" {
		log.Fatal("ADMIN_USER and ADMIN_PASS environment variables must be set for Dashboard.")
	}

	adminAuth := gin.BasicAuth(gin.Accounts{
		adminUser: adminPass,
	})

	// Dashboard Routes
	admin := r.Group("/admin", adminAuth)
	{
		admin.GET("/", handlers.DashboardIndex)
		admin.POST("/add", handlers.DashboardAddTenant)
		admin.POST("/delete/:id", handlers.DashboardDeleteTenant)
	}

	// Redirect root to admin
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/admin/")
	})

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "4336" // From the user prompt
	}

	log.Printf("Starting server on port %s", port)
	r.Run("0.0.0.0:" + port)
}
