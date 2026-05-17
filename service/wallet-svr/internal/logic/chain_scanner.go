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
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/event"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"

	"github.com/avast/retry-go"
	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/logc"
	"gorm.io/gorm"
)

type IChainScannerLogic interface {
	Prepare(ctx context.Context)
	StartScan(ctx context.Context)
	StartInternalTasks(ctx context.Context)
}

type ChainScannerLogic struct {
	svcCtx           *svc.ServiceContext
	chainClient      chainrpc.IChainRpcClient
	addressLogic     IAddressLogic
	blockLogic       IBlockLogic
	transactionLogic ITransactionLogic
	balanceLogic     IBalanceLogic
	tokenLogic       ITokenLogic
	internalLogic    IInternalLogic
	logicAdaptor     ILogicAdaptor
	ataLogic         IATALogic
	bloomFilterMgr   IBloomFilterMgr
	prepared         bool

	blockTxQueue          IQueue[*types.Transaction]
	blockTxDeadMsgQueue   IQueue[*types.Transaction]
	persistTxQueue        IQueue[*types.UpdateTxParams]
	persistTxDeadMsgQueue IQueue[*types.UpdateTxParams]
}

func NewChainScannerLogic(svcCtx *svc.ServiceContext,
	chainClient chainrpc.IChainRpcClient,
	addressLogic IAddressLogic,
	blockLogic IBlockLogic,
	transactionLogic ITransactionLogic,
	balanceLogic IBalanceLogic,
	tokenLogic ITokenLogic,
	internalLogic IInternalLogic,
	ataLogic IATALogic,
	logicAdaptor ILogicAdaptor,
	bloomFilterMgr IBloomFilterMgr,
) IChainScannerLogic {

	blockTxQueue, err := NewLocalDiskQueue[*types.Transaction]("tx")
	if err != nil {
		panic(fmt.Sprintf("NewLocalDiskQueue blockTxQueue failed: %v", err))
	}

	persistTxQueue, err := NewLocalDiskQueue[*types.UpdateTxParams]("persist_tx")
	if err != nil {
		panic(fmt.Sprintf("NewLocalDiskQueue persistTxQueue failed: %v", err))
	}
	blockDeadMsgQueue, err := NewLocalDiskQueue[*types.Transaction]("block_dead_tx")
	if err != nil {
		panic(fmt.Sprintf("NewLocalDiskQueue blockDeadMsgQueue failed: %v", err))
	}
	persistTxDeadMsgQueue, err := NewLocalDiskQueue[*types.UpdateTxParams]("persist_tx_dead")
	if err != nil {
		panic(fmt.Sprintf("NewLocalDiskQueue persistTxDeadMsgQueue failed: %v", err))
	}
	return &ChainScannerLogic{
		svcCtx:                svcCtx,
		chainClient:           chainClient,
		addressLogic:          addressLogic,
		blockLogic:            blockLogic,
		transactionLogic:      transactionLogic,
		balanceLogic:          balanceLogic,
		tokenLogic:            tokenLogic,
		internalLogic:         internalLogic,
		ataLogic:              ataLogic,
		logicAdaptor:          logicAdaptor,
		bloomFilterMgr:        bloomFilterMgr,
		blockTxQueue:          blockTxQueue,
		persistTxQueue:        persistTxQueue,
		blockTxDeadMsgQueue:   blockDeadMsgQueue,
		persistTxDeadMsgQueue: persistTxDeadMsgQueue,
		prepared:              false,
	}
}

func (d *ChainScannerLogic) Prepare(ctx context.Context) {
	err := d.addressLogic.InitInternalAddressConfig(ctx)
	if err != nil {
		logc.Errorf(ctx, "InitInternalAddressConfig err: %v", err)
		return
	}
	if d.svcCtx.Config.Business.UseBloomFilter {
		err := d.bloomFilterMgr.InitBloomFilter(ctx, d.addressLogic, d.ataLogic)
		if err != nil {
			logc.Errorf(ctx, "InitBloomFilter err: %v", err)
			return
		}
	}
	d.prepared = true
}

func (d *ChainScannerLogic) StartInternalTasks(ctx context.Context) {
	if !d.prepared {
		logc.Errorf(ctx, "ChainScannerLogic not prepared")
		return
	}
	tasks := d.internalLogic.NewInternalTasks(ctx, d.svcCtx)
	for _, t := range tasks {
		t.StartTimerTask()
	}
	logc.Infof(ctx, "ChainScannerLogic internal tasks started")
}

