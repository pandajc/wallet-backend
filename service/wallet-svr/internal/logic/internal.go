package logic

import (
	"context"
	"errors"
	"math/big"
	"time"
	"wallet-backend/internal/constants"
	"wallet-backend/internal/utils"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/event"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"

	"github.com/shopspring/decimal"

	"github.com/zeromicro/go-zero/core/logc"
)

type IInternalLogic interface {
	NewInternalTasks(ctx context.Context, svcCtx *svc.ServiceContext) []*TaskScheduler
}

type InternalLogic struct {
	chainRpcClient   chainrpc.IChainRpcClient
	balanceLogic     IBalanceLogic
	transactionLogic ITransactionLogic
	tokenLogic       ITokenLogic
	addressLogic     IAddressLogic
	svcCtx           *svc.ServiceContext
}

func NewInternalLogic(svcCtx *svc.ServiceContext, chainRpcClient chainrpc.IChainRpcClient,
	balanceLogic IBalanceLogic, transactionLogic ITransactionLogic, tokenLogic ITokenLogic,
	addressLogic IAddressLogic) IInternalLogic {
	return &InternalLogic{
		svcCtx:           svcCtx,
		chainRpcClient:   chainRpcClient,
		balanceLogic:     balanceLogic,
		transactionLogic: transactionLogic,
		tokenLogic:       tokenLogic,
		addressLogic:     addressLogic,
	}
}

func (l *InternalLogic) NewInternalTasks(ctx context.Context, svcCtx *svc.ServiceContext) []*TaskScheduler {

	var tasks []*TaskScheduler
	conf := svcCtx.Config.Business
	tasks = append(tasks, NewTaskScheduler(ctx, time.Duration(conf.CollectTaskIntervalSeconds)*time.Second,
		1, string(constants.TxTypeCollection), func(ctx context.Context) error { l.CollectTask(ctx); return nil }))
	tasks = append(tasks, NewTaskScheduler(ctx, time.Duration(conf.DepositFeeTaskIntervalSeconds)*time.Second,
		1, string(constants.TxTypeDepositFee), func(ctx context.Context) error { l.DepositFeeTask(ctx); return nil }))
	tasks = append(tasks, NewTaskScheduler(ctx, time.Duration(conf.AllocateTaskIntervalSeconds)*time.Second,
		1, string(constants.TxTypeAllocate), func(ctx context.Context) error { l.AllocateTask(ctx); return nil }))

	tasks = append(tasks, NewTaskScheduler(ctx, time.Duration(conf.SyncInternalBalanceIntervalSeconds)*time.Second,
		1, "SyncInternalBalance", func(ctx context.Context) error { l.SyncInternalBalanceTask(ctx); return nil }))
	tasks = append(tasks, NewTaskScheduler(ctx, 5*time.Second, 1, "SendTransaction", func(ctx context.Context) error {
		l.SendTxTask(ctx)
		return nil
	}))
	return tasks
}

func (l *InternalLogic) SendTxTask(ctx context.Context) {
	PaginatedLoop(ctx, 100, func(ctx context.Context, offset int, limit int) (interface{}, error) {
		status := []constants.TxStatus{constants.TxStatusCreateUnsigned}
		txps, err := l.transactionLogic.ListRawTxsByPage(ctx, status, offset, limit)
		if err != nil {
			logc.Errorf(ctx, "ListRawTxsByPage err: %v", err)
			return nil, err
		}
		if len(txps) == 0 {
			return nil, nil
		}
		for _, txp := range txps {

			nativeBal, err := l.chainRpcClient.GetBalance(ctx, txp.FromAddress, "")
			if err != nil {
				logc.Errorf(ctx, "SendTxTask GetBalance err: %v, address: %v", err, txp.FromAddress)
				continue
			}
			nativeMinBal := l.svcCtx.Config.Business.MinNativeTokenAmountForFee
			if nativeBal.Cmp(nativeMinBal) < 0 {
				// deposit fee
				logc.Infof(ctx, "SendTxTask needs to deposit fee, txID: %v, from: %v, nativeBal: %v, MinNativeTokenAmountForFee: %v",
					txp.ID, txp.FromAddress, nativeBal, nativeMinBal)
				err := l.addressLogic.UpdateFeeDepositStatus(ctx, txp.FromAddress, constants.FeeDepositStatusTodo, nil)
				if err != nil {
					logc.Errorf(ctx, "SendTxTask UpdateFeeDepositStatus err: %v, address: %v", err, txp.FromAddress)
				}
				continue
			}
			err = l.transactionLogic.SendRawTransaction(ctx, txp.ID)
			if err != nil {
				logc.Errorf(ctx, "SendRawTransaction err: %v, txID: %v", err, txp.ID)
				continue
			}
		}
		return nil, nil
	})

}

