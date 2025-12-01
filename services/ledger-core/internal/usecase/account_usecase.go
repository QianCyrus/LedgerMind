package usecase

import (
	"context"

	"github.com/cyrusqian/ledgermind/ledger-core/internal/domain"
	"github.com/cyrusqian/ledgermind/ledger-core/internal/repository"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// CreateAccountRequest 创建账户请求
type CreateAccountRequest struct {
	UserID   uuid.UUID          `json:"user_id" binding:"required"`
	Name     string             `json:"name" binding:"required"`
	Currency string             `json:"currency" binding:"required"`
	Type     domain.AccountType `json:"type" binding:"required"`
}

// AccountUseCase 账户业务逻辑
type AccountUseCase struct {
	accountRepo repository.AccountRepository
	logger      *zap.Logger
}

// NewAccountUseCase 创建账户用例实例
func NewAccountUseCase(
	accountRepo repository.AccountRepository,
	logger *zap.Logger,
) *AccountUseCase {
	return &AccountUseCase{
		accountRepo: accountRepo,
		logger:      logger,
	}
}

// CreateAccount 创建账户
func (uc *AccountUseCase) CreateAccount(ctx context.Context, req CreateAccountRequest) (*domain.Account, error) {
	account := &domain.Account{
		UserID:   req.UserID,
		Name:     req.Name,
		Currency: req.Currency,
		Type:     req.Type,
		Balance:  0,
		Version:  0,
	}

	if err := uc.accountRepo.Create(ctx, account); err != nil {
		uc.logger.Error("failed to create account",
			zap.Error(err),
			zap.String("user_id", req.UserID.String()),
		)
		return nil, err
	}

	uc.logger.Info("account created",
		zap.String("account_id", account.ID.String()),
		zap.String("user_id", req.UserID.String()),
	)

	return account, nil
}

// GetAccount 查询账户
func (uc *AccountUseCase) GetAccount(ctx context.Context, accountID uuid.UUID) (*domain.Account, error) {
	return uc.accountRepo.FindByID(ctx, accountID)
}

// ListUserAccounts 查询用户的所有账户
func (uc *AccountUseCase) ListUserAccounts(ctx context.Context, userID uuid.UUID) ([]domain.Account, error) {
	return uc.accountRepo.List(ctx, userID)
}
