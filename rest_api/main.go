package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"schodev.it/rest-api/db"
	"schodev.it/rest-api/routes"
)

func main() {
	// Initialize DB
	db.InitDB()

	// Initialize Gin router
	server := gin.Default()
	routes.RegisterRoutes(server)

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	if err := server.Run(); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
