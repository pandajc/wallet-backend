package logic

import (
	"context"
	"errors"
	"fmt"
	"math/big"
	"time"
	"wallet-backend/internal/constants"
	"wallet-backend/internal/errs"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/event"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"
	"wallet-backend/service/wallet-svr/pb/walletsvr"

	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/logc"
	"gorm.io/gorm"
)

type ITransactionLogic interface {
	CreateNoSignTransaction(ctx context.Context, tx *types.TransactionDTO, db *gorm.DB) error
	BatchCreateNoSignTransaction(ctx context.Context, txs []*types.TransactionDTO) error
	Withdraw(ctx context.Context, req *walletsvr.WithdrawReq) error
	UpdateRawTxStatus(ctx context.Context, tx *types.Transaction, confirmed *types.TransactionConfirmed, db *gorm.DB, txType constants.TransactionType) error
	CreateTxRecord(ctx context.Context, params *types.UpdateTxParams, db *gorm.DB) error
	GetRawTransactionByHash(ctx context.Context, hash string) (*model.TransactionRawTab, error)
	SendRawTransaction(ctx context.Context, txID int64) error
	ListRawTxsByPage(ctx context.Context, status []constants.TxStatus, offset int, limit int) ([]*model.TransactionRawTab, error)
	ListRawTxs(ctx context.Context, status []constants.TxStatus, fromAddress, toAddress, tokenAddress string, since time.Time, limit int) ([]*model.TransactionRawTab, error)
	ListRecentRawTxs(ctx context.Context, txTypes []string, limit int) ([]*model.TransactionRawTab, error)
	ListRecentTxRecords(ctx context.Context, txTypes []string, limit int) ([]*model.TransactionTab, error)
}

type TransactionLogic struct {
	svcCtx       *svc.ServiceContext
	chainRpc     chainrpc.IChainRpcClient
	sigRpc       chainrpc.ISigRPCClient
	balanceLogic IBalanceLogic
	addressLogic IAddressLogic
	tokenLogic   ITokenLogic
}

func NewTransactionLogic(svcCtx *svc.ServiceContext, chainClient chainrpc.IChainRpcClient,
	sigRpcClient chainrpc.ISigRPCClient, balanceLogic IBalanceLogic, addressLogic IAddressLogic,
	tokenLogic ITokenLogic) ITransactionLogic {
	return &TransactionLogic{
		svcCtx:       svcCtx,
		chainRpc:     chainClient,
		sigRpc:       sigRpcClient,
		balanceLogic: balanceLogic,
		addressLogic: addressLogic,
		tokenLogic:   tokenLogic,
	}
}

func (l *TransactionLogic) CreateNoSignTransaction(ctx context.Context, tx *types.TransactionDTO, db *gorm.DB) error {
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
		AddressID:            tx.AddressID,
	}
	trt := query.TransactionRawTab
	if db != nil {
		trt = &query.Use(db).TransactionRawTab
	}
	logc.Infof(ctx, "CreateNoSignTransaction txRawModel: %v", txRawModel)
	return trt.WithContext(ctx).Create(txRawModel)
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

func (l *TransactionLogic) UpdateRawTransaction(ctx context.Context, tx *model.TransactionRawTabPtr, db *gorm.DB) error {

	// 参数校验：ID和Hash不能同时为空
	if tx.ID == nil && tx.Hash == nil {
		return errs.NewParamErr("transaction id or hash is empty")
	}

	// 构建查询条件
	trt := query.TransactionRawTab
	if db != nil {
		trt = &query.Use(db).TransactionRawTab
	}
	do := trt.WithContext(ctx)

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
		return errs.NewParamErr("not internal txType")
	}
	return l.CreateNoSignTransaction(ctx, &types.TransactionDTO{
		Txtype:       tx.Txtype,
		FromAddress:  tx.FromAddress,
		ToAddress:    tx.ToAddress,
		TokenAddress: tx.TokenAddress,
		Amount:       tx.Amount,
	}, nil)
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

