package routes

import (
	"github.com/gin-gonic/gin"

	"portfolio/internal/controllers"
)

func Setup(router *gin.Engine) {
	router.GET("/ping", controllers.Ping)
}