func (d *ChainScannerLogic) StartScan(ctx context.Context) {
	if !d.prepared {
		logc.Errorf(ctx, "ChainScannerLogic not prepared")
		return
	}
	logc.Infof(ctx, "ChainScannerLogic start")

	// 启动交易批处理协程（消费者）
	go d.blockTxQueue.Consume(ctx, d.processBlockTx)
	go d.persistTxQueue.Consume(ctx, d.updateTxWithRetry)
	task := NewTaskScheduler(ctx, time.Duration(d.svcCtx.Config.Business.ScanTaskIntervalSeconds)*time.Second,
		2, "ScanBlock", func(ctx context.Context) error { d.ScanTask(ctx); return nil })
	task.StartTimerTask()
}

func (d *ChainScannerLogic) ScanTask(ctx context.Context) {
	// 定时任务开始
	lastBlockFromDB, err := d.blockLogic.GetLatestBlock(ctx)
	if err != nil {
		logc.Errorf(ctx, "GetLatestBlock err: %v", err)
		return
	}
	latestBlockNum, err := d.chainClient.GetBlockNum(ctx)
	if err != nil {
		logc.Errorf(ctx, "GetBlockNum err: %v", err)
		return
	}
	confirmations := d.svcCtx.Config.Business.Confirmations
	logc.Infof(ctx, "latestBlockNum %v, lastBlockFromDB %v, confirmations %v",
		latestBlockNum, lastBlockFromDB, confirmations)
	latestConfirmedBlockNum := int64(latestBlockNum) - (int64(confirmations)) - 1
	if confirmations == 0 {
		latestConfirmedBlockNum = int64(latestBlockNum)
	}

	if latestConfirmedBlockNum < 1 {
		logc.Infof(ctx, "latestConfirmedBlockNum %v is less than 1", latestConfirmedBlockNum)
		return
	}
	fromBlockNum := latestConfirmedBlockNum
	toBlockNum := latestConfirmedBlockNum
	if lastBlockFromDB != nil {
		fromBlockNum = int64(lastBlockFromDB.BlockNumber + 1)
	}
	// 测试用，故意滞后一点
	if toBlockNum-fromBlockNum > 10 {
		toBlockNum = fromBlockNum + 10
		logc.Infof(ctx, "latestConfirmedBlockNum %v is greater than fromBlockNum (%v) + 10, set to %v",
			latestConfirmedBlockNum, fromBlockNum, toBlockNum)
	}
	logc.Infof(ctx, "fromBlockNum %v, toBlockNum %v", fromBlockNum, toBlockNum)

	for i := fromBlockNum; i <= toBlockNum; i++ {
		transactions, blockDTO, err := d.chainClient.GetTransactionsByBlockNum(ctx, big.NewInt(i))
		if err != nil {
			logc.Errorf(ctx, "GetTransaction break, err: %v", err)
			break
		}

		logc.Infof(ctx, "Block %v has %v transactions", blockDTO.BlockNumber, len(transactions))

		for _, tx := range transactions {
			if !d.svcCtx.Config.Business.UseBloomFilter {
				// 预先bloom过滤
				fromExists, toExists, err := d.preBloomFilterTestFromAndToAddress(ctx, tx.From, tx.To)
				if err != nil {
					// 放行，不能影响主业务
					logc.Errorf(ctx, "preBloomFilterTestFromAndToAddress err: %v", err)
				} else {
					if !fromExists && !toExists {
						// from 和 to 都不存在，说明肯定不在系统内，过滤掉
						logc.Debugf(ctx, "from %s, to %s not in system", tx.From, tx.To)
						continue
					}
				}
			}
			err = d.blockTxQueue.Send(ctx, tx)
			if err != nil {
				logc.Errorf(ctx, "Send transaction to queue err: %v", err)
				break
			}
		}
		// todo retry
		err = d.blockLogic.InsertBlock(ctx, blockDTO)
		if err != nil {
			logc.Errorf(ctx, "InsertBlock err: %v, block number: %v", err, blockDTO.BlockNumber)
			break
		}
	}

	publishScanProgress(ctx, d.svcCtx, toBlockNum, int64(latestBlockNum))
}

