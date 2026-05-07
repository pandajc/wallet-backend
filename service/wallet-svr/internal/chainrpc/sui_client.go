package chainrpc

import (
	"context"
	"encoding/hex"
	"fmt"
	"math/big"
	"strconv"
	"strings"
	"wallet-backend/internal/errs"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"

	"github.com/block-vision/sui-go-sdk/common/keypair"
	"github.com/block-vision/sui-go-sdk/models"
	"github.com/block-vision/sui-go-sdk/mystenbcs"
	"github.com/block-vision/sui-go-sdk/signer"
	"github.com/block-vision/sui-go-sdk/sui"
	"github.com/block-vision/sui-go-sdk/transaction"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/mr-tron/base58"
	"github.com/zeromicro/go-zero/core/logc"
	"golang.org/x/crypto/blake2b"
)

type SuiClient struct {
	svcCtx *svc.ServiceContext
	client sui.ISuiAPI
}

func newSuiClient(ctx context.Context, svcCtx *svc.ServiceContext) IChainRpcClient {
	rpcUrl := svcCtx.Config.Chain.ChainRpcUrls[0]
	// "https://sui-testnet-endpoint.blockvision.org"
	client := sui.NewSuiClient(rpcUrl)
	return &SuiClient{svcCtx: svcCtx, client: client}
}

const (
	SuiNativeTokenCoinType = "0x2::sui::SUI"
)

func (s *SuiClient) IsNativeToken(coinType string) bool {
	return len(coinType) == 0 || coinType == SuiNativeTokenCoinType ||
		coinType == "0x0000000000000000000000000000000000000000000000000000000000000002::sui::SUI"
}

// GetBalance implements IChainRpcClient.
func (s *SuiClient) GetBalance(ctx context.Context, address, tokenAddress string) (*big.Int, error) {
	coinType := s.tokenAddress2CoinType(tokenAddress)
	balance, err := s.client.SuiXGetBalance(ctx, models.SuiXGetBalanceRequest{
		Owner:    address,
		CoinType: coinType,
	})
	if err != nil {
		logc.Errorf(ctx, "SuiXGetBalance err: %v", err)
		return nil, err
	}
	totalBalance, ok := new(big.Int).SetString(balance.TotalBalance, 10)
	if !ok {
		logc.Errorf(ctx, "balance.TotalBalance SetString err: %v, total: %v", err, balance.TotalBalance)
		return nil, err
	}
	return totalBalance, nil

}

func (s *SuiClient) tokenAddress2CoinType(tokenAddress string) string {
	var coinType string
	if s.IsNativeToken(tokenAddress) {
		coinType = SuiNativeTokenCoinType
	} else {
		coinType = tokenAddress
	}
	return coinType
}

// GetBlockNum implements IChainRpcClient.
func (s *SuiClient) GetBlockNum(ctx context.Context) (int64, error) {
	num, err := s.client.SuiGetLatestCheckpointSequenceNumber(ctx)
	if err != nil {
		logc.Errorf(ctx, "SuiGetLatestCheckpointSequenceNumber err: %v", err)
		return 0, err
	}
	return int64(num), nil
}

// GetTransactionsByBlockNum implements IChainRpcClient.
func (s *SuiClient) GetTransactionsByBlockNum(ctx context.Context, blockNum *big.Int) ([]*types.Transaction, *types.Block, error) {
	checkpoint, err := s.client.SuiGetCheckpoint(ctx, models.SuiGetCheckpointRequest{
		CheckpointID: blockNum.String(),
	})
	if err != nil {
		logc.Errorf(ctx, "SuiGetCheckpoint err: %v", err)
		return nil, nil, err
	}
	seqNum, suc := big.NewInt(0).SetString(checkpoint.SequenceNumber, 10)
	if !suc {
		logc.Errorf(ctx, "invalid sequence number %v", checkpoint.SequenceNumber)
		return nil, nil, fmt.Errorf("invalid sequence number %v", checkpoint.SequenceNumber)
	}
	var digests []string
	for _, tx := range checkpoint.Transactions {
		digests = append(digests, tx)
	}
	tbrs, err := s.client.SuiMultiGetTransactionBlocks(ctx, models.SuiMultiGetTransactionBlocksRequest{
		Digests: digests,
		Options: models.SuiTransactionBlockOptions{
			ShowInput:          true,
			ShowRawInput:       true,
			ShowEffects:        true,
			ShowEvents:         true,
			ShowObjectChanges:  true,
			ShowBalanceChanges: true,
		},
	})
	if err != nil {
		logc.Errorf(ctx, "SuiMultiGetTransactionBlocks err: %v", err)
		return nil, nil, err
	}

	var transactions []*types.Transaction

	for _, tbr := range tbrs {
		transferInfo := s.checkAndBuildTransferInfo(ctx, tbr)
		if !transferInfo.IsExpectedTx {
			continue
		}
		// 兼容系统内的规则，库里原生token的地址为空
		transaction := s.setRetTxFields(transferInfo, tbr)
		transaction.BlockHash = checkpoint.Digest
		transaction.BlockNumber = seqNum
		transactions = append(transactions, transaction)
	}

	timestampMs, err := strconv.ParseInt(checkpoint.TimestampMs, 10, 64)
	if err != nil {
		logc.Errorf(ctx, "failed to parse timestamp: %v err: %v", checkpoint.TimestampMs, err)
		return nil, nil, err
	}
	return transactions, &types.Block{
		BlockNumber: seqNum,
		BlockHash:   checkpoint.Digest,
		ParentHash:  checkpoint.PreviousDigest,
		Timestamp:   timestampMs,
	}, nil
}

