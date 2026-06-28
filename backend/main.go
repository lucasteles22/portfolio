package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"portfolio/internal/config"
	"portfolio/internal/routes"
)

func main() {
	cfg := config.Load()

	router := gin.Default()
	routes.Setup(router)

	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatal(err)
	}
}
