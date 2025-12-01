package client

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

// EthClient 以太坊RPC客户端封装
type EthClient struct {
	client *ethclient.Client
	rpcURL string
}

// NewEthClient 创建以太坊客户端
func NewEthClient(rpcURL string) (*EthClient, error) {
	client, err := ethclient.Dial(rpcURL)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to ethereum node: %w", err)
	}

	return &EthClient{
		client: client,
		rpcURL: rpcURL,
	}, nil
}

// GetLatestBlockNumber 获取最新区块号
func (c *EthClient) GetLatestBlockNumber(ctx context.Context) (int64, error) {
	blockNum, err := c.client.BlockNumber(ctx)
	if err != nil {
		return 0, err
	}
	return int64(blockNum), nil
}

// GetBlockByNumber 根据区块号获取区块
func (c *EthClient) GetBlockByNumber(ctx context.Context, blockNum *big.Int) (*types.Block, error) {
	block, err := c.client.BlockByNumber(ctx, blockNum)
	if err != nil {
		return nil, err
	}
	return block, nil
}

// GetTransactionSender 获取交易发送者地址
func (c *EthClient) GetTransactionSender(ctx context.Context, tx *types.Transaction) (common.Address, error) {
	chainID, err := c.client.ChainID(ctx)
	if err != nil {
		return common.Address{}, err
	}

	from, err := types.Sender(types.LatestSignerForChainID(chainID), tx)
	if err != nil {
		return common.Address{}, err
	}

	return from, nil
}

// Close 关闭客户端连接
func (c *EthClient) Close() {
	c.client.Close()
}
