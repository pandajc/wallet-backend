package chainrpc

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"math/big"
	"strings"
	"wallet-backend/internal/utils"

	token "wallet-backend/service/wallet-svr/internal/chainrpc/abi"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/zeromicro/go-zero/core/logc"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

type ETHClient struct {
	client    *ethclient.Client
	svcCtx    *svc.ServiceContext
	ierc20ABI abi.ABI
}

func newETHClient(ctx context.Context, svcCtx *svc.ServiceContext) IChainRpcClient {
	rpcUrl := svcCtx.Config.Chain.ChainRpcUrls[0]
	client, err := ethclient.Dial(rpcUrl)
	if err != nil {
		logc.Errorf(ctx, "ethclient.Dial err: %v", err)
		panic(err)
	}
	ierc20ABI, err := abi.JSON(strings.NewReader(token.TokenABI))
	if err != nil {
		logc.Errorf(ctx, "abi.JSON err: %v", err)
		panic(err)

	}
	return &ETHClient{client: client, svcCtx: svcCtx, ierc20ABI: ierc20ABI}

}

// GetBalance implements IChainRpcClient.
func (e *ETHClient) GetBalance(ctx context.Context, address, tokenAddress string) (*big.Int, error) {
	if utils.IsNativeToken(tokenAddress) {
		return e.client.BalanceAt(ctx, common.HexToAddress(address), nil)
	}
	tokenContract, err := token.NewToken(common.HexToAddress(tokenAddress), e.client)
	if err != nil {
		logc.Errorf(ctx, "NewToken error: %v", err)
		return nil, err
	}
	balance, err := tokenContract.BalanceOf(nil, common.HexToAddress(address))
	if err != nil {
		logc.Errorf(ctx, "BalanceOf error: %v", err)
		return nil, err
	}
	return balance, nil

}

// GetBlockNum implements IChainRpcClient.
func (e *ETHClient) GetBlockNum(ctx context.Context) (int64, error) {
	blockNum, err := e.client.BlockNumber(ctx)
	if err != nil {
		return 0, err
	}
	return int64(blockNum), nil
}