func (l *InternalLogic) CollectTask(ctx context.Context) {
	offset := 0
	limit := 100
	addressTypes := []constants.AddressType{constants.AddressTypeEOA}
	feeDepositStatuses := []constants.FeeDepositStatus{constants.FeeDepositStatusDone, constants.FeeDepositStatusNone}
	for {
		bals, err := l.balanceLogic.ListBalanceByAddressType(ctx, offset, limit, addressTypes, feeDepositStatuses)
		if err != nil {
			logc.Errorf(ctx, "ListBalanceByAddressType err: %v", err)
			break
		}
		if len(bals) == 0 {
			break
		}
		l.collectToken(ctx, bals)
		offset += limit
	}
}

func (l *InternalLogic) collectToken(ctx context.Context, bals []*model.BalanceTab) {

	bizConf := l.svcCtx.Config.Business
	toAddress := bizConf.CollectWalletAddresses[0]
	if bizConf.MinNativeTokenAmountForFee == nil {
		logc.Errorf(ctx, "collectToken min native token amount for fee is empty")
		return
	}
	var txDTOs []*types.TransactionDTO

	for _, b := range bals {
		nativeBal, err := l.chainRpcClient.GetBalance(ctx, b.Address, "")
		if err != nil {
			logc.Errorf(ctx, "collectToken GetBalance err: %v, address: %v", err, b.Address)
			continue
		}
		var amount *big.Int
		if utils.IsNativeToken(b.TokenAddress) {
			nativeTokenThreshold := big.NewInt(0).Mul(bizConf.MinNativeTokenAmountForFee, big.NewInt(100))
			if nativeBal.Cmp(nativeTokenThreshold) <= 0 {
				logc.Debugf(ctx, "collectToken address: %v, native token balance: %v, nativeTokenThreshold: %v, not enough",
					b.Address, nativeBal, nativeTokenThreshold)
				continue
			}
			amount = big.NewInt(0).Sub(nativeBal, nativeTokenThreshold)
		} else {
			threshold, err := l.tokenLogic.GetTokenCollectThreshold(ctx, b.TokenAddress)
			if err != nil {
				logc.Errorf(ctx, "collectToken GetTokenCollectThreshold err: %v, tokenAddress: %v", err, b.TokenAddress)
				continue
			}
			tokenBal, err := l.chainRpcClient.GetBalance(ctx, b.Address, b.TokenAddress)
			if err != nil {
				logc.Errorf(ctx, "collectToken GetBalance err: %v, address: %v, tokenAddress: %v", err, b.Address, b.TokenAddress)
				continue
			}
			// 未达到归集标准
			if decimal.NewFromBigInt(tokenBal, 0).Cmp(threshold) <= 0 {
				logc.Debugf(ctx, "collectToken address: %v, token %v balance: %v, threshold: %v", b.Address, b.TokenAddress, tokenBal, threshold)
				continue
			}
			// native token 余额不足，需要打手续费
			if nativeBal.Cmp(bizConf.MinNativeTokenAmountForFee) < 0 {
				logc.Debugf(ctx, "collectToken address: %v, native token balance: %v, minNativeTokenAmountForFee: %v, native token not enough, needs deposit fee",
					b.Address, nativeBal, bizConf.MinNativeTokenAmountForFee)
				err = l.addressLogic.UpdateFeeDepositStatus(ctx, b.Address, constants.FeeDepositStatusTodo, nil)
				if err != nil {
					logc.Errorf(ctx, "collectToken address: %v, UpdateFeeDepositStatus err: %v", b.Address, err)
				}
				continue
			}
			amount = tokenBal
		}
		if amount == nil {
			continue
		}
		// check pending tx to avoid duplicate collection
		pendingTxs, err := l.transactionLogic.ListRawTxs(ctx,
			[]constants.TxStatus{constants.TxStatusCreateUnsigned, constants.TxStatusBroadcasted},
			b.Address, toAddress, b.TokenAddress, time.Now().AddDate(0, 0, -1), 1)
		if err != nil {
			logc.Errorf(ctx, "collectToken ListRawTxs err: %v, address: %v", err, b.Address)
			continue
		}
		if len(pendingTxs) > 0 {
			logc.Debugf(ctx, "collectToken skip, pending tx exists for from: %v, to: %v, token: %v, txID: %v",
				b.Address, toAddress, b.TokenAddress, pendingTxs[0].ID)
			continue
		}
		logc.Infof(ctx, "collectToken prepare transaction, address: %v, collect token: %v, amount: %v", b.Address, b.TokenAddress, amount)
		txDTOs = append(txDTOs, &types.TransactionDTO{
			Txtype:       constants.TxTypeCollection,
			FromAddress:  b.Address,
			ToAddress:    toAddress,
			TokenAddress: b.TokenAddress,
			Amount:       amount,
		})
	}
	err := l.transactionLogic.BatchCreateNoSignTransaction(ctx, txDTOs)
	if err != nil {
		logc.Errorf(ctx, "collectToken BatchCreateNoSignTransaction err: %v", err)
		return
	}
	for _, dto := range txDTOs {
		publishEvent(ctx, l.svcCtx, string(constants.TxTypeCollection), event.ActionCreated,
			dto.FromAddress, dto.ToAddress, dto.Amount.String(), dto.TokenAddress, string(constants.TxStatusCreateUnsigned), "")
	}
}

