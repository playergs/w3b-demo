package routes

import (
	"w3b-demo/internal/delivery/http/handler"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	SysHandler *handler.SysHandler
}

func RegisterRoutes(engine *gin.Engine, handlers *Handlers) {
	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	sysGroup := engine.Group("/sys")

	sysGroup.GET("/info", handlers.SysHandler.GetSysInfo)
}
