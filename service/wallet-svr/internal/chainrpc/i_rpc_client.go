package chainrpc

import (
	"context"
	"math/big"
	"wallet-backend/service/wallet-svr/internal/types"
)

type IRPCClient interface {
	CreateWallet(ctx context.Context) (*types.Wallet, error)
	GetBlockNum(ctx context.Context) (uint64, error)
	GetTransaction(ctx context.Context, num uint64) ([]*types.Transaction, error)
	GetTransactionReceipt(ctx context.Context, tx *types.Transaction) error
	GetBalance(ctx context.Context, address string) (*big.Int, error)
	Transfer(ctx context.Context, privateKeyStr string, toAddress string, value *big.Int, nonce uint64) (string, string, uint64, error)
}