func (s *SuiClient) extractTxStatus(tbr *models.SuiTransactionBlockResponse) (uint, string) {
	var (
		status    = 0
		failedMsg = ""
	)
	if tbr.Effects.Status.Status == "success" {
		status = 1
	} else {
		failedMsg = tbr.Effects.Status.Error
	}
	return uint(status), failedMsg
}

func (s *SuiClient) setRetTxFields(transferInfo *TransferInfo, tbr *models.SuiTransactionBlockResponse) *types.Transaction {

	status, failedMsg := s.extractTxStatus(tbr)
	tokenAddress := ""
	if transferInfo.CointType != SuiNativeTokenCoinType {
		tokenAddress = transferInfo.CointType
	}
	transaction := &types.Transaction{
		Hash:         tbr.Digest,
		From:         transferInfo.From,
		To:           transferInfo.To,
		Amount:       transferInfo.Amount,
		IsToken:      transferInfo.IsToken,
		TokenAddress: tokenAddress,
		Status:       status,
		FailedMsg:    failedMsg,
	}
	return transaction
}

type TransferInfo struct {
	Digest       string
	IsExpectedTx bool
	IsToken      bool
	CointType    string
	Amount       *big.Int
	From         string
	To           string
}

func (s *SuiClient) checkAndBuildTransferInfo(ctx context.Context, tbr *models.SuiTransactionBlockResponse) *TransferInfo {
	transferInfo := &TransferInfo{
		Digest: tbr.Digest,
	}

	objChangeCount := len(tbr.ObjectChanges)
	objectTypeCountMap := make(map[string]int)
	coinObjectTypePrefix := "0x2::coin::Coin<"
	for _, oc := range tbr.ObjectChanges {
		objectType := oc.ObjectType
		if !strings.HasPrefix(objectType, coinObjectTypePrefix) {
			// 有掺杂的其他类型对象，不是预期的转账交易
			return transferInfo
		}
		objectTypeCountMap[objectType] = objectTypeCountMap[objectType] + 1
	}
	suiObjectTypeStr := "0x2::coin::Coin<0x2::sui::SUI>"
	if objChangeCount == 2 && len(objectTypeCountMap) == 1 && objectTypeCountMap[suiObjectTypeStr] == objChangeCount {
		// native token
		// 只有2个对象变动，并且都是sui
		transferInfo.CointType = SuiNativeTokenCoinType
	} else if objChangeCount == 3 && len(objectTypeCountMap) == 2 && objectTypeCountMap[suiObjectTypeStr] == 1 {
		// token
		// 有3个对象变动，只有2种objectType，包含1个sui对象，2个token对象，sui为gas变动，token是转移
		for objectType := range objectTypeCountMap {
			if objectType != suiObjectTypeStr {
				// 0x2::coin::Coin<0xdba34672e30cb065b1f93e3ab55318768fd6fef66c15942c9f7cb846e2f900e7::usdc::USDC>
				coinType := strings.TrimRight(strings.TrimLeft(objectType, coinObjectTypePrefix), ">")
				transferInfo.IsToken = true
				transferInfo.CointType = coinType
			}
		}
	} else {
		return transferInfo
	}
	if len(transferInfo.CointType) == 0 {
		return transferInfo
	}
	to, amount, err := s.extractAddressAndAmountFromInputs(tbr.Transaction.Data.Transaction.Inputs)
	if err != nil {
		logc.Errorf(ctx, "extractAddressAndAmountFromInputs err: %v", err)
		return transferInfo
	}
	transferInfo.IsExpectedTx = true
	transferInfo.Amount = amount
	transferInfo.To = to
	transferInfo.From = tbr.Transaction.Data.Sender
	return transferInfo
}