func (l *TransactionLogic) GetRawTransactionByHash(ctx context.Context, hash string) (tx *model.TransactionRawTab, err error) {
	tx, err = query.TransactionRawTab.WithContext(ctx).Where(query.TransactionRawTab.Hash.Eq(hash)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logc.Errorf(ctx, "GetRawTransactionByHash err: %v", err)
		return nil, err
	}
	return tx, nil
}

func (l *TransactionLogic) SendRawTransaction(ctx context.Context, txID int64) error {
	tx, err := l.GetRawTransaction(ctx, txID)
	if err != nil {
		logc.Errorf(ctx, "SendRawTransaction GetRawTransaction err: %v", err)
		return err
	}
	if tx == nil {
		return fmt.Errorf("SendRawTransaction transaction not found, txID: %v", txID)
	}
	// 获取账户下一个nonce
	nonce, err := l.chainRpc.GetAccountNextNonce(ctx, tx.FromAddress)
	if err != nil {
		logc.Errorf(ctx, "SendRawTransaction GetAccountNextNonce err: %v", err)
		return err
	}

	rawTxHex, err := l.chainRpc.BuildRawTx(ctx, types.TransactionDTO{
		FromAddress:          tx.FromAddress,
		ToAddress:            tx.ToAddress,
		TokenAddress:         tx.TokenAddress,
		Amount:               tx.Amount.BigInt(),
		Nonce:                nonce,
		GasLimit:             int64(tx.GasLimit),
		MaxFeePerGas:         tx.MaxFeePerGas.BigInt(),
		MaxPriorityFeePerGas: tx.MaxPriorityFeePerGas.BigInt(),
	})
	if err != nil {
		logc.Errorf(ctx, "SendRawTransaction BuildRawTx err: %v", err)
		return err
	}
	addressTab, err := l.addressLogic.GetByAddress(ctx, tx.FromAddress)
	if err != nil {
		logc.Errorf(ctx, "SendRawTransaction GetByAddress err: %v", err)
		return err
	}
	if addressTab == nil {
		return fmt.Errorf("SendRawTransaction user address not found, address: %s", tx.FromAddress)
	}
	if len(addressTab.PublicKey) == 0 {
		return fmt.Errorf("SendRawTransaction user public key not found, address: %s", tx.FromAddress)
	}
	alg := constants.GetSigAlgByChain(l.svcCtx.Config.Chain.ChainName)
	signResp, err := l.sigRpc.Sign(ctx, alg, addressTab.PublicKey, rawTxHex)
	logc.Infof(ctx, "SendRawTransaction Sign resp: %v, txID: %v", signResp, tx.ID)
	if err != nil {
		logc.Errorf(ctx, "SendRawTransaction Sign err: %v", err)
		return err
	}
	txWithSigStr := signResp.Data
	txHash, err := l.chainRpc.SendTransaction(ctx, signResp.Data, []string{signResp.Signature})
	if err != nil {
		logc.Errorf(ctx, "SendRawTransaction SendTransaction err: %v", err)
		return err
	}
	status := string(constants.TxStatusBroadcasted)
	txp := &model.TransactionRawTabPtr{
		ID:        &tx.ID,
		TxSignHex: &txWithSigStr,
		Hash:      &txHash,
		Status:    &status,
	}
	err = l.UpdateRawTransaction(ctx, txp, nil)
	if err == nil {
			publishEvent(ctx, l.svcCtx, tx.TxType, event.ActionBroadcast, tx.FromAddress, tx.ToAddress,
				tx.Amount.String(), tx.TokenAddress, string(constants.TxStatusBroadcasted), txHash)
	}
	return err
}

func (l *TransactionLogic) ListRawTxsByPage(ctx context.Context, status []constants.TxStatus, offset int, limit int) ([]*model.TransactionRawTab, error) {
	trt := query.TransactionRawTab
	do := trt.WithContext(ctx)

	// 根据status过滤
	if len(status) > 0 {
		statusStr := make([]string, 0, len(status))
		for _, s := range status {
			statusStr = append(statusStr, string(s))
		}
		do = do.Where(trt.Status.In(statusStr...))
	}

	// 获取数据
	transactions, err := do.Offset(offset).Limit(limit).Order(trt.ID.Asc()).Find()
	if err != nil {
		logc.Errorf(ctx, "ListRawTxsByPage find err: %v", err)
		return nil, err
	}

	return transactions, nil
}