func (d *ChainScannerLogic) preBloomFilterTestFromAndToAddress(ctx context.Context, from, to string) (fromExists, toExists bool, err error) {
	fromExists, err = d.bloomFilterMgr.Test(ctx, from)
	if err != nil {
		return false, false, err
	}
	toExists, err = d.bloomFilterMgr.Test(ctx, to)
	if err != nil {
		return false, false, err
	}
	return fromExists, toExists, nil
}

func (d *ChainScannerLogic) processBlockTx(ctx context.Context, tx *types.Transaction) error {
	if processErr := d.doProcessTx(ctx, tx); processErr != nil {
		logc.Infof(ctx, "send transaction to blockTxDeadMsgQueue, tx hash: %v", tx.Hash)
		if err := d.blockTxDeadMsgQueue.Send(ctx, tx); err != nil {
			logc.Errorf(ctx, "Send transaction to blockTxDeadMsgQueue err: %v, tx hash: %v", err, tx.Hash)
			return err
		}
	}
	return nil
}

func (d *ChainScannerLogic) doProcessTx(ctx context.Context, tx *types.Transaction) error {
	logc.Debugf(ctx, "starting processTx, tx: %v", tx)

	if d.svcCtx.Config.Chain.ChainName == constants.ChainNameSolana && tx.IsToken {
		// solana ata 转换成wallet address
		fromAtaTab, toAtaTab, err := d.getFromAndToAtaTab(ctx, tx.From, tx.To)
		if err != nil {
			return err
		}
		if fromAtaTab == nil {
			tx.From = "unknown_ata_" + tx.From
		} else {
			tx.From = fromAtaTab.Address
			tx.TokenAddress = fromAtaTab.TokenAddress
		}
		if toAtaTab == nil {
			tx.To = "unknown_ata_" + tx.To
		} else {
			tx.To = toAtaTab.Address
			tx.TokenAddress = toAtaTab.TokenAddress
		}
		if len(tx.TokenAddress) == 0 {
			tx.TokenAddress = "unknown_token_address"
		}
	}
	// 判断token是否是系统支持的
	if tx.IsToken || len(tx.TokenAddress) > 0 {
		token, err := d.tokenLogic.GetTokenByAddress(ctx, tx.TokenAddress)
		if err != nil {
			logc.Errorf(ctx, "GetTokenByAddress err: %v, token address: %v", err, tx.TokenAddress)
			return err
		}
		if token == nil {
			logc.Infof(ctx, "doProcessTx token %v not support, hash: %v", tx.TokenAddress, tx.Hash)
			return nil
		}
	}
	fromAddressTab, toAddressTab, err := d.GetFromAndToAddressTab(ctx, tx.From, tx.To)
	if err != nil {
		logc.Errorf(ctx, "GetFromAndToAddressTab err: %v, from address: %v, to address: %v", err, tx.From, tx.To)
		return err
	}
	txType := d.DeterminTxType(fromAddressTab, toAddressTab)
	if txType == constants.TxTypeUnKnow {
		logc.Debugf(ctx, "UnKnow transaction, from address: %v, to address: %v, tx hash: %v", tx.From, tx.To, tx.Hash)
		return nil
	}
	if txType == constants.TxTypeAbnormal {
		logc.Errorf(ctx, "Abnormal transaction, from address: %v, to address: %v, tx hash: %v", tx.From, tx.To, tx.Hash)
		return nil
	}
	logc.Infof(ctx, "Transaction type: %v, from address: %v, to address: %v, amount:%v, tx hash: %v", txType, tx.From, tx.To, tx.Amount, tx.Hash)

	confirmed, err := d.chainClient.GetTransactionReceipt(ctx, tx.Hash)
	if err != nil {
		logc.Errorf(ctx, "GetTransactionReceipt err: %v, tx hash: %v", err, tx.Hash)
		return err
	}
	if confirmed == nil {
		logc.Errorf(ctx, "GetTransactionReceipt return nil, tx hash: %v", tx.Hash)
		return err
	}
	if confirmed.Status == 0 {
		logc.Infof(ctx, "Transaction status failed, tx hash: %v", tx.Hash)
	}
	if fromAddressTab != nil {
		tx.FromAddressType = fromAddressTab.AddressType
	}
	if toAddressTab != nil {
		tx.ToAddressType = toAddressTab.AddressType
	}
	// 发送到持久化队列
	err = d.persistTxQueue.Send(ctx, &types.UpdateTxParams{
		Tx:        tx,
		Confirmed: confirmed,
		TxType:    txType,
	})
	if err != nil {
		logc.Errorf(ctx, "Send transaction to persist queue err: %v, tx hash: %v", err, tx.Hash)
		return err
	}

	return nil
}

