package routes

import (
	"w3b-demo/internal/delivery/http/handler"
	"w3b-demo/internal/delivery/http/middleware"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	SysHandler      *handler.SysHandler
	TransferHandler *handler.TransferHandler
}

func RegisterRoutes(engine *gin.Engine, handlers *Handlers) {
	engine.Use(middleware.Logger())

	engine.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	sysGroup := engine.Group("/sys")

	sysGroup.GET("/info", handlers.SysHandler.GetSysInfo)

	api := engine.Group("/api/v1")

	api.POST("/transfer", handlers.TransferHandler.Post)
}
