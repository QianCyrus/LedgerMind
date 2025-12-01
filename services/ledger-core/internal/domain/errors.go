package domain

import "errors"

var (
	// ErrInvalidAmount 无效金额
	ErrInvalidAmount = errors.New("invalid amount: must be greater than 0")

	// ErrInsufficientBalance 余额不足
	ErrInsufficientBalance = errors.New("insufficient balance")

	// ErrConcurrentConflict 并发冲突（乐观锁失败）
	ErrConcurrentConflict = errors.New("concurrent conflict: please retry")

	// ErrAccountNotFound 账户不存在
	ErrAccountNotFound = errors.New("account not found")

	// ErrDuplicateTransaction 重复交易（幂等性检查失败）
	ErrDuplicateTransaction = errors.New("duplicate transaction: already processed")

	// ErrTransactionNotFound 交易不存在
	ErrTransactionNotFound = errors.New("transaction not found")

	// ErrInvalidAccountType 无效的账户类型
	ErrInvalidAccountType = errors.New("invalid account type")

	// ErrEntriesNotBalanced 分录不平衡（借贷不相等）
	ErrEntriesNotBalanced = errors.New("entries not balanced: debit must equal credit")
)
