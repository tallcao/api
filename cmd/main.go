package main

import (
	"log"

	"api/config"
	"api/database"
	"api/routes"
	"api/services"
	"api/services/websocket"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Config error:", err)
	}

	database.ConnectDB(cfg)
	defer database.DB.Close()
	// database.RunMigrations(cfg)

	// services.InitRedis(cfg.RedisAddr)
	// defer services.Redis.Close()

	services.InitNats(cfg.NatsUrl)
	defer services.NC.Drain()

	websocket.InitHub()

	gin.SetMode(gin.ReleaseMode)

	r := gin.Default()

	routes.Register(r)
	log.Println("API Server running on port", cfg.Port)
	r.Run(":" + cfg.Port)
}
