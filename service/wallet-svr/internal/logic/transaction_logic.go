package logic

import (
	"context"
	"errors"
	"math/big"
	"time"
	"wallet-backend/internal/constants"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"

	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/logc"
)

type ITransactionLogic interface {
	CreateNoSignTransaction(ctx context.Context, tx *types.TransactionDTO) error
	BatchCreateNoSignTransaction(ctx context.Context, txs []*types.TransactionDTO) error
	Withdraw(ctx context.Context, withdrawAddress string, tokenAddress string, amount *big.Int) error
	UpdateRawTxStatusAndCreateTx(ctx context.Context,
		tx *types.Transaction, confirmed *types.TransactionConfirmed) (bool, error)
}

type TransactionLogic struct {
	svcCtx   *svc.ServiceContext
	chainRpc chainrpc.IChainRpcClient
	sigRpc   chainrpc.ISigRPCClient
}

func NewTransactionLogic(svcCtx *svc.ServiceContext, chainClient chainrpc.IChainRpcClient,
	sigRpcClient chainrpc.ISigRPCClient) ITransactionLogic {
	return &TransactionLogic{
		svcCtx:   svcCtx,
		chainRpc: chainClient,
		sigRpc:   sigRpcClient,
	}
}

func (l *TransactionLogic) CreateNoSignTransaction(ctx context.Context, tx *types.TransactionDTO) error {
	logc.Infof(ctx, "CreateNoSignTransaction tx: %v", tx)

	gasLimit, err := l.chainRpc.GetGasLimit(ctx, tx.TokenAddress)
	if err != nil {
		logc.Errorf(ctx, "GetGasLimit err: %v", err)
		return err
	}
	maxPriorityFeePerGas, maxFeePerGas, err := l.getFeeInfo(ctx, tx.TokenAddress)
	if err != nil {
		logc.Errorf(ctx, "getFeeInfo err: %v", err)
		return err
	}
	txRawModel := &model.TransactionRawTab{
		FromAddress:          tx.FromAddress,
		ToAddress:            tx.ToAddress,
		TokenAddress:         tx.TokenAddress,
		Amount:               decimal.NewFromBigInt(tx.Amount, 0),
		MaxFeePerGas:         decimal.NewFromBigInt(maxFeePerGas, 0),
		MaxPriorityFeePerGas: decimal.NewFromBigInt(maxPriorityFeePerGas, 0),
		GasLimit:             int32(gasLimit),
		Status:               string(constants.TxStatusCreateUnsigned),
		TxType:               string(tx.Txtype),
		CreateTime:           time.Now(),
	}
	logc.Infof(ctx, "CreateNoSignTransaction txRawModel: %v", txRawModel)
	return query.TransactionRawTab.WithContext(ctx).Create(txRawModel)
}

func (l *TransactionLogic) getFeeInfo(ctx context.Context, tokenAddress string) (
	maxPriorityFeePerGas *big.Int, maxFeePerGas *big.Int, err error) {
	feeInfo, err := l.chainRpc.GetFeeInfo(ctx)
	if err != nil {
		logc.Errorf(ctx, "GetFeeInfo err: %v", err)
		return nil, nil, err
	}
	if feeInfo == nil {
		return big.NewInt(0), big.NewInt(0), nil
	}
	return feeInfo.GasTipCapWithLevels.High, feeInfo.MaxFeePerGas, nil
}

func (l *TransactionLogic) UpdateRawTransaction(ctx context.Context, tx *model.TransactionRawTabPtr) error {
	// 参数校验：ID和Hash不能同时为空
	if tx.ID == nil && tx.Hash == nil {
		return errors.New("transaction id or hash is empty")
	}

	// 构建查询条件
	do := query.TransactionRawTab.WithContext(ctx)
	if tx.ID != nil {
		do = do.Where(query.TransactionRawTab.ID.Eq(*tx.ID))
	} else if tx.Hash != nil {
		do = do.Where(query.TransactionRawTab.Hash.Eq(*tx.Hash))
	}

	// 构建动态更新字段map
	updateMap := make(map[string]interface{})

	// 遍历所有指针字段，非空则加入更新
	if tx.FromAddress != nil {
		updateMap["from_address"] = *tx.FromAddress
	}
	if tx.ToAddress != nil {
		updateMap["to_address"] = *tx.ToAddress
	}
	if tx.TokenAddress != nil {
		updateMap["token_address"] = *tx.TokenAddress
	}
	if tx.Amount != nil {
		updateMap["amount"] = *tx.Amount
	}
	if tx.GasLimit != nil {
		updateMap["gas_limit"] = *tx.GasLimit
	}
	if tx.MaxFeePerGas != nil {
		updateMap["max_fee_per_gas"] = *tx.MaxFeePerGas
	}
	if tx.MaxPriorityFeePerGas != nil {
		updateMap["max_priority_fee_per_gas"] = *tx.MaxPriorityFeePerGas
	}
	if tx.TxSignHex != nil {
		updateMap["tx_sign_hex"] = *tx.TxSignHex
	}
	if tx.Status != nil {
		updateMap["status"] = *tx.Status
	}
	if tx.TxType != nil {
		updateMap["tx_type"] = *tx.TxType
	}
	if tx.BlockHash != nil {
		updateMap["block_hash"] = *tx.BlockHash
	}
	if tx.BlockNumber != nil {
		updateMap["block_number"] = *tx.BlockNumber
	}
	if tx.Hash != nil {
		updateMap["hash"] = *tx.Hash
	}

	// 强制更新时间戳为当前时间
	now := time.Now()
	updateMap["update_time"] = now

	// 执行动态更新
	_, err := do.Updates(updateMap)
	return err
}

