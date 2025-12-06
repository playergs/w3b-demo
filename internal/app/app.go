package app

import (
	"log/slog"
	"net"
	"os"
	"w3b-demo/internal/config"
	"w3b-demo/internal/delivery/http/handler"
	"w3b-demo/internal/delivery/http/routes"
	"w3b-demo/internal/infrastructure/logger"
	"w3b-demo/internal/usecase"

	"github.com/gin-gonic/gin"
)

type App struct {
	engine *gin.Engine
	Logger *slog.Logger
	Config *config.Config
}

func NewApp() *App {
	// Config
	conf := config.LoadConfig()

	// Log
	logBase := logger.New(logger.DEBUG, os.Stdout)

	// UseCase
	sysUseCase := usecase.NewSysUseCase()

	// Handler
	sysHandler := handler.NewSysHandler(sysUseCase)

	// Gin
	gin.SetMode(gin.ReleaseMode)
	engine := gin.Default()

	// Routes
	routes.RegisterRoutes(engine, &routes.Handlers{
		SysHandler: sysHandler,
	})

	return &App{
		engine: engine,
		Logger: logBase,
		Config: conf,
	}
}

func (app *App) Start() {
	err := app.engine.Run(net.JoinHostPort(app.Config.Ip, app.Config.Port))

	if err != nil {
		app.Logger.Error("engine start err: ", err)
		return
	}
}
