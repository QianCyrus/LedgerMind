package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

// LedgerClient Ledger Core API客户端
type LedgerClient struct {
	baseURL    string
	httpClient *http.Client
}

// NewLedgerClient 创建Ledger客户端
func NewLedgerClient(baseURL string) *LedgerClient {
	return &LedgerClient{
		baseURL:    baseURL,
		httpClient: &http.Client{},
	}
}

// DepositRequest 充值请求
type DepositRequest struct {
	ReferenceID string `json:"reference_id"`
	UserID      string `json:"user_id"`
	Amount      int64  `json:"amount"`
	Currency    string `json:"currency"`
	Description string `json:"description"`
}

// Deposit 触发充值入账
func (c *LedgerClient) Deposit(req DepositRequest) error {
	jsonData, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("failed to marshal request: %w", err)
	}

	resp, err := c.httpClient.Post(
		c.baseURL+"/api/v1/deposits",
		"application/json",
		bytes.NewBuffer(jsonData),
	)
	if err != nil {
		return fmt.Errorf("failed to call deposit API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		return fmt.Errorf("deposit API returned status %d", resp.StatusCode)
	}

	return nil
}
