package app

import (
	"log"
	"strconv"
	"w3b-demo/internal/config"

	"github.com/gin-gonic/gin"
)

type App struct {
	engine *gin.Engine
}

func NewApp() *App {
	// Gin
	gin.SetMode(gin.ReleaseMode)
	engine := gin.Default()

	return &App{engine: engine}
}

func (app *App) Start() {
	appConfig := config.LoadConfig()
	err := app.engine.Run(strconv.Itoa(int(appConfig.Port)))

	if err != nil {
		log.Fatal("engine.Run Error: ", err)
	}
}
