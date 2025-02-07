package chainrpc

import (
	"context"
	"math/big"
	"strings"
	"wallet-backend/service/wallet-svr/internal/types"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/zeromicro/go-zero/core/logc"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type ETHClient struct {
	client *ethclient.Client
}

// todo change to return interface
func NewETHClient(ctx context.Context) *ETHClient {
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
func (e *ETHClient) GetTransaction(ctx context.Context, blockNum *big.Int) ([]*types.Transaction, error) {

	block, err := e.client.BlockByNumber(ctx, blockNum)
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
		to := tx.To().Hex()
		amount := tx.Value()
		var contractAddr string

		isERC20, toAccountAddr, amountVal, err := e.checkAndParseERC20InputData(hexutil.Encode(tx.Data()))
		if err != nil {
			logc.Errorf(ctx, "checkAndParseERC20InputData err: %v, tx hash: %v", err, tx.Hash().Hex())
			continue
		}
		if isERC20 {
			to = toAccountAddr
			amount = amountVal
			contractAddr = tx.To().Hex()
		}
		transactions = append(transactions, &types.Transaction{
			BlockNumber:  blockNum,
			BlockHash:    block.Hash().Hex(),
			Hash:         tx.Hash().Hex(),
			From:         sender.Hex(),
			To:           to,
			Amount:       amount,
			ContractAddr: contractAddr,
			IsToken:      isERC20,
		})

	}
	return transactions, nil
}

func (e *ETHClient) checkAndParseERC20InputData(inputData string) (bool, string, *big.Int, error) {
	if !(len(inputData) >= 138 && inputData[:10] == "0xa9059cbb") {
		return false, "", nil, nil
	}
	toAddr := "0x" + inputData[34:74]
	trimHex := strings.TrimLeft(inputData[74:138], "0")
	amount, err := hexutil.DecodeBig("0x" + trimHex)
	if err != nil {
		return false, "", nil, err
	}
	return true, toAddr, amount, nil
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