func (d *ChainScannerLogic) getFromAndToAtaTab(ctx context.Context, fromAta, toAta string) (fromAtaTab, toAtaTab *model.AtaTab, err error) {
	fromAtaTab, err = d.ataLogic.GetByATA(ctx, fromAta)
	if err != nil {
		logc.Errorf(ctx, "GetFromAndToAtaTab err: %v, fromAta: %v", err, fromAta)
		return nil, nil, err
	}
	toAtaTab, err = d.ataLogic.GetByATA(ctx, toAta)
	if err != nil {
		logc.Errorf(ctx, "GetFromAndToAtaTab err: %v, toAta: %v", err, toAta)
		return nil, nil, err
	}
	return fromAtaTab, toAtaTab, nil
}

func (d *ChainScannerLogic) updateTxWithRetry(ctx context.Context, params *types.UpdateTxParams) error {
	err := retry.Do(
		func() error {
			return d.updateTx(ctx, params)
		},
		// 指数退避：1s, 2s, 4s
		retry.DelayType(retry.BackOffDelay),
		retry.Attempts(4),
		retry.Delay(time.Second),
		retry.MaxJitter(time.Second*2),
		retry.OnRetry(func(n uint, err error) {
			logc.Infof(ctx, "retry %d times, err: %v", n, err)
		}),
	)
	if err != nil {
		logc.Errorf(ctx, "updateTxWithRetry err: %v, tx hash: %v", err, params.Tx.Hash)
		logc.Infof(ctx, "send transaction to persistTxDeadMsgQueue, tx hash: %v", params.Tx.Hash)
		if err := d.persistTxDeadMsgQueue.Send(ctx, params); err != nil {
			logc.Errorf(ctx, "Send transaction to persistTxDeadMsgQueue err: %v, tx hash: %v", err, params.Tx.Hash)
			return err
		}
	}
	return err
}

