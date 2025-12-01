package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/cyrusqian/ledgermind/chain-indexer/internal/client"
	"github.com/cyrusqian/ledgermind/chain-indexer/internal/scanner"
	"github.com/cyrusqian/ledgermind/chain-indexer/pkg/database"
	"github.com/cyrusqian/ledgermind/chain-indexer/pkg/logger"
)

func main() {
	// 初始化日志
	zapLogger, err := logger.NewLogger()
	if err != nil {
		log.Fatal("Failed to initialize logger:", err)
	}
	defer zapLogger.Sync()

	// 获取环境变量
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		dbURL = "postgres://ledgermind:ledgermind_secret@localhost:5432/ledgermind?sslmode=disable"
	}

	ethRPCURL := os.Getenv("ETH_RPC_URL")
	if ethRPCURL == "" {
		zapLogger.Fatal("ETH_RPC_URL is required")
	}

	ledgerAPIURL := os.Getenv("LEDGER_API_URL")
	if ledgerAPIURL == "" {
		ledgerAPIURL = "http://localhost:8080"
	}

	hotWalletAddr := os.Getenv("HOT_WALLET_ADDRESS")
	if hotWalletAddr == "" {
		zapLogger.Fatal("HOT_WALLET_ADDRESS is required")
	}

	// 连接数据库
	db, err := database.NewPostgresDB(dbURL)
	if err != nil {
		zapLogger.Fatal("Failed to connect to database", err)
	}

	// 创建以太坊客户端
	ethClient, err := client.NewEthClient(ethRPCURL)
	if err != nil {
		zapLogger.Fatal("Failed to create ethereum client", err)
	}
	defer ethClient.Close()

	// 创建Ledger客户端
	ledgerClient := client.NewLedgerClient(ledgerAPIURL)

	// 创建扫描器
	ethScanner := scanner.NewEthScanner(
		ethClient,
		ledgerClient,
		db,
		hotWalletAddr,
		zapLogger,
	)

	// 创建上下文
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 启动扫描器
	go func() {
		if err := ethScanner.Start(ctx); err != nil {
			zapLogger.Error("Scanner failed", err)
		}
	}()

	zapLogger.Info("Chain Indexer started successfully")

	// 优雅退出
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan

	zapLogger.Info("Shutting down...")
	ethScanner.Stop()
	cancel()
}
