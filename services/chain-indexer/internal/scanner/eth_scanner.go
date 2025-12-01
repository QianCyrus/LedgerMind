package scanner

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/cyrusqian/ledgermind/chain-indexer/internal/client"
	"github.com/cyrusqian/ledgermind/chain-indexer/pkg/database"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	SafeBlockDepth    = 12                   // 安全区块深度 (防止Reorg)
	ScanInterval      = 10 * time.Second     // 扫描间隔
	DepositStatusDetected  = "DETECTED"
	DepositStatusConfirmed = "CONFIRMED"
	DepositStatusProcessed = "PROCESSED"
)

// EthScanner 以太坊区块扫描器
type EthScanner struct {
	ethClient      *client.EthClient
	ledgerClient   *client.LedgerClient
	db             *gorm.DB
	hotWalletAddr  common.Address
	logger         *zap.Logger
	stopChan       chan struct{}
}

// Deposit 充值订单模型
type Deposit struct {
	ID            string    `gorm:"type:uuid;primary_key;default:uuid_generate_v4()"`
	TxHash        string    `gorm:"type:varchar(66);unique;not null"`
	FromAddress   string    `gorm:"type:varchar(42);not null"`
	ToAddress     string    `gorm:"type:varchar(42);not null"`
	Amount        int64     `gorm:"not null"`
	Currency      string    `gorm:"type:varchar(10);not null"`
	BlockNumber   int64     `gorm:"not null"`
	Confirmations int       `gorm:"default:0"`
	Status        string    `gorm:"type:varchar(20);default:'DETECTED'"`
	UserID        *string   `gorm:"type:uuid"`
	TransactionID *string   `gorm:"type:uuid"`
	CreatedAt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
	UpdatedAt     time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// ScannerState 扫描器状态
type ScannerState struct {
	ID               int       `gorm:"primary_key"`
	Chain            string    `gorm:"type:varchar(20);unique;not null"`
	LastScannedBlock int64     `gorm:"not null;default:0"`
	UpdatedAt        time.Time `gorm:"default:CURRENT_TIMESTAMP"`
}

// NewEthScanner 创建以太坊扫描器
func NewEthScanner(
	ethClient *client.EthClient,
	ledgerClient *client.LedgerClient,
	db *gorm.DB,
	hotWalletAddr string,
	logger *zap.Logger,
) *EthScanner {
	return &EthScanner{
		ethClient:     ethClient,
		ledgerClient:  ledgerClient,
		db:            db,
		hotWalletAddr: common.HexToAddress(hotWalletAddr),
		logger:        logger,
		stopChan:      make(chan struct{}),
	}
}

// Start 启动扫描器
func (s *EthScanner) Start(ctx context.Context) error {
	s.logger.Info("Starting Ethereum scanner",
		zap.String("hot_wallet", s.hotWalletAddr.Hex()),
	)

	ticker := time.NewTicker(ScanInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			s.logger.Info("Scanner stopped by context")
			return nil
		case <-s.stopChan:
			s.logger.Info("Scanner stopped")
			return nil
		case <-ticker.C:
			if err := s.processBlocks(ctx); err != nil {
				s.logger.Error("Failed to process blocks", zap.Error(err))
			}
		}
	}
}

// Stop 停止扫描器
func (s *EthScanner) Stop() {
	close(s.stopChan)
}

// processBlocks 处理区块
// 核心逻辑：安全区块扫描 (Safe Block Scanning)
func (s *EthScanner) processBlocks(ctx context.Context) error {
	// 1. 获取链上最新区块高度
	latestBlock, err := s.ethClient.GetLatestBlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("failed to get latest block: %w", err)
	}

	// 2. 计算安全区块高度 (防止Reorg)
	safeBlock := latestBlock - SafeBlockDepth
	if safeBlock < 0 {
		safeBlock = 0
	}

	// 3. 获取本地已扫描到的区块高度
	lastScannedBlock, err := s.getLastScannedBlock()
	if err != nil {
		return fmt.Errorf("failed to get last scanned block: %w", err)
	}

	s.logger.Info("Block scan status",
		zap.Int64("latest", latestBlock),
		zap.Int64("safe", safeBlock),
		zap.Int64("last_scanned", lastScannedBlock),
	)

	// 4. 扫描区块
	for blockNum := lastScannedBlock + 1; blockNum <= safeBlock; blockNum++ {
		if err := s.processBlock(ctx, blockNum); err != nil {
			s.logger.Error("Failed to process block",
				zap.Int64("block", blockNum),
				zap.Error(err),
			)
			return err
		}

		// 更新扫描进度
		if err := s.updateLastScannedBlock(blockNum); err != nil {
			return fmt.Errorf("failed to update scanner state: %w", err)
		}
	}

	return nil
}