func (l *TransactionLogic) CreateInternalTransaction(ctx context.Context, tx *types.TransactionDTO) error {
	if !constants.IsInternalTxType(tx.Txtype) {
		return errors.New("not internal txType")
	}
	return l.CreateNoSignTransaction(ctx, &types.TransactionDTO{
		Txtype:       tx.Txtype,
		FromAddress:  tx.FromAddress,
		ToAddress:    tx.ToAddress,
		TokenAddress: tx.TokenAddress,
		Amount:       tx.Amount,
	})
}

func (l *TransactionLogic) BatchCreateNoSignTransaction(ctx context.Context, txs []*types.TransactionDTO) error {
	if len(txs) == 0 {
		return nil
	}
	logc.Infof(ctx, "CreateNoSignTransactions txs: %v", txs)
	maxPriorityFeePerGas, maxFeePerGas, err := l.getFeeInfo(ctx, txs[0].TokenAddress)
	if err != nil {
		logc.Errorf(ctx, "getFeeInfo err: %v", err)
		return err
	}
	txRawModels := make([]*model.TransactionRawTab, 0, len(txs))
	for _, tx := range txs {
		gasLimit, err := l.chainRpc.GetGasLimit(ctx, tx.TokenAddress)
		if err != nil {
			logc.Errorf(ctx, "GetGasLimits err: %v", err)
			continue
		}

		txRawModel := &model.TransactionRawTab{
			FromAddress:          tx.FromAddress,
			ToAddress:            tx.ToAddress,
			TokenAddress:         tx.TokenAddress,
			Amount:               decimal.NewFromBigInt(tx.Amount, 0),
			MaxFeePerGas:         decimal.NewFromBigInt(maxFeePerGas, 0),
			MaxPriorityFeePerGas: decimal.NewFromBigInt(maxPriorityFeePerGas, 0),
			GasLimit:             int32(gasLimit),
			Status:               string(constants.TxStatusCreateUnsigned),
			TxType:               string(tx.Txtype),
			CreateTime:           time.Now(),
		}
		txRawModels = append(txRawModels, txRawModel)
		logc.Infof(ctx, "CreateNoSignTransactions txRawModel: %v", txRawModel)
	}

	return query.TransactionRawTab.WithContext(ctx).CreateInBatches(txRawModels, len(txRawModels))
}

func (l *TransactionLogic) GetRawTransaction(ctx context.Context, txID int64) (tx *model.TransactionRawTab, err error) {
	tx, err = query.TransactionRawTab.WithContext(ctx).Where(query.TransactionRawTab.ID.Eq(txID)).First()
	if err != nil {
		logc.Errorf(ctx, "GetRawTransaction err: %v", err)
		return nil, err
	}
	return tx, nil
}