func (l *InternalLogic) DepositFeeTask(ctx context.Context) {
	offset := 0
	limit := 100
	feeDepositStatuses := []constants.FeeDepositStatus{constants.FeeDepositStatusTodo}
	for {
		addressTabs, err := l.addressLogic.ListByFeeDepositStatuses(ctx, feeDepositStatuses, offset, limit)
		if err != nil {
			logc.Errorf(ctx, "ListByFeeDepositStatuses err: %v", err)
			break
		}
		if len(addressTabs) == 0 {
			break
		}
		l.depositFee(ctx, addressTabs)
		offset += limit
	}
}

func (l *InternalLogic) depositFee(ctx context.Context, addressTabs []*model.AddressTab) {
	bizConf := l.svcCtx.Config.Business
	if bizConf.MinNativeTokenAmountForFee == nil {
		logc.Errorf(ctx, "depositFee min native token amount for fee is empty")
		return
	}
	// x 10倍够用几次，避免经常打手续费
	amount := big.NewInt(0).Mul(bizConf.MinNativeTokenAmountForFee, big.NewInt(10))
	feeWalletAddr := bizConf.FeeWalletAddresses[0]
	var txDTOs []*types.TransactionDTO
	for _, tab := range addressTabs {
		txDTOs = append(txDTOs, &types.TransactionDTO{
			Txtype:       constants.TxTypeDepositFee,
			FromAddress:  feeWalletAddr,
			ToAddress:    tab.Address,
			TokenAddress: "",
			Amount:       amount,
		})
	}
	err := l.transactionLogic.BatchCreateNoSignTransaction(ctx, txDTOs)
	if err != nil {
		logc.Errorf(ctx, "depositFee BatchCreateNoSignTransaction err: %v", err)
		return
	}
	for _, tab := range addressTabs {
		publishEvent(ctx, l.svcCtx, string(constants.TxTypeDepositFee), event.ActionCreated,
			feeWalletAddr, tab.Address, amount.String(), "", string(constants.TxStatusCreateUnsigned), "")
	}
	var addressList []string
	for _, tab := range addressTabs {
		addressList = append(addressList, tab.Address)
	}
	// todo retry
	err = l.addressLogic.BatchUpdateFeeDepositStatus(ctx, addressList, constants.FeeDepositStatusPending)
	if err != nil {
		logc.Errorf(ctx, "depositFee BatchUpdateFeeDepositStatus err: %v", err)
	}
}