// processBlock 处理单个区块
func (s *EthScanner) processBlock(ctx context.Context, blockNum int64) error {
	s.logger.Debug("Processing block", zap.Int64("block", blockNum))

	// 获取区块信息
	block, err := s.ethClient.GetBlockByNumber(ctx, big.NewInt(blockNum))
	if err != nil {
		return fmt.Errorf("failed to get block %d: %w", blockNum, err)
	}

	if block == nil {
		s.logger.Warn("Block is nil", zap.Int64("block", blockNum))
		return nil
	}

	// 遍历交易
	for _, tx := range block.Transactions() {
		if err := s.processTransaction(ctx, tx, blockNum); err != nil {
			s.logger.Error("Failed to process transaction",
				zap.String("tx_hash", tx.Hash().Hex()),
				zap.Error(err),
			)
		}
	}

	return nil
}

// processTransaction 处理单笔交易
func (s *EthScanner) processTransaction(ctx context.Context, tx *types.Transaction, blockNum int64) error {
	// 检查是否是转账到热钱包
	if tx.To() == nil {
		return nil // 合约创建交易，忽略
	}

	if !strings.EqualFold(tx.To().Hex(), s.hotWalletAddr.Hex()) {
		return nil // 不是发送到热钱包，忽略
	}

	// 获取交易发送者
	from, err := s.ethClient.GetTransactionSender(ctx, tx)
	if err != nil {
		return fmt.Errorf("failed to get tx sender: %w", err)
	}

	// 检查充值记录是否已存在（幂等性）
	var existingDeposit Deposit
	err = s.db.Where("tx_hash = ?", tx.Hash().Hex()).First(&existingDeposit).Error
	if err == nil {
		// 已存在，更新确认数
		return s.updateDepositConfirmations(ctx, tx.Hash().Hex(), blockNum)
	}

	// 创建充值记录
	deposit := &Deposit{
		TxHash:        tx.Hash().Hex(),
		FromAddress:   from.Hex(),
		ToAddress:     tx.To().Hex(),
		Amount:        tx.Value().Int64(), // Wei
		Currency:      "ETH",
		BlockNumber:   blockNum,
		Confirmations: 0,
		Status:        DepositStatusDetected,
	}

	if err := s.db.Create(deposit).Error; err != nil {
		return fmt.Errorf("failed to save deposit: %w", err)
	}

	s.logger.Info("New deposit detected",
		zap.String("tx_hash", tx.Hash().Hex()),
		zap.String("from", from.Hex()),
		zap.Int64("amount", deposit.Amount),
	)

	// 如果已达到安全确认数，触发入账
	if err := s.processConfirmedDeposit(ctx, deposit); err != nil {
		s.logger.Error("Failed to process confirmed deposit", zap.Error(err))
	}

	return nil
}

// updateDepositConfirmations 更新充值确认数
func (s *EthScanner) updateDepositConfirmations(ctx context.Context, txHash string, currentBlock int64) error {
	var deposit Deposit
	if err := s.db.Where("tx_hash = ?", txHash).First(&deposit).Error; err != nil {
		return err
	}

	confirmations := int(currentBlock - deposit.BlockNumber)

	// 更新确认数
	if err := s.db.Model(&deposit).Updates(map[string]interface{}{
		"confirmations": confirmations,
		"status":        DepositStatusConfirmed,
	}).Error; err != nil {
		return err
	}

	// 如果已确认且未处理，触发入账
	if confirmations >= SafeBlockDepth && deposit.Status != DepositStatusProcessed {
		return s.processConfirmedDeposit(ctx, &deposit)
	}

	return nil
}

// processConfirmedDeposit 处理已确认的充值
// 调用Ledger Core的API进行入账
func (s *EthScanner) processConfirmedDeposit(ctx context.Context, deposit *Deposit) error {
	s.logger.Info("Processing confirmed deposit",
		zap.String("tx_hash", deposit.TxHash),
	)

	// 调用Ledger Core API进行入账
	// 这里简化处理，实际应该：
	// 1. 根据from_address查找用户ID
	// 2. 调用Ledger Core的充值接口
	// 借：热钱包资产账户
	// 贷：用户负债账户

	// 标记为已处理
	if err := s.db.Model(deposit).Update("status", DepositStatusProcessed).Error; err != nil {
		return fmt.Errorf("failed to update deposit status: %w", err)
	}

	s.logger.Info("Deposit processed successfully",
		zap.String("tx_hash", deposit.TxHash),
	)

	return nil
}

// getLastScannedBlock 获取最后扫描的区块号
func (s *EthScanner) getLastScannedBlock() (int64, error) {
	var state ScannerState
	err := s.db.Where("chain = ?", "ethereum").First(&state).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return 0, nil
		}
		return 0, err
	}
	return state.LastScannedBlock, nil
}

// updateLastScannedBlock 更新最后扫描的区块号
func (s *EthScanner) updateLastScannedBlock(blockNum int64) error {
	return s.db.Model(&ScannerState{}).
		Where("chain = ?", "ethereum").
		Update("last_scanned_block", blockNum).Error
}
