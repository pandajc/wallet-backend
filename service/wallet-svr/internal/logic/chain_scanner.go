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
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"

	"github.com/avast/retry-go"
	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/logc"
	"gorm.io/gorm"
)

type IChainScannerLogic interface {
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
	bloomFilterMgr   IBloomFilterMgr

	blockTxQueue          IQueue[*BlockTxFromChan]
	persistTxQueue        IQueue[*UpdateTxParams]
	persistTxDeadMsgQueue IQueue[*UpdateTxParams]
}

func NewChainScannerLogic(svcCtx *svc.ServiceContext,
	chainClient chainrpc.IChainRpcClient,
	addressLogic IAddressLogic,
	blockLogic IBlockLogic,
	transactionLogic ITransactionLogic,
	balanceLogic IBalanceLogic,
	tokenLogic ITokenLogic,
	internalLogic IInternalLogic,
	logicAdaptor ILogicAdaptor,
	bloomFilterMgr IBloomFilterMgr,
) IChainScannerLogic {

	return &ChainScannerLogic{
		svcCtx:           svcCtx,
		chainClient:      chainClient,
		addressLogic:     addressLogic,
		blockLogic:       blockLogic,
		transactionLogic: transactionLogic,
		balanceLogic:     balanceLogic,
		tokenLogic:       tokenLogic,
		internalLogic:    internalLogic,
		logicAdaptor:     logicAdaptor,
		bloomFilterMgr:   bloomFilterMgr,

		blockTxQueue:   NewLocalQueue[*BlockTxFromChan](100),
		persistTxQueue: NewLocalQueue[*UpdateTxParams](100),
	}
}

type BlockTxFromChan struct {
	Block        *types.Block
	Transactions []*types.Transaction
}

func (d *ChainScannerLogic) StartInternalTasks(ctx context.Context) {
	tasks := d.internalLogic.NewInternalTasks(ctx, d.svcCtx)
	for _, t := range tasks {
		t.StartTimerTask()
	}
	logc.Infof(ctx, "ChainScannerLogic internal tasks started")
}

func (d *ChainScannerLogic) StartScan(ctx context.Context) {
	logc.Infof(ctx, "ChainScannerLogic start")
	if d.svcCtx.Config.Business.UseBloomFilter {
		d.bloomFilterMgr.InitBloomFilter(ctx)
	}
	// 启动交易批处理协程（消费者）
	go d.blockTxQueue.Consume(ctx, d.processBlockTxs)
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

	for i := fromBlockNum; i <= toBlockNum; i++ {

		transactions, blockDTO, err := d.chainClient.GetTransactionsByBlockNum(ctx, big.NewInt(i))

		if err != nil {
			logc.Errorf(ctx, "GetTransaction break, err: %v", err)
			break
		}
		bt := &BlockTxFromChan{
			Block:        blockDTO,
			Transactions: transactions,
		}
		logc.Infof(ctx, "Block %v has %v transactions", blockDTO.BlockNumber, len(transactions))

		// 将整批交易发送到队列（生产者）
		err = d.blockTxQueue.Send(ctx, bt)
		if err != nil {
			logc.Errorf(ctx, "Send transaction batch to queue err: %v", err)
			break
		}
	}
}

// processBlockTxs 处理单批交易
func (d *ChainScannerLogic) processBlockTxs(ctx context.Context, bt *BlockTxFromChan) error {
	logc.Infof(ctx, "preparing processBlockTxs, block number: %v, tx count: %v", bt.Block.BlockNumber, len(bt.Transactions))
	txs := bt.Transactions
	block := bt.Block
	for _, tx := range txs {
		logc.Debugf(ctx, "processBlockTxs, tx: %v", tx)
		from := tx.From
		to := tx.To
		tokenAddr := tx.TokenAddress
		// todo 布隆
		fromAddressTab, toAddressTab, err := d.GetFromAndToAddressTab(ctx, from, to)
		if err != nil {
			logc.Errorf(ctx, "GetFromAndToAddressTab err: %v, from address: %v, to address: %v", err, from, to)
			continue
		}
		if len(tokenAddr) > 0 {
			// todo retry
			tokenTab, err := d.tokenLogic.GetTokenByAddress(ctx, tokenAddr)
			if err != nil {
				logc.Errorf(ctx, "GetTokenByAddress err: %v, tokenAddress: %v", err, tokenAddr)
				// 多次失败break
				break
			}
			if tokenTab == nil {
				logc.Infof(ctx, "Token %s not in system", tokenAddr)
				continue
			}
		}

		txType := d.DeterminTxType(fromAddressTab, toAddressTab)
		if txType == constants.TxTypeUnKnow {
			logc.Infof(ctx, "UnKnow transaction, from address: %v, to address: %v, tx hash: %v", from, to, tx.Hash)
			continue
		}
		if txType == constants.TxTypeAbnormal {
			logc.Errorf(ctx, "Abnormal transaction, from address: %v, to address: %v, tx hash: %v", from, to, tx.Hash)
			continue
		}
		logc.Infof(ctx, "Transaction type: %v, from address: %v, to address: %v, amount:%v, tx hash: %v", txType, from, to, tx.Amount, tx.Hash)

		confirmed, err := d.chainClient.GetTransactionReceipt(ctx, tx.Hash)
		if err != nil {
			logc.Errorf(ctx, "GetTransactionReceipt err: %v, tx hash: %v", err, tx.Hash)
			// todo retry
			// 重试多次失败break
			break
		}
		if confirmed == nil {
			logc.Errorf(ctx, "GetTransactionReceipt return nil, tx hash: %v", tx.Hash)
			continue
		}
		if confirmed.Status == 0 {
			logc.Infof(ctx, "Transaction failed, tx hash: %v", tx.Hash)
		}
		// 发送到持久化队列
		err = d.persistTxQueue.Send(ctx, &UpdateTxParams{
			Tx:        tx,
			Confirmed: confirmed,
			TxType:    txType,
		})
		if err != nil {
			logc.Errorf(ctx, "Send transaction to persist queue err: %v, tx hash: %v", err, tx.Hash)
			continue
		}
	}
	// todo retry
	err := d.blockLogic.InsertBlock(ctx, block)
	if err != nil {
		logc.Errorf(ctx, "InsertBlock err: %v, block number: %v", err, block.BlockNumber)
		return err
	}
	return nil
}