func (s *SuiClient) extractAddressAndAmountFromInputs(inputs []models.SuiCallArg) (
	to string, amount *big.Int, err error) {
	if len(inputs) >= 2 && len(inputs) <= 3 {
		return "", nil, fmt.Errorf("inputs length must be 2-3, but got %v", len(inputs))
	}
	for _, input := range inputs {
		if input["type"] != "pure" {
			return "", nil, fmt.Errorf("type must be pure, but got %v", input["type"])
		}
		valueType, ok := input["valueType"].(string)
		if !ok {
			return "", nil, fmt.Errorf("valueType is %v, convert string failed", input["valueType"])
		}
		switch valueType {
		case "address":
			to, ok = input["value"].(string)
			if !ok {
				return "", nil, fmt.Errorf("address value is %v, convert string failed", input["value"])
			}
		case "u64":
			totalStr, ok := input["value"].(string)
			if !ok {
				return "", nil, fmt.Errorf("u64 value is %v, convert string failed", input["value"])
			}
			amount, ok = big.NewInt(0).SetString(totalStr, 10)
			if !ok {
				return "", nil, fmt.Errorf("u64 value is %v, convert big.Int failed", input["value"])
			}
		default:
			return "", nil, fmt.Errorf("valueType must be address or u64, but got %v", valueType)
		}
	}

	return to, amount, nil
}

// GetTransactionReceipt implements IChainRpcClient.
func (s *SuiClient) GetTransactionReceipt(ctx context.Context, hash string) (*types.TransactionConfirmed, error) {
	tbr, err := s.client.SuiGetTransactionBlock(ctx, models.SuiGetTransactionBlockRequest{
		Digest: hash,
		Options: models.SuiTransactionBlockOptions{
			ShowInput:          true,
			ShowRawInput:       true,
			ShowEffects:        true,
			ShowEvents:         true,
			ShowObjectChanges:  true,
			ShowBalanceChanges: true,
		},
	})
	if err != nil {
		logc.Errorf(ctx, "SuiGetTransactionBlock err: %v", err)
		return nil, err
	}
	status, failedMsg := s.extractTxStatus(&tbr)
	blockNum, ok := big.NewInt(0).SetString(tbr.Checkpoint, 10)
	if !ok {
		logc.Errorf(ctx, "SetString checkpoint %v failed", tbr.Checkpoint)
		return nil, fmt.Errorf("SetString checkpoint %v failed", tbr.Checkpoint)
	}
	// todo gasUsed 补充
	transactionConfirmed := &types.TransactionConfirmed{
		Hash:        tbr.Digest,
		Status:      status,
		FailedMsg:   failedMsg,
		BlockNumber: blockNum,
	}

	return transactionConfirmed, nil
}

// GetFeeInfo implements IChainRpcClient.
func (s *SuiClient) GetFeeInfo(ctx context.Context) (*types.FeeInfo, error) {
	return nil, nil
}

// GetGasLimit implements IChainRpcClient.
func (s *SuiClient) GetGasLimit(ctx context.Context, tokenAddress string) (uint64, error) {
	return 0, nil
}

func (s *SuiClient) GetCoinsByCondition(ctx context.Context, owner, coinType string,
	maxCount uint64, filterFunc func(coin models.CoinData) bool) ([]*models.CoinData, error) {
	limit := maxCount
	maxLimitForReq := uint64(20)
	if maxCount > maxLimitForReq {
		limit = maxLimitForReq
	}
	count := uint64(0)
	var nextCursor interface{}
	var coins []*models.CoinData
	for count < maxCount {
		resp, err := s.client.SuiXGetCoins(ctx, models.SuiXGetCoinsRequest{
			Owner:    owner,
			CoinType: coinType,
			Limit:    limit,
			Cursor:   nextCursor,
		})
		if err != nil {
			logc.Errorf(ctx, "SuiXGetCoins err: %v", err)
			return nil, err
		}
		for _, coin := range resp.Data {
			if filterFunc != nil && filterFunc(coin) {
				coins = append(coins, &coin)
				count++
			}
		}
		if !resp.HasNextPage {
			break
		}
		nextCursor = resp.NextCursor
	}

	return coins, nil
}

func (s *SuiClient) coin2ObjectRef(coin *models.CoinData) (*transaction.SuiObjectRef, error) {
	objRef, err := transaction.NewSuiObjectRef(
		models.SuiAddress(coin.CoinObjectId),
		coin.Version,
		models.ObjectDigest(coin.Digest))
	if err != nil {
		return nil, err
	}
	return objRef, nil
}

