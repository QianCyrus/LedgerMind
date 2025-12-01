package domain

import (
	"time"

	"github.com/google/uuid"
)

// AccountType 账户类型
type AccountType string

const (
	AccountTypeAsset     AccountType = "ASSET"
	AccountTypeLiability AccountType = "LIABILITY"
	AccountTypeEquity    AccountType = "EQUITY"
	AccountTypeRevenue   AccountType = "REVENUE"
	AccountTypeExpense   AccountType = "EXPENSE"
)

// Direction 分录方向
type Direction string

const (
	DirectionDebit  Direction = "DEBIT"  // 借方
	DirectionCredit Direction = "CREDIT" // 贷方
)

// TransactionStatus 交易状态
type TransactionStatus string

const (
	TransactionStatusPending   TransactionStatus = "PENDING"
	TransactionStatusCommitted TransactionStatus = "COMMITTED"
	TransactionStatusFailed    TransactionStatus = "FAILED"
	TransactionStatusCancelled TransactionStatus = "CANCELLED"
)

// Account 账户模型
// 关键字段：balance (余额), version (乐观锁版本号)
type Account struct {
	ID        uuid.UUID   `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	UserID    uuid.UUID   `gorm:"type:uuid;not null" json:"user_id"`
	Name      string      `gorm:"type:varchar(255);not null" json:"name"`
	Currency  string      `gorm:"type:varchar(10);not null" json:"currency"`
	Type      AccountType `gorm:"type:varchar(20);not null" json:"type"`
	Balance   int64       `gorm:"not null;default:0" json:"balance"` // 使用BIGINT存储，单位：分/Wei
	Version   int64       `gorm:"not null;default:0" json:"version"` // 乐观锁版本号
	CreatedAt time.Time   `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt time.Time   `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
}

// Transaction 交易头
// 记录业务层面的交易动作
type Transaction struct {
	ID          uuid.UUID         `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	ReferenceID string            `gorm:"type:varchar(255);unique;not null" json:"reference_id"` // 幂等性键
	Description string            `gorm:"type:text" json:"description"`
	Status      TransactionStatus `gorm:"type:varchar(20);default:'COMMITTED'" json:"status"`
	Metadata    string            `gorm:"type:jsonb" json:"metadata,omitempty"`
	CreatedAt   time.Time         `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt   time.Time         `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
	Entries     []Entry           `gorm:"foreignKey:TransactionID" json:"entries,omitempty"`
}

// Entry 分录
// 不可变日志，记录所有资金流向
type Entry struct {
	ID            uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	TransactionID uuid.UUID `gorm:"type:uuid;not null" json:"transaction_id"`
	AccountID     uuid.UUID `gorm:"type:uuid;not null" json:"account_id"`
	Direction     Direction `gorm:"type:varchar(10);not null" json:"direction"`
	Amount        int64     `gorm:"not null" json:"amount"` // 必须为正数
	CreatedAt     time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
}

// User 用户模型（简化版）
type User struct {
	ID           uuid.UUID `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Username     string    `gorm:"type:varchar(100);unique;not null" json:"username"`
	Email        string    `gorm:"type:varchar(255);unique;not null" json:"email"`
	PasswordHash string    `gorm:"type:varchar(255);not null" json:"-"`
	CreatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"created_at"`
	UpdatedAt    time.Time `gorm:"default:CURRENT_TIMESTAMP" json:"updated_at"`
}
