package main

import (
	"jasaapp/config"
	"jasaapp/routes"
	"jasaapp/utils"
	"log"
)

func main() {
	// Load environment variables
	config.LoadEnv()
	if err := utils.CheckJWTSecret(config.GetEnv("JWT_SECRET", "")); err != nil {
		log.Fatal(err)
	}

	// Connect to database
	db := config.ConnectDB()

	// Setup routes
	r := routes.SetupRoutes(db)

	// Start server
	port := config.GetEnv("PORT", "8080")
	log.Printf("Server starting on port %s", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatal("Failed to start server: ", err)
	}
}
