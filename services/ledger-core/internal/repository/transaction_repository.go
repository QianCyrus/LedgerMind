package repository

import (
	"context"
	"errors"

	"github.com/cyrusqian/ledgermind/ledger-core/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// TransactionRepository 交易数据访问接口
type TransactionRepository interface {
	Create(ctx context.Context, tx *domain.Transaction) error
	FindByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error)
	FindByReferenceID(ctx context.Context, referenceID string) (*domain.Transaction, error)
	CreateWithEntries(ctx context.Context, tx *domain.Transaction, entries []domain.Entry) error
	List(ctx context.Context, limit, offset int) ([]domain.Transaction, error)
}

type transactionRepository struct {
	db *gorm.DB
}

// NewTransactionRepository 创建交易仓储实例
func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) Create(ctx context.Context, tx *domain.Transaction) error {
	return r.db.WithContext(ctx).Create(tx).Error
}

func (r *transactionRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	var tx domain.Transaction
	err := r.db.WithContext(ctx).
		Preload("Entries").
		Where("id = ?", id).
		First(&tx).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrTransactionNotFound
		}
		return nil, err
	}
	return &tx, nil
}

func (r *transactionRepository) FindByReferenceID(ctx context.Context, referenceID string) (*domain.Transaction, error) {
	var tx domain.Transaction
	err := r.db.WithContext(ctx).
		Where("reference_id = ?", referenceID).
		First(&tx).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, domain.ErrTransactionNotFound
		}
		return nil, err
	}
	return &tx, nil
}

// CreateWithEntries 在事务中创建交易和分录
// 这是保证原子性的关键方法
func (r *transactionRepository) CreateWithEntries(ctx context.Context, tx *domain.Transaction, entries []domain.Entry) error {
	return r.db.WithContext(ctx).Transaction(func(dbTx *gorm.DB) error {
		// 1. 创建交易头
		if err := dbTx.Create(tx).Error; err != nil {
			return err
		}

		// 2. 创建分录
		for i := range entries {
			entries[i].TransactionID = tx.ID
			if err := dbTx.Create(&entries[i]).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *transactionRepository) List(ctx context.Context, limit, offset int) ([]domain.Transaction, error) {
	var transactions []domain.Transaction
	err := r.db.WithContext(ctx).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&transactions).Error

	return transactions, err
}