type UpdateTxParams struct {
	Tx        *types.Transaction
	Confirmed *types.TransactionConfirmed
	TxType    constants.TransactionType
}

func (d *ChainScannerLogic) updateTxWithRetry(ctx context.Context, params *UpdateTxParams) error {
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
	return err
}

func (d *ChainScannerLogic) updateTx(ctx context.Context, params *UpdateTxParams) error {

	tx := params.Tx
	confirmed := params.Confirmed
	txType := params.TxType

	db := d.svcCtx.DB

	err := db.Transaction(func(txDB *gorm.DB) (err error) {

		if txType != constants.TxTypeDeposit {
			err = d.transactionLogic.UpdateRawTxStatus(ctx, tx, confirmed, txDB)
			if err != nil {
				logc.Errorf(ctx, "UpdateRawTxStatus err: %v, tx hash: %v", err, tx.Hash)
				return err
			}
		}

		err = d.transactionLogic.CreateTxRecord(ctx, tx, confirmed, txDB)
		if err != nil {
			logc.Errorf(ctx, "CreateTxRecord err: %v, tx hash: %v", err, tx.Hash)
			return err
		}
		if txType == constants.TxTypeDeposit {
			// if solana, convert ata address to wallet address, meanwhile get token address, if eth just return input
			fromAddress, tokenAddress, err := d.logicAdaptor.GetWalletAndTokenByAta(ctx, tx.From, tx.TokenAddress)
			if err != nil {
				logc.Errorf(ctx, "ConvertFromAddress err: %v, tx hash: %v", err, tx.Hash)
				return err
			}
			if len(fromAddress) == 0 {
				logc.Errorf(ctx, "ConvertFromAddress return fromAddress is empty, input from %v, input token %v, tx hash: %v",
					tx.From, tx.TokenAddress, tx.Hash)
				return fmt.Errorf("from address not found")
			}
			err = d.balanceLogic.UpsertBalance(ctx, tx.To, tokenAddress, constants.AddressTypeEOA,
				decimal.NewFromBigInt(tx.Amount, 0), txDB)
			if err != nil {
				logc.Errorf(ctx, "UpsertBalance err: %v, tx hash: %v", err, tx.Hash)
				return err
			}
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
				addressTab.Address, tx.From, tx.To, tx.Amount, tx.Hash, tx.Status)
			if tx.Status == 1 {
				// 成功，把这笔交易锁定的余额去掉
				err = d.balanceLogic.DecreaseLockBalance(ctx, addressTab.Address, txRaw.TokenAddress,
					decimal.NewFromBigInt(tx.Amount, 0), txDB)
				if err != nil {
					logc.Errorf(ctx, "DecreaseLockBalance err: %v, tx hash: %v", err, tx.Hash)
					return err
				}
			} else {
				// 失败，回滚锁定的余额
				err = d.balanceLogic.RollbackLockBalance(ctx, addressTab.Address, txRaw.TokenAddress,
					decimal.NewFromBigInt(tx.Amount, 0), txDB)
				if err != nil {
					logc.Errorf(ctx, "RollbackLockBalance err: %v, tx hash: %v", err, tx.Hash)
					return err
				}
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
	return nil
}

func (d *ChainScannerLogic) GetFromAndToAddressTab(ctx context.Context, from string, to string) (*model.AddressTab, *model.AddressTab, error) {
	fromAddressTab, err := d.getAddressTabWithBloomFilter(ctx, from)
	if err != nil {
		logc.Errorf(ctx, "getAddressTabWithBloomFilter err: %v, from address: %v", err, from)
		return nil, nil, err
	}
	toAddressTab, err := d.getAddressTabWithBloomFilter(ctx, to)
	if err != nil {
		logc.Errorf(ctx, "getAddressTabWithBloomFilter err: %v, to address: %v", err, to)
		return nil, nil, err
	}
	return fromAddressTab, toAddressTab, nil

}

func (d *ChainScannerLogic) getAddressTabWithBloomFilter(ctx context.Context, addr string) (*model.AddressTab, error) {
	if !d.svcCtx.Config.Business.UseBloomFilter {
		return d.addressLogic.GetByAddress(ctx, addr)
	}
	isInSystem, err := d.bloomFilterMgr.Test(ctx, addr)
	if err != nil {
		logc.Errorf(ctx, "bloom filter mgr err: %v, preparing query from db", err)
	} else {
		// true 需要查db确认是否存在，false 肯定不存在
		if !isInSystem {
			logc.Debugf(ctx, "address %v not in bloom filter, return nil", addr)
			return nil, nil
		}
	}

	logc.Debugf(ctx, "bloom filter test address %v true, query from db", addr)
	addressTab, err := d.addressLogic.GetByAddress(ctx, addr)
	if err != nil {
		return nil, err
	}
	if addressTab == nil {
		logc.Debugf(ctx, "address %v not in db, bloom filter false positive, return nil", addr)
	}
	return addressTab, nil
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
