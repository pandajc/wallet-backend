package chainrpc

import (
	"context"
	"math/big"
	"wallet-engine/internal/types"

	"github.com/ethereum/go-ethereum/common"
	"github.com/zeromicro/go-zero/core/logc"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type ETHClient struct {
	client *ethclient.Client
}

func NewETHClient(ctx context.Context) IRPCClient {
	// todo
	rpcUrl := ""
	client, err := ethclient.Dial(rpcUrl)
	if err != nil {
		logc.Errorf(ctx, "ethclient.Dial err: %v", err)
		panic(err)
	}
	return &ETHClient{client: client}
}

// CreateWallet implements IRPCClient.
func (e *ETHClient) CreateWallet(ctx context.Context) (*types.Wallet, error) {
	panic("unimplemented")
}

// GetBalance implements IRPCClient.
func (e *ETHClient) GetBalance(ctx context.Context, address string) (*big.Int, error) {
	return e.client.BalanceAt(ctx, common.HexToAddress(address), nil)
}

// GetBlockNum implements IRPCClient.
func (e *ETHClient) GetBlockNum(ctx context.Context) (uint64, error) {
	return e.client.BlockNumber(ctx)
}

// GetTransaction implements IRPCClient.
func (e *ETHClient) GetTransaction(ctx context.Context, blockNum uint64) ([]*types.Transaction, error) {

	block, err := e.client.BlockByNumber(ctx, big.NewInt(int64(blockNum)))
	if err != nil {
		return nil, err
	}
	chainID, err := e.client.NetworkID(ctx)
	if err != nil {
		return nil, err
	}

	var transactions []*types.Transaction
	for _, tx := range block.Transactions() {
		// deploy contract
		if tx.To() == nil {
			continue
		}

		sender, err := ethtypes.Sender(ethtypes.LatestSignerForChainID(chainID), tx)
		if err != nil {
			logc.Errorf(ctx, "ethtypes.Sender err: %v", err)
			continue
		}
		transactions = append(transactions, &types.Transaction{
			BlockNumber: big.NewInt(int64(blockNum)),
			BlockHash:   block.Hash().Hex(),
			Hash:        tx.Hash().Hex(),
			From:        sender.Hex(),
			To:          tx.To().Hex(),
			Amount:      tx.Value(),
		})
	}
	return transactions, nil
}

// GetTransactionReceipt implements IRPCClient.
func (e *ETHClient) GetTransactionReceipt(ctx context.Context, tx *types.Transaction) error {
	panic("unimplemented")
}

// Transfer implements IRPCClient.
func (e *ETHClient) Transfer(ctx context.Context, privateKeyStr string, toAddress string, value *big.Int, nonce uint64) (string, string, uint64, error) {
	panic("unimplemented")
}

// type IChainAdaptor interface {
// 	GetSupportChains(req *account.SupportChainsRequest) (*account.SupportChainsResponse, error)
// 	ConvertAddress(req *account.ConvertAddressRequest) (*account.ConvertAddressResponse, error)
// 	ValidAddress(req *account.ValidAddressRequest) (*account.ValidAddressResponse, error)
// 	GetBlockByNumber(req *account.BlockNumberRequest) (*account.BlockResponse, error)
// 	GetBlockByHash(req *account.BlockHashRequest) (*account.BlockResponse, error)
// 	GetBlockHeaderByHash(req *account.BlockHeaderHashRequest) (*account.BlockHeaderResponse, error)
// 	GetBlockHeaderByNumber(req *account.BlockHeaderNumberRequest) (*account.BlockHeaderResponse, error)
// 	GetAccount(req *account.AccountRequest) (*account.AccountResponse, error)
// 	GetFee(req *account.FeeRequest) (*account.FeeResponse, error)
// 	SendTx(req *account.SendTxRequest) (*account.SendTxResponse, error)
// 	GetTxByAddress(req *account.TxAddressRequest) (*account.TxAddressResponse, error)
// 	GetTxByHash(req *account.TxHashRequest) (*account.TxHashResponse, error)
// 	GetBlockByRange(req *account.BlockByRangeRequest) (*account.BlockByRangeResponse, error)
// 	CreateUnSignTransaction(req *account.UnSignTransactionRequest) (*account.UnSignTransactionResponse, error)
// 	BuildSignedTransaction(req *account.SignedTransactionRequest) (*account.SignedTransactionResponse, error)
// 	DecodeTransaction(req *account.DecodeTransactionRequest) (*account.DecodeTransactionResponse, error)
// 	VerifySignedTransaction(req *account.VerifyTransactionRequest) (*account.VerifyTransactionResponse, error)
// 	GetExtraData(req *account.ExtraDataRequest) (*account.ExtraDataResponse, error)
// }