func (d *ChainScannerLogic) updateTx(ctx context.Context, params *types.UpdateTxParams) error {

	tx := params.Tx
	confirmed := params.Confirmed
	txType := params.TxType

	db := d.svcCtx.DB

	err := db.Transaction(func(txDB *gorm.DB) (err error) {

		if txType != constants.TxTypeDeposit {
			err = d.transactionLogic.UpdateRawTxStatus(ctx, tx, confirmed, txDB, txType)
			if err != nil {
				logc.Errorf(ctx, "UpdateRawTxStatus err: %v, tx hash: %v", err, tx.Hash)
				return err
			}
		}

		err = d.transactionLogic.CreateTxRecord(ctx, params, txDB)
		if err != nil {
			logc.Errorf(ctx, "CreateTxRecord err: %v, tx hash: %v", err, tx.Hash)
			return err
		}
		if txType == constants.TxTypeDeposit {
			var addressType constants.AddressType
			if len(tx.ToAddressType) > 0 {
				addressType = constants.AddressType(tx.ToAddressType)
			} else {
				addressType = constants.AddressTypeEOA
			}
			err = d.balanceLogic.UpsertBalance(ctx, tx.To, tx.TokenAddress, addressType,
				decimal.NewFromBigInt(tx.Amount, 0), txDB)
			if err != nil {
				logc.Errorf(ctx, "UpsertBalance err: %v, tx hash: %v", err, tx.Hash)
				return err
			}
			logc.Infof(ctx, "deposit transaction, deposit UpsertBalance success, tx hash: %v", tx.Hash)
		} else if txType == constants.TxTypeWithdraw {
			// from-withdraw wallet, to-external wallet
			txRaw, err := d.transactionLogic.GetRawTransactionByHash(ctx, tx.Hash)
			if err != nil {
				logc.Errorf(ctx, "GetRawTransactionByHash err: %v, tx hash: %v", err, tx.Hash)
				return err
			}
			if txRaw == nil {
				return fmt.Errorf("raw transaction not found, tx hash: %v", tx.Hash)
			}
			// withdraw tx, from address in tx is withdraw wallet address, not user address,
			// so have to query orginal user address by address id in transaction_raw_tab
			addressTab, err := d.addressLogic.GetByID(ctx, txRaw.AddressID)
			if err != nil {
				logc.Errorf(ctx, "GetByID err: %v, address id: %v", err, txRaw.AddressID)
				return err
			}
			if addressTab == nil {
				return fmt.Errorf("address tab not found, address id: %v", txRaw.AddressID)
			}
			logc.Infof(ctx, "Withdraw transaction, withdraw user address %v, wallet address: %v, to address: %v, amount:%v, tx hash: %v, status: %v",
				addressTab.Address, tx.From, tx.To, tx.Amount, tx.Hash, confirmed.Status)
			if confirmed.Status == 1 {
				// 成功，把这笔交易锁定的余额去掉
				err = d.balanceLogic.DecreaseLockBalance(ctx, addressTab.Address, txRaw.TokenAddress,
					decimal.NewFromBigInt(tx.Amount, 0), txDB)
				if err != nil {
					logc.Errorf(ctx, "DecreaseLockBalance err: %v, tx hash: %v", err, tx.Hash)
					return err
				}
				logc.Infof(ctx, "withdraw DecreaseLockBalance success, tx hash: %v", tx.Hash)

			} else {
				// 失败，回滚锁定的余额
				err = d.balanceLogic.RollbackLockBalance(ctx, addressTab.Address, txRaw.TokenAddress,
					decimal.NewFromBigInt(tx.Amount, 0), txDB)
				if err != nil {
					logc.Errorf(ctx, "RollbackLockBalance err: %v, tx hash: %v", err, tx.Hash)
					return err
				}
				logc.Infof(ctx, "transaction status is 0, withdraw RollbackLockBalance, tx hash: %v", tx.Hash)
			}

		} else if txType == constants.TxTypeDepositFee ||
			txType == constants.TxTypeCollection || txType == constants.TxTypeAllocate ||
			txType == constants.TxTypeHot2Cold {
			// deposit fee 要更新address_tab 的状态
			if txType == constants.TxTypeDepositFee {
				err = d.addressLogic.UpdateFeeDepositStatus(ctx, tx.To, constants.FeeDepositStatusDone, txDB)
				if err != nil {
					logc.Errorf(ctx, "updateTx UpdateFeeDepositStatus err: %v, tx hash: %v", err, tx.Hash)
					return err
				}
				logc.Infof(ctx, "updateTx depositfee transaction, UpdateFeeDepositStatus success, address: %v, tx hash: %v", tx.To, tx.Hash)
			}

			if err := d.checkAndInitBalance(ctx, tx, txDB); err != nil {
				logc.Errorf(ctx, "checkAndInitBalance err: %v, tx hash: %v", err, tx.Hash)
				return err
			}
		} else {
			// constants.TxTypeCollection or others
			logc.Infof(ctx, "Not implemented transaction type: %v, tx hash: %v", txType, tx.Hash)
		}
		return nil
	})
	if errors.Is(err, errs.ErrIdempotentOperation) {
		logc.Infof(ctx, "IdempotentOperation, tx hash: %v", tx.Hash)
		return nil
	}
	if err != nil {
		logc.Errorf(ctx, "UpdateRawTxStatusAndCreateTx err: %v, tx hash: %v", err, tx.Hash)
		return err
	}

	if txType == constants.TxTypeDeposit {
		status := string(constants.TxStatusSuccess)
		if confirmed.Status != 1 {
			status = string(constants.TxStatusFailed)
		}
		publishEvent(ctx, d.svcCtx, string(txType), event.ActionScanned, tx.From, tx.To,
			tx.Amount.String(), tx.TokenAddress, status, tx.Hash)
	}
	return nil
}
func (d *ChainScannerLogic) checkAndInitBalance(ctx context.Context, tx *types.Transaction, txDB *gorm.DB) error {
	hasInternalAddressType := false
	for _, at := range constants.GetInternalAddressTypes() {
		if at == constants.AddressType(tx.ToAddressType) {
			hasInternalAddressType = true
		}
	}
	if !hasInternalAddressType {
		return nil
	}
	// 首次分配资金 to 的 balance_tab 可能没插入，要初始化
	balance, err := d.balanceLogic.GetBalanceByAddressAndToken(ctx, tx.To, tx.TokenAddress)
	if err != nil {
		logc.Errorf(ctx, "GetBalanceByAddressAndToken err: %v, tx hash: %v", err, tx.Hash)
		return err
	}
	if balance != nil {
		return nil
	}
	logc.Infof(ctx, "checkAndInitBalance prepare to init balance tab, to address: %v, token address: %v", tx.To, tx.TokenAddress)
	balanceTabs := []*model.BalanceTab{
		{
			Address:      tx.To,
			TokenAddress: tx.TokenAddress,
			AddressType:  tx.ToAddressType,
			// 内部用的钱包有任务会自动更新链上余额
			Balance:     decimal.NewFromInt(0),
			LockBalance: decimal.NewFromInt(0),
			CreateTime:  time.Now(),
		},
	}
	return d.balanceLogic.BatchCreate(ctx, balanceTabs, 1000, txDB)
}

