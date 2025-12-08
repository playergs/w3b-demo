package app

import (
	"log/slog"
	"net"
	"os"
	"w3b-demo/internal/config"
	"w3b-demo/internal/delivery/http/handler"
	"w3b-demo/internal/delivery/http/routes"
	"w3b-demo/internal/infrastructure/ethclient"
	"w3b-demo/internal/usecase"

	"github.com/gin-gonic/gin"
)

type App struct {
	config *config.Config
	engine *gin.Engine
}

func NewApp(cfg *config.Config) *App {
	// Check Config
	if cfg.PrivateKey == "" {
		slog.Error("PRIVATE_KEY is required")
		os.Exit(1)
	}

	multiClient, err := ethclient.NewMultiEthClient(cfg.PrivateKey, cfg.ChainConfigs)
	if err != nil {
		slog.Error("Failed to initialize multi-chain client", "error", err)
		os.Exit(1)
	}

	// UseCase
	sysUseCase := usecase.NewSysUseCase()
	transferUsecase := usecase.NewTransferUsecase(multiClient)

	// Handler
	sysHandler := handler.NewSysHandler(sysUseCase)
	transferHandler := handler.NewTransferHandler(transferUsecase)

	// Gin
	gin.SetMode(gin.ReleaseMode)
	engine := gin.Default()

	// Routes
	routes.RegisterRoutes(engine, &routes.Handlers{
		SysHandler:      sysHandler,
		TransferHandler: transferHandler,
	})

	return &App{
		engine: engine,
		config: cfg,
	}
}

func (app *App) Start() {
	hostPort := net.JoinHostPort(app.config.Ip, app.config.Port)
	slog.Info("🚀 Server starting", "addr", hostPort)
	err := app.engine.Run(hostPort)

	if err != nil {
		slog.Error("engine start err: ", err)
		os.Exit(1)
	}
}