func (l *TransactionLogic) ListRawTxs(ctx context.Context, status []constants.TxStatus, fromAddress, toAddress, tokenAddress string,
	since time.Time, limit int) ([]*model.TransactionRawTab, error) {
	trt := query.TransactionRawTab
	do := trt.WithContext(ctx)

	if len(status) > 0 {
		statusStr := make([]string, 0, len(status))
		for _, s := range status {
			statusStr = append(statusStr, string(s))
		}
		do = do.Where(trt.Status.In(statusStr...))
	}
	if fromAddress != "" {
		do = do.Where(trt.FromAddress.Eq(fromAddress))
	}
	if toAddress != "" {
		do = do.Where(trt.ToAddress.Eq(toAddress))
	}
	if tokenAddress != "" {
		do = do.Where(trt.TokenAddress.Eq(tokenAddress))
	}
	if !since.IsZero() {
		do = do.Where(trt.CreateTime.Gte(since))
	}

	transactions, err := do.Limit(limit).Order(trt.ID.Desc()).Find()
	if err != nil {
		logc.Errorf(ctx, "ListRawTxs find err: %v", err)
		return nil, err
	}
	return transactions, nil
}

func (l *TransactionLogic) Withdraw(ctx context.Context, req *walletsvr.WithdrawReq) error {
	amount, ok := big.NewInt(0).SetString(req.Amount, 10)
	if !ok {
		return errs.NewParamErr("invalid amount")
	}
	from := req.From
	token := req.Token
	if len(token) > 0 {
		tokenTab, err := l.tokenLogic.GetTokenByAddress(ctx, token)
		if err != nil {
			logc.Errorf(ctx, "GetTokenByAddress err: %v", err)
			return err
		}
		if tokenTab == nil {
			return errs.NewParamErr(fmt.Sprintf("token not found, token: %s", token))
		}
	}

	addressTab, err := l.addressLogic.GetByAddress(ctx, from)
	if err != nil {
		logc.Errorf(ctx, "GetByAddress err: %v", err)
		return err
	}
	if addressTab == nil {
		return errs.NewParamErr(fmt.Sprintf("user address not found, address: %s", from))
	}
	balance, err := l.balanceLogic.GetBalanceByAddressAndToken(ctx, from, token)
	if err != nil {
		logc.Errorf(ctx, "GetBalanceByAddressAndToken err: %v", err)
		return err
	}
	if balance == nil {
		logc.Errorf(ctx, "user balance not found, address: %s, token: %s", from, token)
		return errs.ErrInsufficientBalance
	}
	if balance.Balance.BigInt().Cmp(amount) < 0 {
		return errs.ErrInsufficientBalance
	}
	withdrawWallet := l.svcCtx.Config.Business.WithdrawWalletAddresses[0]
	tx := &types.TransactionDTO{
		FromAddress:  withdrawWallet,
		ToAddress:    req.To,
		TokenAddress: token,
		Amount:       amount,
		Txtype:       constants.TxTypeWithdraw,
		AddressID:    addressTab.ID,
	}
	db := l.svcCtx.DB
	return db.Transaction(func(txDB *gorm.DB) error {
		err = l.balanceLogic.LockBalance(ctx, addressTab.Address, token, decimal.NewFromBigInt(amount, 0), txDB)
		if err != nil {
			logc.Errorf(ctx, "LockBalance err: %v, address: %s, token: %s, amount: %s", err, addressTab.Address, token, amount.String())
			return err
		}
		err = l.CreateNoSignTransaction(ctx, tx, txDB)
		if err != nil {
			logc.Errorf(ctx, "CreateNoSignTransaction err: %v, address: %s, token: %s, amount: %s", err, addressTab.Address, token, amount.String())
			return err
		}
		return nil
	})
}

