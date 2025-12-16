package chainrpc

import (
	"context"
	"fmt"
	"math/big"
	"wallet-backend/internal/constants"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"
)

func NewChainRpcClient(ctx context.Context, svcCtx *svc.ServiceContext) IChainRpcClient {
	chainName := svcCtx.Config.Chain.ChainName
	switch chainName {
	case constants.ChainNameEthereum:
		return newETHClient(ctx, svcCtx)
	case constants.ChainNameSolana:
		return newSolanaClient(ctx, svcCtx)
	case constants.ChainNameSui:
		return newSuiClient(ctx, svcCtx)
	default:
		panic(fmt.Sprintf("chain %v not supported", chainName))
	}
}

type IChainRpcClient interface {
	GetBlockNum(ctx context.Context) (int64, error)
	GetTransactionsByBlockNum(ctx context.Context, blockNum *big.Int) ([]*types.Transaction, *types.Block, error)
	GetTransactionReceipt(ctx context.Context, hash string) (*types.TransactionConfirmed, error)
	GetBalance(ctx context.Context, address, tokenAddress string) (*big.Int, error)
	GetFeeInfo(ctx context.Context) (*types.FeeInfo, error)
	GetGasLimit(ctx context.Context, tokenAddress string) (uint64, error)
	BuildRawTx(ctx context.Context, txParam types.TransactionDTO) (rawTx string, err error)
	// BuildSignedRawTx(ctx context.Context, rawTx string, sig []string) (txWithSig interface{}, txHash string, err error)
	SendTransaction(ctx context.Context, rawTxWithSig string, sigs []string) (string, error)
	EncodePublicKeyToAddress(ctx context.Context, publicKey string) (string, error)
	GetAccountNextNonce(ctx context.Context, address string) (uint64, error)
	GetTokenInfo(ctx context.Context, tokenAddress string) (*types.TokenInfo, error)
	FindAtaByWalletAndTokenAddress(ctx context.Context, account, tokenAddress string) (string, error)
}