// BuildRawTx implements IChainRpcClient.
func (s *SuiClient) BuildRawTx(ctx context.Context, txParam types.TransactionDTO) (rawTx string, err error) {

	var (
		from          = txParam.FromAddress
		to            = txParam.ToAddress
		amount        = txParam.Amount
		coinType      = s.tokenAddress2CoinType(txParam.TokenAddress)
		isNativeToken = s.IsNativeToken(txParam.TokenAddress)
		tx            = transaction.NewTransaction()
		gasAmount     = big.NewInt(1000_000_000)
		totalAmount   = amount
	)

	tx.SetSender(models.SuiAddress(from))
	if isNativeToken {
		totalAmount = big.NewInt(0).Add(amount, gasAmount)
	}
	gasCoin, err := s.FindOneCointByMinBal(ctx, from, SuiNativeTokenCoinType, totalAmount)
	if err != nil {
		logc.Errorf(ctx, "FindOneCointByMinBal err: %v", err)
		return "", err
	}
	if gasCoin == nil {
		logc.Errorf(ctx, "Get nil gasCoin, owner: %v, coinType: %v, minBal: %v", from, SuiNativeTokenCoinType, totalAmount)
		return "", errs.ErrInsufficientBalance
	}
	gasRef, err := s.coin2ObjectRef(gasCoin)
	if err != nil {
		logc.Errorf(ctx, "coin2ObjectRef err: %v", err)
		return "", err
	}

	gasPrice, err := s.client.SuiXGetReferenceGasPrice(ctx)
	if err != nil {
		logc.Errorf(ctx, "SuiXGetReferenceGasPrice err: %v", err)
		return "", err
	}
	tx.SetGasPrice(gasPrice)
	tx.SetGasPayment([]transaction.SuiObjectRef{*gasRef})
	tx.SetGasBudgetIfNotSet(50000000)
	tx.SetGasOwner(models.SuiAddress(from))

	if isNativeToken {
		coin := tx.SplitCoins(transaction.Argument{
			GasCoin: tx.Gas(),
		}, []transaction.Argument{
			tx.Pure(amount.Uint64()),
		})
		tx.TransferObjects(
			[]transaction.Argument{coin},
			tx.Pure(to),
		)
	} else {
		enoughCoint, err := s.FindOneCointByMinBal(ctx, from, coinType, amount)
		if err != nil {
			logc.Errorf(ctx, "FindOneCointByMinBal err: %v", err)
			return "", err
		}
		coinRef, err := s.coin2ObjectRef(enoughCoint)
		if err != nil {
			logc.Errorf(ctx, "coin2ObjectRef err: %v", err)
			return "", err
		}
		obj := tx.Object(
			transaction.CallArg{
				Object: &transaction.ObjectArg{
					ImmOrOwnedObject: coinRef,
				},
			},
		)
		splitedCoin := tx.SplitCoins(
			obj,
			[]transaction.Argument{
				tx.Pure(amount.Uint64()),
			})
		tx.TransferObjects(
			[]transaction.Argument{splitedCoin},
			tx.Pure(to),
		)
	}

	bcsEncodedMsg, err := tx.Data.Marshal()
	if err != nil {
		logc.Errorf(ctx, "Marshal err: %v", err)
		return "", err
	}
	bcsBase64 := mystenbcs.ToBase64(bcsEncodedMsg)
	logc.Infof(ctx, "bcsBase64: %v", bcsBase64)

	return bcsBase64, nil
}

func (s *SuiClient) FindOneCointByMinBal(ctx context.Context, from string, coinType string, amount *big.Int) (
	*models.CoinData, error) {
	coins, err := s.GetCoinsByCondition(ctx, from, coinType, 1, func(coin models.CoinData) bool {
		balance, ok := big.NewInt(0).SetString(coin.Balance, 10)
		if !ok {
			logc.Errorf(ctx, "Convert bigInt failed, balance %v ", coin.Balance)
			return false
		}
		return balance.Cmp(amount) >= 0
	})
	if err != nil {
		logc.Errorf(ctx, "GetCoinsByCondition err: %v", err)
		return nil, err
	}
	if len(coins) == 0 {
		return nil, nil
	}
	return coins[0], nil
}

// BuildSignedRawTx implements IChainRpcClient.
func (s *SuiClient) BuildSignedRawTx(ctx context.Context, rawTx string, sig []string) (txWithSig interface{}, txHash string, err error) {
	req := models.SuiExecuteTransactionBlockRequest{
		TxBytes:   rawTx,
		Signature: sig,
		Options: models.SuiTransactionBlockOptions{
			ShowInput:          true,
			ShowRawInput:       true,
			ShowEffects:        true,
			ShowEvents:         true,
			ShowObjectChanges:  true,
			ShowBalanceChanges: true,
		},
		RequestType: "WaitForLocalExecution",
	}
	return req, "", nil
}

