package chainrpc

import (
	"context"
	"math/big"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"
)

func NewChainRpcClient(ctx context.Context, serviceContext *svc.ServiceContext) IChainRpcClient {
	return newETHClient(ctx, serviceContext)
}

type IChainRpcClient interface {
	GetBlockNum(ctx context.Context) (uint64, error)
	GetTransactionsByBlockNum(ctx context.Context, blockNum *big.Int) ([]*types.Transaction, *types.Block, error)
	GetTransactionReceipt(ctx context.Context, hash string) (*types.TransactionConfirmed, error)
	GetBalance(ctx context.Context, address, tokenAddress string) (*big.Int, error)

	GetFeeInfo(ctx context.Context) (*types.FeeInfo, error)
	GetGasLimit(ctx context.Context, tokenAddress string) (uint64, error)
	BuildRawTx(ctx context.Context, txParam types.TransactionDTO) (rawTx string, err error)
	BuildSignedRawTx(ctx context.Context, rawTx string, sig string) (txWithSig string, txHash string, err error)
	SendTransaction(ctx context.Context, rawTxWithSig string) (string, error)
	EncodePublicKeyToAddress(ctx context.Context, publicKey string) (string, error)
	GetAccountNextNonce(ctx context.Context, address string) (uint64, error)
	GetTokenName(ctx context.Context, tokenAddress string) (string, error)
	GetTokenSymbol(ctx context.Context, tokenAddress string) (string, error)
	GetTokenDecimals(ctx context.Context, tokenAddress string) (uint8, error)
}
