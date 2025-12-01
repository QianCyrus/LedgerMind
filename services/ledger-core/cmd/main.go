package main

import (
	"log"
	"os"

	"github.com/cyrusqian/ledgermind/ledger-core/internal/handler"
	"github.com/cyrusqian/ledgermind/ledger-core/internal/repository"
	"github.com/cyrusqian/ledgermind/ledger-core/internal/usecase"
	"github.com/cyrusqian/ledgermind/ledger-core/pkg/database"
	"github.com/cyrusqian/ledgermind/ledger-core/pkg/logger"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// 初始化日志
	zapLogger, err := logger.NewLogger()
	if err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}
	defer zapLogger.Sync()

	// 获取数据库连接字符串
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://ledgermind:ledgermind_secret@localhost:5432/ledgermind?sslmode=disable"
	}

	// 连接数据库
	db, err := database.NewPostgresDB(dbURL)
	if err != nil {
		zapLogger.Fatal("Failed to connect to database", err)
	}

	// 初始化仓储层
	accountRepo := repository.NewAccountRepository(db)
	txRepo := repository.NewTransactionRepository(db)

	// 初始化用例层
	transferUC := usecase.NewTransferUseCase(db, accountRepo, txRepo, zapLogger)
	accountUC := usecase.NewAccountUseCase(accountRepo, zapLogger)

	// 初始化HTTP处理器
	h := handler.NewHandler(transferUC, accountUC, zapLogger)

	// 初始化Echo框架
	e := echo.New()

	// 中间件
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// 注册路由
	h.RegisterRoutes(e)

	// 获取服务端口
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	zapLogger.Info("Starting Ledger Core service on port " + port)

	// 启动服务器
	if err := e.Start(":" + port); err != nil {
		zapLogger.Fatal("Failed to start server", err)
	}
}