// SendTransaction implements IChainRpcClient.
func (s *SuiClient) SendTransaction(ctx context.Context, rawTxWithSig string, sig []string) (string, error) {
	req := models.SuiExecuteTransactionBlockRequest{
		TxBytes:   rawTxWithSig,
		Signature: sig,
		Options: models.SuiTransactionBlockOptions{
			ShowInput:          true,
			ShowRawInput:       true,
			ShowEffects:        true,
			ShowEvents:         true,
			ShowObjectChanges:  true,
			ShowBalanceChanges: true,
		},
		RequestType: "WaitForLocalExecution",
	}
	logc.Infof(ctx, "SuiExecuteTransactionBlock req: %v", req)
	resp, err := s.client.SuiExecuteTransactionBlock(ctx, req)
	if err != nil {
		logc.Errorf(ctx, "SuiExecuteTransactionBlock err: %v", err)
		return "", err
	}
	logc.Infof(ctx, "SuiExecuteTransactionBlock resp: %v", resp)
	return resp.Digest, nil
}

func (s *SuiClient) SuiDigest(txBytes []byte) (string, error) {
	hash := blake2b.Sum256(txBytes)
	return base58.Encode(hash[:]), nil
}

// EncodePublicKeyToAddress implements IChainRpcClient.
func (s *SuiClient) EncodePublicKeyToAddress(ctx context.Context, publicKey string) (string, error) {
	publicKeyBytes, err := hexutil.Decode(publicKey)
	if err != nil {
		logc.Errorf(ctx, "Decode publicKey %v failed: %v", publicKey, err)
		return "", err
	}
	tmp := []byte{byte(keypair.Ed25519Flag)}
	tmp = append(tmp, publicKeyBytes...)
	addrBytes := blake2b.Sum256(tmp)
	addr := "0x" + hex.EncodeToString(addrBytes[:])[:signer.AddressLength]
	return addr, nil
}

// GetAccountNextNonce implements IChainRpcClient.
func (s *SuiClient) GetAccountNextNonce(ctx context.Context, address string) (uint64, error) {
	return 0, nil
}

// GetTokenInfo implements IChainRpcClient.
func (s *SuiClient) GetTokenInfo(ctx context.Context, tokenAddress string) (*types.TokenInfo, error) {
	coinType := s.tokenAddress2CoinType(tokenAddress)
	metadata, err := s.client.SuiXGetCoinMetadata(ctx, models.SuiXGetCoinMetadataRequest{
		CoinType: coinType,
	})
	if err != nil {
		logc.Errorf(ctx, "SuiXGetCoinMetadata err: %v", err)
		return nil, err
	}
	return &types.TokenInfo{
		Name:     metadata.Name,
		Symbol:   metadata.Symbol,
		Decimals: uint8(metadata.Decimals),
	}, nil
}

// FindAtaByWalletAndTokenAddress implements IChainRpcClient.
func (s *SuiClient) FindAtaByWalletAndTokenAddress(ctx context.Context, account, tokenAddress string) (string, error) {
	return account, nil
}

