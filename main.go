package main

import (
	"commerce/config"
	"commerce/database"
	"commerce/database/seeders"
	"commerce/routes"
	ws "commerce/websocket"
	"log"
)

func main() {
	config.LoadEnv()
	database.InitDB()
	seeders.Seed()

	ws.InitHub()

	router := routes.SetupRouter()

	err := router.Run(":" + config.GetEnv("APP_PORT", "8080"))
	if err != nil {
		log.Println("Error starting server:", err)
	}
}
