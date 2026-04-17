package main

import (
	"log"
	"os"

	"go-rbac-api/config"
	"go-rbac-api/handlers"
	"go-rbac-api/middleware"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	// Initialize Database
	config.InitDB()

	// Initialize Casbin
	config.InitCasbin()

	r := gin.Default()

	// Public routes
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	// Protected routes
	auth := r.Group("/")
	auth.Use(middleware.AuthMiddleware())
	{
		// Policy Management (Admin only recommended in production)
		// For this project, we'll allow authenticated users to manage policies for demo
		auth.POST("/policies", handlers.AddPolicy)
		auth.POST("/roles/assign", handlers.AssignRole)
		auth.GET("/matrix", handlers.GetPermissionMatrix)

		// Document Management with RBAC
		// "data1" is a generic resource name for documents in this demo
		docs := auth.Group("/documents")
		{
			docs.GET("", middleware.Authorize("doc", "read"), handlers.GetDocuments)
			docs.POST("", middleware.Authorize("doc", "write"), handlers.CreateDocument)
			docs.DELETE("/:id", middleware.Authorize("doc", "delete"), handlers.DeleteDocument)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	r.Run(":" + port)
}