type allocateWallet struct {
	txType      constants.TransactionType
	addressType constants.AddressType
	to          string
	rate        float32
}

func (l *InternalLogic) AllocateTask(ctx context.Context) {
	bizConf := l.svcCtx.Config.Business
	feeWalletAddr := bizConf.FeeWalletAddresses[0]
	withdrawWalletAddr := bizConf.WithdrawWalletAddresses[0]
	coldWalletAddr := bizConf.ColdWalletAddresses[0]
	collectWalletAddr := bizConf.CollectWalletAddresses[0]

	allocateWallets := []allocateWallet{
		{
			txType:      constants.TxTypeAllocate,
			addressType: constants.AddressTypeFee,
			to:          feeWalletAddr,
			rate:        0.1,
		}, {
			txType:      constants.TxTypeAllocate,
			addressType: constants.AddressTypeWithdraw,
			to:          withdrawWalletAddr,
			rate:        0.4,
		}, {
			txType:      constants.TxTypeHot2Cold,
			addressType: constants.AddressTypeCold,
			to:          coldWalletAddr,
			rate:        0.4,
		},
	}
	logc.Infof(ctx, "allocateWallets: %v", allocateWallets)
	addressTab, err := l.addressLogic.GetByAddress(ctx, collectWalletAddr)
	if err != nil {
		logc.Errorf(ctx, "GetByAddress err: %v", err)
		return
	}
	if addressTab == nil {
		logc.Errorf(ctx, "collectWallet address tab not found")
		return
	}
	var txDTOs []*types.TransactionDTO
	for _, wal := range allocateWallets {
		PaginatedLoop(ctx, 100, func(ctx context.Context, offset, limit int) (interface{}, error) {
			bals, err := l.balanceLogic.ListBalanceByAddress(ctx, collectWalletAddr, offset, limit)
			if err != nil {
				logc.Errorf(ctx, "ListBalanceByAddress err: %v", err)
				return nil, err
			}
			if len(bals) == 0 {
				return nil, nil
			}
			for _, b := range bals {
				if len(b.TokenAddress) > 0 && wal.to == feeWalletAddr {
					// 手续费钱包不用分配spl token
					continue
				}
				since := time.Now().AddDate(0, 0, -1)
				pendingTxs, err := l.transactionLogic.ListRawTxs(ctx,
					[]constants.TxStatus{constants.TxStatusCreateUnsigned, constants.TxStatusBroadcasted},
					collectWalletAddr, wal.to, b.TokenAddress, since, 1)
				if err != nil {
					logc.Errorf(ctx, "AllocateTask ListRawTxs err: %v", err)
					return nil, err
				}
				if len(pendingTxs) > 0 {
					logc.Debugf(ctx, "AllocateTask skip, pending tx exists for from: %v, to: %v, token: %v, txID: %v",
						collectWalletAddr, wal.to, b.TokenAddress, pendingTxs[0].ID)
					continue
				}
				bal, err := l.chainRpcClient.GetBalance(ctx, collectWalletAddr, b.TokenAddress)
				if err != nil {
					logc.Errorf(ctx, "GetBalance err: %v", err)
					return nil, err
				}
				if len(b.TokenAddress) > 0 {
					token, err := l.tokenLogic.GetTokenByAddress(ctx, b.TokenAddress)
					if err != nil {
						logc.Errorf(ctx, "AllocateTask GetTokenByAddress err: %v", err)
						return nil, err
					}
					if token == nil {
						continue
					}
					logc.Debugf(ctx, "AllocateTask address: %v, tokenAddress: %v, bal: %v, token.CollectThreshold: %v", b.Address, b.TokenAddress, bal, token.CollectThreshold)
					//bal大于token.threshold 的10倍才分配
					if bal.Cmp(big.NewInt(0).Mul(token.CollectThreshold.BigInt(), big.NewInt(10))) <= 0 {
						continue
					}
				} else {
					// 100倍才分配
					logc.Debugf(ctx, "AllocateTask address: %v, bal: %v, MinNativeTokenAmountForFee: %v", b.Address, bal, bizConf.MinNativeTokenAmountForFee)
					if bal.Cmp(big.NewInt(0).Mul(bizConf.MinNativeTokenAmountForFee, big.NewInt(100))) <= 0 {
						continue
					}
				}
				balDecimal := decimal.NewFromBigInt(bal, 0)
				amount := MultiplyBigIntWithFloat(balDecimal.BigInt(), float64(wal.rate))
				logc.Infof(ctx, "allocate task prepare transaction, allocate to address: %v, address type: %v, token %v, amount: %v",
					wal.to, wal.addressType, b.TokenAddress, amount)
				txDTOs = append(txDTOs, &types.TransactionDTO{
					Txtype:       wal.txType,
					FromAddress:  collectWalletAddr,
					ToAddress:    wal.to,
					TokenAddress: b.TokenAddress,
					Amount:       amount,
					AddressID:    addressTab.ID,
				})
			}
			return nil, nil
		})
	}
	err = l.transactionLogic.BatchCreateNoSignTransaction(ctx, txDTOs)
	if err != nil {
		logc.Errorf(ctx, "allocate task CreateInternalTransaction err: %v", err)
		return
	}
	for _, dto := range txDTOs {
		publishEvent(ctx, l.svcCtx, string(dto.Txtype), event.ActionCreated,
			dto.FromAddress, dto.ToAddress, dto.Amount.String(), dto.TokenAddress, string(constants.TxStatusCreateUnsigned), "")
	}
	logc.Infof(ctx, "allocate task done")
}