// 更新原始交易记录状态
func (l *TransactionLogic) UpdateRawTxStatus(ctx context.Context, tx *types.Transaction,
	confirmed *types.TransactionConfirmed, db *gorm.DB, txType constants.TransactionType) error {
	logc.Infof(ctx, "UpdateRawTxStatus tx: %v, confirmed: %v", tx, confirmed)
	if tx == nil || confirmed == nil {
		return errs.NewParamErr("transaction or confirmed is nil")
	}

	trt := query.TransactionRawTab
	if db != nil {
		trt = &query.Use(db).TransactionRawTab
	}
	var statusStr string
	if confirmed.Status == 1 {
		statusStr = string(constants.TxStatusSuccess)
	} else {
		statusStr = string(constants.TxStatusFailed)
	}
	result, err := trt.WithContext(ctx).Where(query.TransactionRawTab.Hash.Eq(confirmed.Hash),
		query.TransactionRawTab.Status.Eq(string(constants.TxStatusBroadcasted))).
		UpdateSimple(trt.Status.Value(statusStr), trt.UpdateTime.Value(time.Now()))

	if err != nil {
		logc.Errorf(ctx, "UpdateRawTxStatus update err: %v", err)
		return err
	}

	// 检查影响行数
	if result.RowsAffected == 0 {
		logc.Infof(ctx, "UpdateRawTxStatus no rows affected, hash: %s, status: %v", confirmed.Hash, confirmed.Status)
		return errs.ErrIdempotentOperation
	}

	logc.Infof(ctx, "UpdateRawTxStatus updated rows: %d, hash: %s", result.RowsAffected, confirmed.Hash)

		status := constants.TxStatusSuccess
		if confirmed.Status != 1 {
			status = constants.TxStatusFailed
		}
		publishEvent(ctx, l.svcCtx, string(txType), event.ActionConfirmed, tx.From, tx.To, tx.Amount.String(), tx.TokenAddress, string(status), confirmed.Hash)

	return nil
}
func (l *TransactionLogic) CreateTxRecord(ctx context.Context, params *types.UpdateTxParams, db *gorm.DB) error {
	logc.Infof(ctx, "CreateTxRecord tx: %v, confirmed: %v", params.Tx, params.Confirmed)
	if params.Tx == nil || params.Confirmed == nil {
		return errors.New("transaction or confirmed is nil")
	}

	// 创建交易记录
	tx := params.Tx
	confirmed := params.Confirmed
	tt := query.TransactionTab
	if db != nil {
		tt = &query.Use(db).TransactionTab
	}

	txModel := &model.TransactionTab{
		BlockHash:    tx.BlockHash,
		BlockNumber:  tx.BlockNumber.Int64(),
		Hash:         tx.Hash,
		FromAddress:  tx.From,
		ToAddress:    tx.To,
		TokenAddress: tx.TokenAddress,
		TxType:       string(params.TxType),
		Fee:          decimal.NewFromBigInt(confirmed.GasFee, 0),
		Amount:       decimal.NewFromBigInt(tx.Amount, 0),
		Status:       int32(confirmed.Status),
		CreateTime:   time.Now(),
	}

	logc.Infof(ctx, "CreateTxRecord txModel: %v", txModel)
	err := tt.WithContext(ctx).Create(txModel)
	if err != nil {
		logc.Errorf(ctx, "CreateTxRecord err: %v", err)
		return err
	}
	return nil
}

func (l *TransactionLogic) ListRecentRawTxs(ctx context.Context, txTypes []string, limit int) ([]*model.TransactionRawTab, error) {
	trt := query.TransactionRawTab
	q := trt.WithContext(ctx)
	if len(txTypes) > 0 {
		q = q.Where(trt.TxType.In(txTypes...))
	}
	return q.Order(trt.CreateTime.Desc()).Limit(limit).Find()
}

func (l *TransactionLogic) ListRecentTxRecords(ctx context.Context, txTypes []string, limit int) ([]*model.TransactionTab, error) {
	tt := query.TransactionTab
	q := tt.WithContext(ctx)
	if len(txTypes) > 0 {
		q = q.Where(tt.TxType.In(txTypes...))
	}
	return q.Order(tt.CreateTime.Desc()).Limit(limit).Find()
}