// GetTransaction implements IChainRpcClient.
func (e *ETHClient) GetTransactionsByBlockNum(ctx context.Context, blockNum *big.Int) ([]*types.Transaction, *types.Block, error) {

	block, err := e.client.BlockByNumber(ctx, blockNum)
	if err != nil {
		return nil, nil, err
	}
	blockDTO := &types.Block{
		BlockNumber: blockNum,
		BlockHash:   block.Hash().Hex(),
		ParentHash:  block.ParentHash().Hex(),
		Timestamp:   int64(block.Time()),
	}

	chainID, err := e.client.NetworkID(ctx)
	if err != nil {
		return nil, nil, err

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
		var tokenAddr string

		isERC20, toAccountAddr, amountVal, err := e.checkAndParseERC20InputData2(hexutil.Encode(tx.Data()))
		if err != nil {
			logc.Errorf(ctx, "checkAndParseERC20InputData err: %v, tx hash: %v", err, tx.Hash().Hex())
			continue
		}
		if isERC20 {
			to = toAccountAddr
			amount = amountVal
			tokenAddr = tx.To().Hex()
		}

		transactions = append(transactions, &types.Transaction{
			BlockNumber:  block.Number(),
			BlockHash:    block.Hash().Hex(),
			Hash:         tx.Hash().Hex(),
			From:         sender.Hex(),
			To:           to,
			Amount:       amount,
			TokenAddress: tokenAddr,
			IsToken:      isERC20,
			// GasPrice:     tx.GasPrice(),
			// Gas:          big.NewInt(int64(tx.Gas())),
			Nonce: tx.Nonce(),
		})

	}
	return transactions, blockDTO, nil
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

func (e *ETHClient) checkAndParseERC20InputData2(inputData string) (bool, string, *big.Int, error) {
	// 10 + 64 + 64
	if len(inputData) < 138 {
		return false, "", nil, nil
	}
	transferMethod, ok := e.ierc20ABI.Methods["transfer"]
	if !ok {
		return false, "", nil, fmt.Errorf("transfer method not found")
	}
	// 10
	selectorLen := len(transferMethod.ID)
	selector := inputData[:selectorLen]
	if selector != string(transferMethod.ID) {
		return false, "", nil, nil
	}
	paramsHex := inputData[selectorLen:]
	params, err := transferMethod.Inputs.Unpack(common.Hex2Bytes(paramsHex))
	if err != nil {
		return false, "", nil, fmt.Errorf("unpack transfer err: %v", err)
	}
	toAddr, ok := params[0].(common.Address)
	if !ok {
		return false, "", nil, fmt.Errorf("invalid to address type %v", params[0])
	}
	amount, ok := params[1].(*big.Int)
	if !ok {
		return false, "", nil, fmt.Errorf("invalid amount type %v", params[1])
	}

	return true, toAddr.Hex(), amount, nil
}

// GetTransactionReceipt implements IChainRpcClient.
func (e *ETHClient) GetTransactionReceipt(ctx context.Context, txHash string) (*types.TransactionConfirmed, error) {
	receipt, err := e.client.TransactionReceipt(ctx, common.HexToHash(txHash))
	if err != nil {
		return nil, err
	}
	jsb, err := receipt.MarshalJSON()
	if err != nil {
		return nil, err
	}
	logc.Infof(ctx, "TransactionReceipt: %v", string(jsb))

	return &types.TransactionConfirmed{
		BlockNumber:       receipt.BlockNumber,
		BlockHash:         receipt.BlockHash.Hex(),
		Hash:              txHash,
		Status:            uint(receipt.Status),
		GasUsed:           big.NewInt(int64(receipt.GasUsed)),
		EffectiveGasPrice: receipt.EffectiveGasPrice,
	}, nil
}

func (e *ETHClient) GetFeeInfo(ctx context.Context) (*types.FeeInfo, error) {
	suggestGasPrice, err := e.client.SuggestGasPrice(ctx)
	if err != nil {
		logc.Errorf(ctx, "SuggestGasPrice err: %v", err)
		return nil, err
	}
	suggestGasTipCap, err := e.client.SuggestGasTipCap(ctx)
	if err != nil {
		logc.Errorf(ctx, "SuggestGasTipCap err: %v", err)
		return nil, err
	}

	var lowMultiple float32 = 1
	var mediumMultiple float32 = 1.5
	var highMultiple float32 = 2
	feeInfo := &types.FeeInfo{
		SuggestGasPrice:  suggestGasPrice,
		SuggestGasTipCap: suggestGasTipCap,
		MaxFeePerGas:     big.NewInt(0).Mul(suggestGasPrice, big.NewInt(2)),
		GasTipCapWithLevels: &types.GasTipCapWithLevels{
			Low:            MulFloatAndBigInt(float64(lowMultiple), suggestGasTipCap),
			Medium:         MulFloatAndBigInt(float64(mediumMultiple), suggestGasTipCap),
			High:           MulFloatAndBigInt(float64(highMultiple), suggestGasTipCap),
			LowMultiple:    lowMultiple,
			MediumMultiple: mediumMultiple,
			HighMultiple:   highMultiple,
		},
	}
	return feeInfo, nil
}

func (e *ETHClient) GetGasLimit(ctx context.Context, tokenAddress string) (uint64, error) {
	if len(tokenAddress) == 0 {
		return 21000, nil
	} else {
		if tokenAddress == "0x0000000000000000000000000000000000000000" {
			return 21000, nil
		} else {
			// todo
			return 200000, nil
		}
	}

}

func (e *ETHClient) BuildRawTx(ctx context.Context, txParam types.TransactionDTO) (string, error) {
	chainID, err := e.client.NetworkID(ctx)
	if err != nil {
		logc.Errorf(ctx, "NetworkID err %v", err)
		return "", err
	}
	to := common.HexToAddress(txParam.ToAddress)
	var dataBytes []byte
	var value *big.Int

	if !utils.IsNativeToken(txParam.TokenAddress) {
		to = common.HexToAddress(txParam.TokenAddress)
		dataBytes, err = e.buildErc20Data2(to, txParam.Amount)
		if err != nil {
			logc.Errorf(ctx, "buildErc20Data2 err %v", err)
			return "", err
		}
		value = big.NewInt(0)
	} else {
		value = txParam.Amount
	}
	dTx := &ethtypes.DynamicFeeTx{
		ChainID:   chainID,
		Nonce:     txParam.Nonce,
		To:        &to,
		Value:     value,
		GasTipCap: txParam.MaxPriorityFeePerGas,
		GasFeeCap: txParam.MaxFeePerGas,
		Data:      dataBytes,
		Gas:       uint64(txParam.GasLimit),
	}
	txBytes, err := rlp.EncodeToBytes(dTx)
	if err != nil {
		logc.Errorf(ctx, "EncodeToBytes err %v", err)
		return "", err
	}

	rawTxHex := hex.EncodeToString(txBytes)
	return rawTxHex, nil

}

func (e *ETHClient) BuildSignedRawTx(ctx context.Context, rawTxHex string, sigHex string) (txWithSigHex string, txHash string, err error) {
	chainID, err := e.client.NetworkID(ctx)
	if err != nil {
		logc.Errorf(ctx, "NetworkID err %v", err)
		return "", "", err
	}
	tx := new(ethtypes.Transaction)
	rawTxBytes, err := hex.DecodeString(rawTxHex)
	if err != nil {
		logc.Errorf(ctx, "DecodeString err %v", err)
		return "", "", err
	}
	err = rlp.DecodeBytes(rawTxBytes, &tx)
	if err != nil {
		logc.Errorf(ctx, "DecodeBytes err %v", err)
		return "", "", err
	}
	sigBytes, err := hex.DecodeString(sigHex)
	if err != nil {
		logc.Errorf(ctx, "DecodeString err %v", err)
		return "", "", err
	}
	signedTx, err := tx.WithSignature(ethtypes.LatestSignerForChainID(chainID), sigBytes)
	if err != nil {
		logc.Errorf(ctx, "WithSignature err %v", err)
		return "", "", err
	}

	signedTxBytes, err := rlp.EncodeToBytes(signedTx)
	if err != nil {
		logc.Errorf(ctx, "EncodeToBytes err %v", err)
		return "", "", err
	}
	return hex.EncodeToString(signedTxBytes), signedTx.Hash().Hex(), nil
}

func (e *ETHClient) buildErc20Data(toAddress common.Address, amount *big.Int) []byte {
	var data []byte

	transferFnSignature := []byte("transfer(address,uint256)")
	hash := crypto.Keccak256Hash(transferFnSignature)
	methodId := hash[:4]
	dataAddress := common.LeftPadBytes(toAddress.Bytes(), 32)
	dataAmount := common.LeftPadBytes(amount.Bytes(), 32)

	data = append(data, methodId...)
	data = append(data, dataAddress...)
	data = append(data, dataAmount...)

	return data
}
func (e *ETHClient) buildErc20Data2(toAddress common.Address, amount *big.Int) ([]byte, error) {
	data, err := e.ierc20ABI.Pack("transfer", toAddress, amount)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func (e *ETHClient) SendTransaction(ctx context.Context, rawTxWithSigHex string) (string, error) {
	txToBeSent := new(ethtypes.Transaction)
	rawTxBytes, err := hex.DecodeString(rawTxWithSigHex)
	if err != nil {
		logc.Errorf(ctx, "DecodeString err %v", err)
		return "", err
	}
	err = rlp.DecodeBytes(rawTxBytes, &txToBeSent)
	if err != nil {
		logc.Errorf(ctx, "DecodeBytes err %v", err)
		return "", err
	}
	js, er := txToBeSent.MarshalJSON()
	if er != nil {
		logc.Errorf(ctx, "SendTransaction MarshalJSON err:%v", err)
	} else {
		logc.Infof(ctx, "SendTransaction txToBeSent: %s", js)
	}

	err = e.client.SendTransaction(ctx, txToBeSent)
	if err != nil {
		logc.Errorf(ctx, "SendTransaction err %v", err)
		return "", err
	}
	return txToBeSent.Hash().Hex(), nil
}

// EncodePublicKeyToAddress converts a public key to an Ethereum address
func (e *ETHClient) EncodePublicKeyToAddress(ctx context.Context, publicKey string) (string, error) {

	pubKeyBytes, err := hexutil.Decode(publicKey)
	if err != nil {
		logc.Errorf(ctx, "Decode String err %v", err)
		return "", err
	}
	var pubKey *ecdsa.PublicKey
	pubKey, err = crypto.UnmarshalPubkey(pubKeyBytes)
	if err != nil {
		logc.Errorf(ctx, "UnmarshalPubkey err %v", err)
		return "", err
	}

	// Convert the public key to an Ethereum address
	address := crypto.PubkeyToAddress(*pubKey).Hex()

	return address, nil
}

// GetAccountNextNonce gets the maximum nonce for the given address
func (e *ETHClient) GetAccountNextNonce(ctx context.Context, address string) (uint64, error) {
	nonce, err := e.client.PendingNonceAt(ctx, common.HexToAddress(address))
	if err != nil {
		logc.Errorf(ctx, "PendingNonceAt err: %v", err)
		return 0, err
	}
	return nonce, nil
}

// aaa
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

// GetTokenName 实现ERC20token名称查询
func (e *ETHClient) GetTokenName(ctx context.Context, tokenAddress string) (string, error) {
	if utils.IsNativeToken(tokenAddress) {
		return "Ethereum", nil
	}

	contract, err := token.NewToken(common.HexToAddress(tokenAddress), e.client)
	if err != nil {
		logc.Errorf(ctx, "NewToken error: %v", err)
		return "", err
	}

	name, err := contract.Name(nil)
	if err != nil {
		logc.Errorf(ctx, "Name call error: %v", err)
		return "", err
	}
	return name, nil
}

// GetTokenSymbol 实现ERC20token符号查询
func (e *ETHClient) GetTokenSymbol(ctx context.Context, tokenAddress string) (string, error) {
	if utils.IsNativeToken(tokenAddress) {
		return "ETH", nil
	}

	contract, err := token.NewToken(common.HexToAddress(tokenAddress), e.client)
	if err != nil {
		logc.Errorf(ctx, "NewToken error: %v", err)
		return "", err
	}

	symbol, err := contract.Symbol(nil)
	if err != nil {
		logc.Errorf(ctx, "Symbol call error: %v", err)
		return "", err
	}
	return symbol, nil
}

// GetTokenDecimals 实现ERC20token精度查询
func (e *ETHClient) GetTokenDecimals(ctx context.Context, tokenAddress string) (uint8, error) {
	if utils.IsNativeToken(tokenAddress) {
		return 18, nil
	}

	contract, err := token.NewToken(common.HexToAddress(tokenAddress), e.client)
	if err != nil {
		logc.Errorf(ctx, "NewToken error: %v", err)
		return 0, err
	}

	decimals, err := contract.Decimals(nil)
	if err != nil {
		logc.Errorf(ctx, "Decimals call error: %v", err)
		return 0, err
	}
	return decimals, nil
}