// MultiplyBigIntWithFloat 实现 big.Int 与 float 相乘并转换为 big.Int
func MultiplyBigIntWithFloat(intValue *big.Int, floatValue float64) *big.Int {
	// 将 big.Int 转换为 big.Float
	floatIntValue := new(big.Float).SetInt(intValue)

	// 将 float 转换为 big.Float
	floatFloatValue := big.NewFloat(floatValue)

	// 执行乘法运算
	resultFloat := new(big.Float).Mul(floatIntValue, floatFloatValue)

	// 将结果转换回 big.Int
	resultInt := new(big.Int)
	resultFloat.Int(resultInt)

	return resultInt
}

// PaginatedLoop 通用的分页循环方法
func PaginatedLoop(ctx context.Context, limit int,
	paginatedProcessFunc func(ctx context.Context, offset, limit int) (interface{}, error)) error {
	offset := 0
	for {
		logc.Infof(ctx, "paginatedProcessFunc offset: %d, limit: %d", offset, limit)
		// 执行分页查询
		result, err := paginatedProcessFunc(ctx, offset, limit)
		if err != nil {
			logc.Errorf(ctx, "paginatedProcessFunc err: %v", err)
			break
		}
		if slice, ok := result.([]interface{}); ok {
			if len(slice) == 0 {
				break
			}
			offset += limit
		} else {
			return errors.New("invalid result type")
		}
	}

	return nil
}

func (l *InternalLogic) SyncInternalBalanceTask(ctx context.Context) {
	internalTypes := constants.GetInternalAddressTypes()
	offset := 0
	limit := 100
	for {
		balances, err := l.balanceLogic.ListBalanceByAddressType(ctx, offset, limit, internalTypes, nil)
		if err != nil {
			logc.Errorf(ctx, "SyncInternalBalanceTask ListBalanceByAddressType err: %v", err)
			return
		}
		if len(balances) == 0 {
			break
		}
		for _, b := range balances {
			chainBal, err := l.chainRpcClient.GetBalance(ctx, b.Address, b.TokenAddress)
			if err != nil {
				logc.Errorf(ctx, "SyncInternalBalanceTask GetBalance err: %v, address: %s, token: %s", err, b.Address, b.TokenAddress)
				continue
			}
			logc.Debugf(ctx, "SyncInternalBalanceTask address: %s, token: %s, chainBal: %s", b.Address, b.TokenAddress, chainBal)
			if err := l.balanceLogic.SetBalance(ctx, b.Address, b.TokenAddress, decimal.NewFromBigInt(chainBal, 0)); err != nil {
				logc.Errorf(ctx, "SyncInternalBalanceTask SetBalance err: %v, address: %s, token: %s", err, b.Address, b.TokenAddress)
			}
		}
		offset += limit
	}
	logc.Infof(ctx, "SyncInternalBalanceTask done")
}