func (l *TransactionLogic) SendRawTransaction(ctx context.Context, txID int64) error {
	tx, err := l.GetRawTransaction(ctx, txID)
	if err != nil {
		logc.Errorf(ctx, "GetRawTransaction err: %v", err)
		return err
	}
	if tx == nil {
		return errors.New("transaction not found")
	}
	// 获取账户下一个nonce
	nonce, err := l.chainRpc.GetAccountNextNonce(ctx, tx.FromAddress)
	if err != nil {
		logc.Errorf(ctx, "GetAccountNextNonce err: %v", err)
		return err
	}

	rawTxHex, err := l.chainRpc.BuildRawTx(ctx, types.TransactionDTO{
		FromAddress:  tx.FromAddress,
		ToAddress:    tx.ToAddress,
		TokenAddress: tx.TokenAddress,
		Amount:       tx.Amount.BigInt(),
		Nonce:        nonce,
		GasLimit:     int64(tx.GasLimit),
	})
	if err != nil {
		logc.Errorf(ctx, "BuildRawTx err: %v", err)
		return err
	}
	sigHex, err := l.sigRpc.Sign(ctx, constants.SigAlgEcdsa, rawTxHex)
	if err != nil {
		logc.Errorf(ctx, "Sign err: %v", err)
		return err
	}
	txWithSigHex, _, err := l.chainRpc.BuildSignedRawTx(ctx, rawTxHex, sigHex)
	if err != nil {
		logc.Errorf(ctx, "BuildSignedRawTx err: %v", err)
		return err
	}
	err = l.chainRpc.SendTransaction(ctx, txWithSigHex)
	if err != nil {
		logc.Errorf(ctx, "SendTransaction err: %v", err)
		return err
	}
	status := string(constants.TxStatusBroadcasted)
	txp := &model.TransactionRawTabPtr{
		ID:        &tx.ID,
		TxSignHex: &txWithSigHex,
		Status:    &status,
	}
	return l.UpdateRawTransaction(ctx, txp)
}

func (l *TransactionLogic) Withdraw(ctx context.Context, withdrawAddress string, tokenAddress string, amount *big.Int) error {
	tx := &types.TransactionDTO{
		ToAddress:    withdrawAddress,
		TokenAddress: tokenAddress,
		Amount:       amount,
		Txtype:       constants.TxTypeWithdraw,
	}
	return l.CreateNoSignTransaction(ctx, tx)
}

// 新增方法：在事务中同时更新原始交易记录状态并创建交易记录
func (l *TransactionLogic) UpdateRawTxStatusAndCreateTx(ctx context.Context, tx *types.Transaction,
	confirmed *types.TransactionConfirmed) (bool, error) {
	noRowsAffectedErr := errors.New("no-rows-affected")

	f := func(txQuery *query.Query) error {

		logc.Infof(ctx, "CreateTransactionRecord tx: %v, confirmed: %v", tx, confirmed)
		if tx == nil || confirmed == nil {
			return errors.New("transaction or confirmed is nil")
		}

		// 更新原始交易记录状态
		// 构建查询条件：hash存在且status不为"1"
		do := txQuery.TransactionRawTab.WithContext(ctx).Where(txQuery.TransactionRawTab.Hash.Eq(confirmed.Hash)).Where(txQuery.TransactionRawTab.Status.Neq("1"))

		// 构建更新字段map
		updateMap := make(map[string]interface{})
		updateMap["status"] = confirmed.Status
		updateMap["update_time"] = time.Now()

		// 执行带条件的更新
		result, err := do.Updates(updateMap)
		if err != nil {
			logc.Errorf(ctx, "UpdateRawTransactionWithCondition update err: %v", err)
			return err
		}

		// 检查影响行数
		if result.RowsAffected == 0 {
			logc.Infof(ctx, "UpdateRawTransactionWithCondition no rows affected, hash: %s, status: %v", confirmed.Hash, confirmed.Status)
			return noRowsAffectedErr // 影响行数为0，直接返回
		}

		logc.Infof(ctx, "UpdateRawTransactionWithCondition updated rows: %d, hash: %s", result.RowsAffected, confirmed.Hash)

		// 创建交易记录

		gasFee := new(big.Int).Mul(confirmed.GasUsed, confirmed.EffectiveGasPrice)

		txModel := &model.TransactionTab{
			BlockHash:    tx.BlockHash,
			BlockNumber:  tx.BlockNumber.Int64(),
			Hash:         tx.Hash,
			FromAddress:  tx.From,
			ToAddress:    tx.To,
			TokenAddress: tx.TokenAddress,
			Fee:          decimal.NewFromBigInt(gasFee, 0),
			Amount:       decimal.NewFromBigInt(tx.Amount, 0),
			Status:       string(confirmed.Status),
			// TxType:       string(tx.Txtype),
			CreateTime: time.Now(),
		}

		logc.Infof(ctx, "CreateTransactionRecord txModel: %v", txModel)
		err = txQuery.TransactionTab.WithContext(ctx).Create(txModel)
		if err != nil {
			logc.Errorf(ctx, "CreateTransactionRecord err: %v", err)
			return err
		}
		return nil
	}
	err := query.Q.Transaction(f)
	if err != nil {
		if errors.Is(err, noRowsAffectedErr) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}