func (d *ChainScannerLogic) GetFromAndToAddressTab(ctx context.Context, from string, to string) (*model.AddressTab, *model.AddressTab, error) {
	fromAddressTab, err := d.addressLogic.GetByAddress(ctx, from)
	if err != nil {
		logc.Errorf(ctx, "GetByAddress err: %v, from address: %v", err, from)
		return nil, nil, err
	}
	toAddressTab, err := d.addressLogic.GetByAddress(ctx, to)
	if err != nil {
		logc.Errorf(ctx, "GetByAddress err: %v, to address: %v", err, to)
		return nil, nil, err
	}
	return fromAddressTab, toAddressTab, nil

}

func (d *ChainScannerLogic) DeterminTxType(fromAddressTab, toAddressTab *model.AddressTab) constants.TransactionType {
	txType := constants.TxTypeUnKnow
	if fromAddressTab == nil && toAddressTab == nil {
		// not need handle
		return txType
	}
	if fromAddressTab == nil && toAddressTab != nil {
		// from not in system and to in system, deposit
		txType = constants.TxTypeDeposit
	} else if fromAddressTab != nil && fromAddressTab.AddressType == constants.AddressTypeWithdraw.String() {
		// from in system and from is withdraw wallet, withdraw
		txType = constants.TxTypeWithdraw
	} else if fromAddressTab != nil && fromAddressTab.AddressType == constants.AddressTypeEOA.String() &&
		toAddressTab != nil && toAddressTab.AddressType == constants.AddressTypeCollect.String() {
		// from in system and from is eoa wallet and to is collect wallet, collection
		txType = constants.TxTypeCollection
	} else if fromAddressTab != nil &&
		toAddressTab != nil && toAddressTab.AddressType == constants.AddressTypeCold.String() {
		// from in system and from is collect wallet and to is cold wallet, hot to cold
		txType = constants.TxTypeHot2Cold
	} else if fromAddressTab != nil && fromAddressTab.AddressType == constants.AddressTypeCollect.String() &&
		toAddressTab != nil && (toAddressTab.AddressType == constants.AddressTypeWithdraw.String() || toAddressTab.AddressType == constants.AddressTypeFee.String()) {
		// from in system and from is collect wallet and to is withdraw or fee wallet, allocate
		txType = constants.TxTypeAllocate
	} else if fromAddressTab != nil && fromAddressTab.AddressType == constants.AddressTypeFee.String() &&
		toAddressTab != nil && toAddressTab.AddressType == constants.AddressTypeEOA.String() {
		// from in system and from is fee wallet and to is eoa wallet, support fee
		txType = constants.TxTypeDepositFee
	} else if fromAddressTab != nil && fromAddressTab.AddressType == constants.AddressTypeCold.String() &&
		// from in system and from is cold wallet and to in system, cold to hot
		toAddressTab != nil && (toAddressTab.AddressType == constants.AddressTypeCollect.String() || toAddressTab.AddressType == constants.AddressTypeWithdraw.String() || toAddressTab.AddressType == constants.AddressTypeFee.String()) {
		txType = constants.TxTypeCold2Hot
	} else {
		txType = constants.TxTypeAbnormal
	}
	return txType
}

func (d *ChainScannerLogic) DeterminNeedSupportFee(ctx context.Context, fromAddress string, needMinBal *big.Int) (bool, error) {
	bal, err := d.chainClient.GetBalance(ctx, fromAddress, "")
	if err != nil {
		logc.Errorf(ctx, "GetBalance err: %v", err)
		return false, err
	}

	if bal.Cmp(needMinBal) < 0 {
		return true, nil
	}
	return false, nil
}
