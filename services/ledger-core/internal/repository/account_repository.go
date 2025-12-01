package repository

import (
	"context"
	"errors"

	"github.com/cyrusqian/ledgermind/ledger-core/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// AccountRepository 账户数据访问接口
type AccountRepository interface {
	Create(ctx context.Context, account *domain.Account) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Account, error)
	FindByUserIDAndCurrency(ctx context.Context, userID uuid.UUID, currency string, accountType domain.AccountType) (*domain.Account, error)
	UpdateBalanceWithVersion(ctx context.Context, id uuid.UUID, amount int64, oldVersion int64) error
	List(ctx context.Context, userID uuid.UUID) ([]domain.Account, error)
}

type accountRepository struct {
	db *gorm.DB
}

// NewAccountRepository 创建账户仓储实例
func NewAccountRepository(db *gorm.DB) AccountRepository {
	return &accountRepository{db: db}
}

func (r *accountRepository) Create(ctx context.Context, account *domain.Account) error {
	return r.db.WithContext(ctx).Create(account).Error
}

func (r *accountRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	var account domain.Account
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&account).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrAccountNotFound
		}
		return nil, err
	}
	return &account, nil
}

func (r *accountRepository) FindByUserIDAndCurrency(ctx context.Context, userID uuid.UUID, currency string, accountType domain.AccountType) (*domain.Account, error) {
	var account domain.Account
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND currency = ? AND type = ?", userID, currency, accountType).
		First(&account).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrAccountNotFound
		}
		return nil, err
	}
	return &account, nil
}

// UpdateBalanceWithVersion 使用乐观锁更新账户余额
// 这是防止并发超扣的核心机制
func (r *accountRepository) UpdateBalanceWithVersion(ctx context.Context, id uuid.UUID, amount int64, oldVersion int64) error {
	// 使用CAS (Compare-And-Swap) 机制
	// SQL: UPDATE accounts SET balance = balance + ?, version = version + 1
	//      WHERE id = ? AND version = ? AND (balance + ?) >= 0
	result := r.db.WithContext(ctx).
		Model(&domain.Account{}).
		Where("id = ? AND version = ? AND (balance + ?) >= 0", id, oldVersion, amount).
		Updates(map[string]interface{}{
			"balance": gorm.Expr("balance + ?", amount),
			"version": gorm.Expr("version + 1"),
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		// 可能是版本号不匹配（并发冲突）或余额不足
		return domain.ErrConcurrentConflict
	}

	return nil
}

func (r *accountRepository) List(ctx context.Context, userID uuid.UUID) ([]domain.Account, error) {
	var accounts []domain.Account
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Find(&accounts).Error
	return accounts, err
}
