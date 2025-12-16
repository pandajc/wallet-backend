package chainrpc

import (
	"context"
	"encoding/hex"
	"fmt"
	"math/big"
	"testing"
	"wallet-backend/service/wallet-svr/internal/config"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"

	"github.com/ethereum/go-ethereum/common"
	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/ethereum/go-ethereum/rlp"
	"github.com/stretchr/testify/assert"
)

var (

	// from := "0x334A3083B47B1D645dc29EA9C69999C4b4f587f3"
	// privateKeyStr := "378d3773ff5183988cd8041078328f314cd9ce856b1e4dd38a0e12b1752470bc"

	// anvil 9 号
	from          = "0xa0Ee7A142d267C1f36714E4a8F75612F20a79720"
	privateKeyStr = "2a871d0798f97d79848a013d4936a73bf4cc922c825d33c1cf7073dff6d409c6"
	to            = "0xa0Ee7A142d267C1f36714E4a8F75612F20a79720"
)

func TestEthClient(t *testing.T) {

	ethClient := newETHClient(context.Background(), &svc.ServiceContext{
		Config: &config.Config{
			Chain: config.ChainConfig{
				ChainRpcUrls: []string{"http://127.0.0.1:8545"},
			},
		},
	})

	ctx := context.Background()
	blockNumber, err := ethClient.GetBlockNum(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Log(blockNumber)

	balance, err := ethClient.GetBalance(ctx, from, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("before from balance: %s", balance)
	nonce, err := ethClient.GetAccountNextNonce(ctx, from)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("nonce: %d", nonce)

	rawTx, err := ethClient.BuildRawTx(ctx, types.TransactionDTO{
		FromAddress:          from,
		ToAddress:            to,
		Amount:               big.NewInt(89889),
		Nonce:                nonce,
		MaxFeePerGas:         big.NewInt(4_000_000_000),
		MaxPriorityFeePerGas: big.NewInt(2_000_000_000),
		GasLimit:             21000,
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(rawTx)
	txWithSigHex, err := Sign(ctx, privateKeyStr, rawTx)
	if err != nil {
		t.Fatal(err)
	}

	// 发送交易
	hash, err := ethClient.SendTransaction(ctx, txWithSigHex, []string{})

	if err != nil {
		t.Fatal(err)
	}
	t.Log(hash)

}
func Sign(ctx context.Context, privateKeyStr, data string) (string, error) {
	rawTxBytes, err := hex.DecodeString(data)
	if err != nil {

		return "", err
	}
	dt := &ethtypes.DynamicFeeTx{}
	err = rlp.DecodeBytes(rawTxBytes, dt)
	if err != nil {

		return "", err
	}
	dynamicFeeTx := ethtypes.NewTx(dt)
	privateKey, err := crypto.HexToECDSA(privateKeyStr)
	if err != nil {

		return "", fmt.Errorf("failed to parse private key: %w", err)
	}

	// signedTx, err := ethtypes.SignTx(dynamicFeeTx, ethtypes.LatestSignerForChainID(dt.ChainID), privateKey)
	signedTx, err := ethtypes.SignTx(dynamicFeeTx, ethtypes.LatestSignerForChainID(big.NewInt(31337)), privateKey)
	if err != nil {

		return "", fmt.Errorf("failed to sign transaction: %w", err)
	}
	signedTxBytes, err := rlp.EncodeToBytes(signedTx)
	if err != nil {

		return "", err
	}
	return hex.EncodeToString(signedTxBytes), nil
}

func TestOfficialSendTransaction(t *testing.T) {

	cl, err := ethclient.Dial("http://127.0.0.1:8545")

	if err != nil {
		t.Errorf("ethclient.Dial err: %v", err)
		panic(err)
	}
	var (
		sk       = crypto.ToECDSAUnsafe(common.FromHex(privateKeyStr))
		toAddr   = common.HexToAddress(to)
		value    = new(big.Int).Mul(big.NewInt(1), big.NewInt(89889))
		sender   = common.HexToAddress(from)
		gasLimit = uint64(21000)
	)
	// Retrieve the chainid (needed for signer)
	chainid, err := cl.ChainID(context.Background())
	if err != nil {
		t.Errorf("cl.ChainID err: %v", err)
	}
	// Retrieve the pending nonce
	nonce, err := cl.PendingNonceAt(context.Background(), sender)
	if err != nil {
		t.Errorf("cl.PendingNonceAt err: %v", err)
	}
	// // Get suggested gas price
	// tipCap, err := cl.SuggestGasTipCap(context.Background())
	// if err != nil {
	// 	t.Errorf("cl.SuggestGasTipCap err: %v", err)
	// 	return err
	// }
	// feeCap, err := cl.SuggestGasPrice(context.Background())
	// if err != nil {
	// 	t.Errorf("cl.SuggestGasPrice err: %v", err)
	// 	return err
	// }
	// Create a new transaction
	// MaxFeePerGas:         big.NewInt(4_000_000_000),
	// MaxPriorityFeePerGas: big.NewInt(2_000_000_000),
	tx := ethtypes.NewTx(
		&ethtypes.DynamicFeeTx{
			ChainID:   chainid,
			Nonce:     nonce,
			GasTipCap: big.NewInt(2_000_000_000),
			GasFeeCap: big.NewInt(4_000_000_000),
			Gas:       gasLimit,
			To:        &toAddr,
			Value:     value,
			Data:      nil,
		})
	txJSON, err := tx.MarshalJSON()
	if err != nil {
		t.Errorf("tx.MarshalJSON err: %v", err)
	}
	t.Logf("tx: %v", string(txJSON))

	// Sign the transaction using our keys
	signedTx, err := ethtypes.SignTx(tx, ethtypes.LatestSignerForChainID(chainid), sk)
	if err != nil {
		t.Errorf("ethtypes.SignTx err: %v", err)
	}
	signedTxJson, err := signedTx.MarshalJSON()
	if err != nil {
		t.Errorf("signedTx.MarshalJSON err: %v", err)

	}
	t.Logf("signedTx: %v", string(signedTxJson))
	t.Logf("hash: %v", signedTx.Hash())

	// Send the transaction to our node
	err = cl.SendTransaction(context.Background(), signedTx)
	if err != nil {
		t.Errorf("cl.SendTransaction err: %v", err)

	}
}

func TestData(t *testing.T) {
	ethClient := newETHClient(context.Background(), &svc.ServiceContext{
		Config: &config.Config{
			Chain: config.ChainConfig{
				ChainRpcUrls: []string{"http://127.0.0.1:8545"},
			},
		},
	})
	to := "0xa0Ee7A142d267C1f36714E4a8F75612F20a79720"
	amount := big.NewInt(1)

	var ec *ETHClient = ethClient.(*ETHClient)
	data := ec.buildErc20Data(common.HexToAddress(to), amount)
	t.Logf("buildErc20Data data: %v", hex.EncodeToString(data))
	funcStr := "transfer(address,uint256)"
	funcName := "transfer"

	transferFnSignature := []byte(funcStr)
	hash := crypto.Keccak256Hash(transferFnSignature)
	methodId := hash[:4]

	t.Logf("methodId %s", hex.EncodeToString(methodId))

	transferMethodID := ec.ierc20ABI.Methods[funcName].ID
	t.Logf("transferMethodID: %v", hex.EncodeToString(transferMethodID))

	assert.Equal(t, transferMethodID, methodId)
	assert.Equal(t, ec.ierc20ABI.Methods[funcName].Name, funcName)

	data2, err := ec.ierc20ABI.Pack(funcName, common.HexToAddress(to), amount)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("Pack ret data: %v", hex.EncodeToString(data2))

	assert.Equal(t, data, data2)

}
