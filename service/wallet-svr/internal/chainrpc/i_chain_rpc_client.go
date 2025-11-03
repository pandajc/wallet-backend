package chainrpc

import (
	"context"
	"math/big"
	"wallet-backend/service/wallet-svr/internal/types"
)

type IChainRpcClient interface {
	GetBlockNum(ctx context.Context) (uint64, error)
	GetTransactionsByBlockNum(ctx context.Context, blockNum *big.Int) ([]*types.Transaction, error)
	GetTransactionReceipt(ctx context.Context, tx *types.Transaction) error
	GetBalance(ctx context.Context, address, tokenAddress string) (*big.Int, error)
	// Transfer(ctx context.Context, privateKeyStr string, toAddress string, value *big.Int, nonce uint64) (string, string, uint64, error)
	GetFeeInfo(ctx context.Context) (*types.FeeInfo, error)
	GetGasLimit(ctx context.Context, tokenAddress string) (uint64, error)
	BuildRawTx(ctx context.Context, txParam types.TransactionDTO) (rawTx string, err error)
	BuildSignedRawTx(ctx context.Context, rawTx string, sig string) (txWithSig string, txHash string, err error)
	SendTransaction(ctx context.Context, rawTxWithSig string) error
	EncodePublicKeyToAddress(ctx context.Context, publicKey string) (string, error)
	GetAccountNextNonce(ctx context.Context, address string) (uint64, error)
}