// token
// {"digest":"359mYSPeKxckkd1u4atSRU3sJYwFYR9YHdqQx4qogGCS","transaction":{"data":{"messageVersion":"v1","transaction":{"kind":"ProgrammableTransaction","inputs":[{"type":"object","objectType":"immOrOwnedObject","objectId":"0x3cdb29e16c81cccc0c3779a6b4783e5c07fc832a200f82f645eb431e2c1ec259","version":"718386118","digest":"9dmMrxkWQeSeJRqPaPSw4RAD1ErAncnXajrqAgYnmPGk"},{"type":"pure","valueType":"u64","value":"139491118"},{"type":"pure","valueType":"address","value":"0x0000d015701f88367820edd845fb62a9df17a2b08a168e7e8da8fc7990680a87"}],"transactions":[{"SplitCoins":[{"Input":0},[{"Input":1}]]},{"TransferObjects":[[{"Result":0}],{"Input":2}]}]},"sender":"0x555560d08d14e8e443ba6cde80189a02e3bf22c62ce2573286bb67195fa90877","gasData":{"payment":[{"objectId":"0x8ec9f80dfe549217fabf0c577a847bb39d40a5b86c922646b9f317796113e0e6","version":718386118,"digest":"2mN1vnXZkXNCwWAwsKAG8juRrF7qzyCuhXNtxEq5Uawb"}],"owner":"0x555560d08d14e8e443ba6cde80189a02e3bf22c62ce2573286bb67195fa90877","price":"504","budget":"3331624"}},"txSignatures":["AH9E2PqhKNk6jw7oYSs0Scl7Tdj00Y8rZiIezTgXxSrsQ6qtLp8NgMkV65L995bFydP1CDWvVAJ+hT++dn6faganzTLb9Hfmsoh30h9hpT3jZVAHCVLJoBhKGRiXuidnzQ=="]},"rawTransaction":"AQAAAAAAAwEAPNsp4WyBzMwMN3mmtHg+XAf8gyogD4L2RetDHiwewlnGs9EqAAAAACCASI/recs9pVTxnvPXybwX8Z0FF0yDwSsg3Ft2Lsm5+QAILndQCAAAAAAAIAAA0BVwH4g2eCDt2EX7YqnfF6KwihaOfo2o/HmQaAqHAgIBAAABAQEAAQECAAABAgBVVWDQjRTo5EO6bN6AGJoC478ixiziVzKGu2cZX6kIdwGOyfgN/lSSF/q/DFd6hHuznUCluGySJka58xd5YRPg5saz0SoAAAAAIBo5AWCMyV+VuYs7O9MZIOp85mFPgCwUSwjSzfXpXKI6VVVg0I0U6ORDumzegBiaAuO/IsYs4lcyhrtnGV+pCHf4AQAAAAAAACjWMgAAAAAAAAFhAH9E2PqhKNk6jw7oYSs0Scl7Tdj00Y8rZiIezTgXxSrsQ6qtLp8NgMkV65L995bFydP1CDWvVAJ+hT++dn6faganzTLb9Hfmsoh30h9hpT3jZVAHCVLJoBhKGRiXuidnzQ==","effects":{"messageVersion":"v1","status":{"status":"success"},"executedEpoch":"975","gasUsed":{"computationCost":"504000","storageCost":"3632800","storageRebate":"2287296","nonRefundableStorageFee":"23104"},"modifiedAtVersions":[{"objectId":"0x3cdb29e16c81cccc0c3779a6b4783e5c07fc832a200f82f645eb431e2c1ec259","sequenceNumber":"718386118"},{"objectId":"0x8ec9f80dfe549217fabf0c577a847bb39d40a5b86c922646b9f317796113e0e6","sequenceNumber":"718386118"}],"transactionDigest":"359mYSPeKxckkd1u4atSRU3sJYwFYR9YHdqQx4qogGCS","created":[{"owner":{"AddressOwner":"0x0000d015701f88367820edd845fb62a9df17a2b08a168e7e8da8fc7990680a87"},"reference":{"objectId":"0x5d69b992be327402c1f5adbf33b06d44d3a7a7e305d8688f9cbccea3da12495d","version":718386119,"digest":"FErDDkBawQYcpVuBd2eAZCQFLb1k3pZqPKm7fsUArcsh"},"action":"created"}],"mutated":[{"owner":{"AddressOwner":"0x555560d08d14e8e443ba6cde80189a02e3bf22c62ce2573286bb67195fa90877"},"reference":{"objectId":"0x3cdb29e16c81cccc0c3779a6b4783e5c07fc832a200f82f645eb431e2c1ec259","version":718386119,"digest":"BPqFAwbGuTMmJuqWjp6TgHPgwh4v6FiKiksvUfPnjvi8"},"action":"mutated"},{"owner":{"AddressOwner":"0x555560d08d14e8e443ba6cde80189a02e3bf22c62ce2573286bb67195fa90877"},"reference":{"objectId":"0x8ec9f80dfe549217fabf0c577a847bb39d40a5b86c922646b9f317796113e0e6","version":718386119,"digest":"BNgSfreEzS4s6iYpuxBSkSPVCoYFSv8pTFnenqWKMskq"},"action":"mutated"}],"gasObject":{"owner":{"AddressOwner":"0x555560d08d14e8e443ba6cde80189a02e3bf22c62ce2573286bb67195fa90877"},"reference":{"objectId":"0x8ec9f80dfe549217fabf0c577a847bb39d40a5b86c922646b9f317796113e0e6","version":718386119,"digest":"BNgSfreEzS4s6iYpuxBSkSPVCoYFSv8pTFnenqWKMskq"}},"dependencies":["CK25E1x5o1kYqGinADVkJ3XFMz5bL2rSatcvzzpvwkXv"]},"events":[],"objectChanges":[{"type":"mutated","sender":"0x555560d08d14e8e443ba6cde80189a02e3bf22c62ce2573286bb67195fa90877","owner":{"AddressOwner":"0x555560d08d14e8e443ba6cde80189a02e3bf22c62ce2573286bb67195fa90877"},"objectType":"0x2::coin::Coin<0xdba34672e30cb065b1f93e3ab55318768fd6fef66c15942c9f7cb846e2f900e7::usdc::USDC>","objectId":"0x3cdb29e16c81cccc0c3779a6b4783e5c07fc832a200f82f645eb431e2c1ec259","version":"718386119","previousVersion":"718386118","digest":"BPqFAwbGuTMmJuqWjp6TgHPgwh4v6FiKiksvUfPnjvi8"},{"type":"mutated","sender":"0x555560d08d14e8e443ba6cde80189a02e3bf22c62ce2573286bb67195fa90877","owner":{"AddressOwner":"0x555560d08d14e8e443ba6cde80189a02e3bf22c62ce2573286bb67195fa90877"},"objectType":"0x2::coin::Coin<0x2::sui::SUI>","objectId":"0x8ec9f80dfe549217fabf0c577a847bb39d40a5b86c922646b9f317796113e0e6","version":"718386119","previousVersion":"718386118","digest":"BNgSfreEzS4s6iYpuxBSkSPVCoYFSv8pTFnenqWKMskq"},{"type":"created","sender":"0x555560d08d14e8e443ba6cde80189a02e3bf22c62ce2573286bb67195fa90877","owner":{"AddressOwner":"0x0000d015701f88367820edd845fb62a9df17a2b08a168e7e8da8fc7990680a87"},"objectType":"0x2::coin::Coin<0xdba34672e30cb065b1f93e3ab55318768fd6fef66c15942c9f7cb846e2f900e7::usdc::USDC>","objectId":"0x5d69b992be327402c1f5adbf33b06d44d3a7a7e305d8688f9cbccea3da12495d","version":"718386119","digest":"FErDDkBawQYcpVuBd2eAZCQFLb1k3pZqPKm7fsUArcsh"}],"balanceChanges":[{"owner":{"AddressOwner":"0x0000d015701f88367820edd845fb62a9df17a2b08a168e7e8da8fc7990680a87"},"coinType":"0xdba34672e30cb065b1f93e3ab55318768fd6fef66c15942c9f7cb846e2f900e7::usdc::USDC","amount":"139491118"},{"owner":{"AddressOwner":"0x555560d08d14e8e443ba6cde80189a02e3bf22c62ce2573286bb67195fa90877"},"coinType":"0x2::sui::SUI","amount":"-1849504"},{"owner":{"AddressOwner":"0x555560d08d14e8e443ba6cde80189a02e3bf22c62ce2573286bb67195fa90877"},"coinType":"0xdba34672e30cb065b1f93e3ab55318768fd6fef66c15942c9f7cb846e2f900e7::usdc::USDC","amount":"-139491118"}],"timestampMs":"1765643695278","checkpoint":"222684725"}
// native token
// {"digest":"6HyS3gu4HvU4XgnMmC7Hm28y6GrChiBFhaBbPJuJMipF","transaction":{"data":{"messageVersion":"v1","transaction":{"kind":"ProgrammableTransaction","inputs":[{"type":"pure","valueType":"u64","value":"59997024000"},{"type":"pure","valueType":"address","value":"0x0243946bbef4906a5c7b5aefcb6ec771fcced652cf6a80ea424b091c3c127a9d"}],"transactions":[{"SplitCoins":["GasCoin",[{"Input":0}]]},{"TransferObjects":[[{"Result":0}],{"Input":1}]}]},"sender":"0x60eb1a6bc219ecc54f38838189b0dd59d686cdac19f67811cc2c2c9cc8a9294c","gasData":{"payment":[{"objectId":"0xd0dc48ea74f7a7c1f2824ab15cd3bd2f9fc2bdbb66702b883498f9d7d0927802","version":718380206,"digest":"xjXZNtc3gxhAij5CScWKk5cAf6v3dk9dQuJzpyaq1QN"}],"owner":"0x60eb1a6bc219ecc54f38838189b0dd59d686cdac19f67811cc2c2c9cc8a9294c","price":"1000","budget":"2976000"}},"txSignatures":["AJ+iGtuXDf98Hi/rTsBQK1er3FtTBqBnx/jDGzd5yLgfccfE3tIiSkgaqJsT5YaJ14oZm4yQiH6xyXr7xY4QDgTQf3UU/N9KW7VdQu3WLshuHfYZ5ub+7tPFBb67L2DWMA=="]},"rawTransaction":"AQAAAAAAAgAIAO8Z+A0AAAAAIAJDlGu+9JBqXHta78tux3H8ztZSz2qA6kJLCRw8EnqdAgIAAQEAAAEBAgAAAQEAYOsaa8IZ7MVPOIOBibDdWdaGzawZ9ngRzCwsnMipKUwB0NxI6nT3p8HygkqxXNO9L5/CvbtmcCuINJj519CSeAKunNEqAAAAACAORwefp2EmCx+e38EYDkMXDOTnfPbIw7J4FN8fkY4oG2DrGmvCGezFTziDgYmw3VnWhs2sGfZ4EcwsLJzIqSlM6AMAAAAAAAAAaS0AAAAAAAABYQCfohrblw3/fB4v607AUCtXq9xbUwagZ8f4wxs3eci4H3HHxN7SIkpIGqibE+WGideKGZuMkIh+scl6+8WOEA4E0H91FPzfSlu1XULt1i7Ibh32Gebm/u7TxQW+uy9g1jA=","effects":{"messageVersion":"v1","status":{"status":"success"},"executedEpoch":"975","gasUsed":{"computationCost":"1000000","storageCost":"1976000","storageRebate":"978120","nonRefundableStorageFee":"9880"},"modifiedAtVersions":[{"objectId":"0xd0dc48ea74f7a7c1f2824ab15cd3bd2f9fc2bdbb66702b883498f9d7d0927802","sequenceNumber":"718380206"}],"transactionDigest":"6HyS3gu4HvU4XgnMmC7Hm28y6GrChiBFhaBbPJuJMipF","created":[{"owner":{"AddressOwner":"0x0243946bbef4906a5c7b5aefcb6ec771fcced652cf6a80ea424b091c3c127a9d"},"reference":{"objectId":"0x5081de93a7417c6e079c76625a641764bb306c30ed2fc8011f66a5d718b8cd14","version":718380207,"digest":"3knuKGfRzs1tC57Vn5AgtXRE7zYyVmbM3fkpdvzB5UtA"}}],"mutated":[{"owner":{"AddressOwner":"0x60eb1a6bc219ecc54f38838189b0dd59d686cdac19f67811cc2c2c9cc8a9294c"},"reference":{"objectId":"0xd0dc48ea74f7a7c1f2824ab15cd3bd2f9fc2bdbb66702b883498f9d7d0927802","version":718380207,"digest":"5k8fm4keqUJZ55K8q8RVNhfdszQ9fJgkzAjq7Can4wU8"}}],"gasObject":{"owner":{"AddressOwner":"0x60eb1a6bc219ecc54f38838189b0dd59d686cdac19f67811cc2c2c9cc8a9294c"},"reference":{"objectId":"0xd0dc48ea74f7a7c1f2824ab15cd3bd2f9fc2bdbb66702b883498f9d7d0927802","version":718380207,"digest":"5k8fm4keqUJZ55K8q8RVNhfdszQ9fJgkzAjq7Can4wU8"}},"dependencies":["AV7KFs9vAuCAbHT92fq8iB69m5nLukCFBzm36653DUrz"]},"events":[],"objectChanges":[{"type":"mutated","sender":"0x60eb1a6bc219ecc54f38838189b0dd59d686cdac19f67811cc2c2c9cc8a9294c","owner":{"AddressOwner":"0x60eb1a6bc219ecc54f38838189b0dd59d686cdac19f67811cc2c2c9cc8a9294c"},"objectType":"0x2::coin::Coin<0x2::sui::SUI>","objectId":"0xd0dc48ea74f7a7c1f2824ab15cd3bd2f9fc2bdbb66702b883498f9d7d0927802","version":"718380207","previousVersion":"718380206","digest":"5k8fm4keqUJZ55K8q8RVNhfdszQ9fJgkzAjq7Can4wU8"},{"type":"created","sender":"0x60eb1a6bc219ecc54f38838189b0dd59d686cdac19f67811cc2c2c9cc8a9294c","owner":{"AddressOwner":"0x0243946bbef4906a5c7b5aefcb6ec771fcced652cf6a80ea424b091c3c127a9d"},"objectType":"0x2::coin::Coin<0x2::sui::SUI>","objectId":"0x5081de93a7417c6e079c76625a641764bb306c30ed2fc8011f66a5d718b8cd14","version":"718380207","digest":"3knuKGfRzs1tC57Vn5AgtXRE7zYyVmbM3fkpdvzB5UtA"}],"balanceChanges":[{"owner":{"AddressOwner":"0x0243946bbef4906a5c7b5aefcb6ec771fcced652cf6a80ea424b091c3c127a9d"},"coinType":"0x2::sui::SUI","amount":"59997024000"},{"owner":{"AddressOwner":"0x60eb1a6bc219ecc54f38838189b0dd59d686cdac19f67811cc2c2c9cc8a9294c"},"coinType":"0x2::sui::SUI","amount":"-59999021880"}],"timestampMs":"1765643610953","checkpoint":"222684357"}
