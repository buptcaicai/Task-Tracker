package routes

import (
	"task-tracker-backend/handlers"
	"task-tracker-backend/middleware"

	"github.com/gin-gonic/gin"
)

func SetupRoutes(r *gin.Engine) {
	// Health check endpoint
	r.GET("/health", handlers.HealthCheck)

	// API v1 group
	v1 := r.Group("/api/v1")
	{
		// Auth routes (no authentication required)
		auth := v1.Group("/auth")
		{
			auth.POST("/register", handlers.Register)
			auth.POST("/login", handlers.Login)
			auth.POST("/refresh", handlers.RefreshToken)
		}

		// Protected routes (authentication required)
		protected := v1.Group("/")
		protected.Use(middleware.AuthMiddleware())
		{
			// User routes
			users := protected.Group("/users")
			users.Use(middleware.RequireRoleMiddleware("admin"))
			{
				users.GET("/", handlers.GetUsers)
				users.GET("/:id", handlers.GetUser)
				users.PUT("/:id", handlers.UpdateUser)
				users.DELETE("/:id", handlers.DeleteUser)
			}

			// Project routes
			projects := protected.Group("/projects")
			projects.Use(middleware.RequireRoleMiddleware("user"))
			{
				projects.GET("/", handlers.GetProjects)
				projects.POST("/", handlers.CreateProject)
				projects.GET("/:id", handlers.GetProject)
				projects.PUT("/:id", handlers.UpdateProject)
				projects.DELETE("/:id", handlers.DeleteProject)
				projects.GET("/:id/tasks", handlers.GetProjectTasks)
			}

			// Task routes
			tasks := protected.Group("/tasks")
			tasks.Use(middleware.RequireRoleMiddleware("user"))
			{
				tasks.GET("/", handlers.GetTasks)
				tasks.POST("/", handlers.CreateTask)
				tasks.GET("/:id", handlers.GetTask)
				tasks.PUT("/:id", handlers.UpdateTask)
				tasks.DELETE("/:id", handlers.DeleteTask)
				tasks.PATCH("/:id/status", handlers.UpdateTaskStatus)
			}
		}
	}
}
