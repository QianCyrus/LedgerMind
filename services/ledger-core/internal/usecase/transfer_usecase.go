package usecase

import (
	"context"
	"fmt"

	"github.com/cyrusqian/ledgermind/ledger-core/internal/domain"
	"github.com/cyrusqian/ledgermind/ledger-core/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// TransferRequest 转账请求
type TransferRequest struct {
	ReferenceID string    `json:"reference_id" binding:"required"` // 幂等性键
	FromAccount uuid.UUID `json:"from_account" binding:"required"`
	ToAccount   uuid.UUID `json:"to_account" binding:"required"`
	Amount      int64     `json:"amount" binding:"required"`
	Description string    `json:"description"`
}

// TransferResponse 转账响应
type TransferResponse struct {
	TransactionID uuid.UUID `json:"transaction_id"`
	Status        string    `json:"status"`
	Message       string    `json:"message"`
}

// TransferUseCase 转账业务逻辑
type TransferUseCase struct {
	db            *gorm.DB
	accountRepo   repository.AccountRepository
	txRepo        repository.TransactionRepository
	logger        *zap.Logger
}

// NewTransferUseCase 创建转账用例实例
func NewTransferUseCase(
	db *gorm.DB,
	accountRepo repository.AccountRepository,
	txRepo repository.TransactionRepository,
	logger *zap.Logger,
) *TransferUseCase {
	return &TransferUseCase{
		db:          db,
		accountRepo: accountRepo,
		txRepo:      txRepo,
		logger:      logger,
	}
}

// Execute 执行转账
// 核心业务逻辑：高并发原子转账
// 实现要点：
// 1. 幂等性检查（防止重复提交）
// 2. 乐观锁机制（防止并发超扣）
// 3. 复式记账法（一借一贷）
// 4. 事务原子性（全部成功或全部失败）
func (uc *TransferUseCase) Execute(ctx context.Context, req TransferRequest) (*TransferResponse, error) {
	// 日志记录
	uc.logger.Info("transfer started",
		zap.String("reference_id", req.ReferenceID),
		zap.String("from", req.FromAccount.String()),
		zap.String("to", req.ToAccount.String()),
		zap.Int64("amount", req.Amount),
	)

	// 【防御1】参数校验：金额必须大于0
	if req.Amount <= 0 {
		return nil, domain.ErrInvalidAmount
	}

	// 【防御2】不能自己转给自己
	if req.FromAccount == req.ToAccount {
		return nil, fmt.Errorf("cannot transfer to the same account")
	}

	var txID uuid.UUID

	// 开启数据库事务
	err := uc.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 【核心1】幂等性检查
		// 利用 reference_id 的唯一索引约束
		existingTx, err := uc.txRepo.FindByReferenceID(ctx, req.ReferenceID)
		if err == nil && existingTx != nil {
			// 交易已存在，返回成功（视作已处理）
			txID = existingTx.ID
			uc.logger.Info("transaction already processed (idempotent)",
				zap.String("reference_id", req.ReferenceID),
			)
			return domain.ErrDuplicateTransaction
		}

		// 【核心2】查询发送方账户
		fromAccount, err := uc.accountRepo.FindByID(ctx, req.FromAccount)
		if err != nil {
			return err
		}

		// 【核心3】查询接收方账户
		toAccount, err := uc.accountRepo.FindByID(ctx, req.ToAccount)
		if err != nil {
			return err
		}

		// 【核心4】检查余额是否充足
		if fromAccount.Balance < req.Amount {
			return domain.ErrInsufficientBalance
		}

		// 【核心5】使用乐观锁扣减发送方余额
		// UpdateBalanceWithVersion 会检查版本号并原子更新
		err = uc.accountRepo.UpdateBalanceWithVersion(
			ctx,
			req.FromAccount,
			-req.Amount, // 负数表示扣减
			fromAccount.Version,
		)
		if err != nil {
			uc.logger.Error("failed to debit sender",
				zap.Error(err),
				zap.String("account_id", req.FromAccount.String()),
			)
			return err
		}

		// 【核心6】增加接收方余额
		err = uc.accountRepo.UpdateBalanceWithVersion(
			ctx,
			req.ToAccount,
			req.Amount, // 正数表示增加
			toAccount.Version,
		)
		if err != nil {
			uc.logger.Error("failed to credit receiver",
				zap.Error(err),
				zap.String("account_id", req.ToAccount.String()),
			)
			return err
		}

		// 【合规7】创建交易记录
		transaction := &domain.Transaction{
			ReferenceID: req.ReferenceID,
			Description: req.Description,
			Status:      domain.TransactionStatusCommitted,
		}

		// 【合规8】创建分录（复式记账）
		// 借：发送方账户
		// 贷：接收方账户
		entries := []domain.Entry{
			{
				AccountID: req.FromAccount,
				Direction: domain.DirectionDebit,
				Amount:    req.Amount,
			},
			{
				AccountID: req.ToAccount,
				Direction: domain.DirectionCredit,
				Amount:    req.Amount,
			},
		}

		// 在数据库事务中创建交易和分录
		if err := uc.txRepo.CreateWithEntries(ctx, transaction, entries); err != nil {
			return err
		}

		txID = transaction.ID

		uc.logger.Info("transfer completed successfully",
			zap.String("transaction_id", txID.String()),
		)

		return nil
	})

	if err != nil {
		if err == domain.ErrDuplicateTransaction {
			// 幂等性：返回成功
			return &TransferResponse{
				TransactionID: txID,
				Status:        "SUCCESS",
				Message:       "Transaction already processed",
			}, nil
		}
		return nil, err
	}

	return &TransferResponse{
		TransactionID: txID,
		Status:        "SUCCESS",
		Message:       "Transfer completed",
	}, nil
}

// GetTransaction 查询交易详情
func (uc *TransferUseCase) GetTransaction(ctx context.Context, txID uuid.UUID) (*domain.Transaction, error) {
	return uc.txRepo.FindByID(ctx, txID)
}
