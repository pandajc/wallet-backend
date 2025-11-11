package logic

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"wallet-backend/internal/constants"
	"wallet-backend/internal/errs"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"

	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/logc"
	"gorm.io/gorm"
)

type ChainScannerLogic struct {
	svcCtx           *svc.ServiceContext
	chainClient      chainrpc.IChainRpcClient
	addressLogic     IAddressLogic
	blockLogic       IBlockLogic
	transactionLogic ITransactionLogic
	balanceLogic     IBalanceLogic
	TxChan           chan *BlockTxFromChan // 新增：交易批处理通道
}

func NewChainScannerLogic(svcCtx *svc.ServiceContext,
	chainClient chainrpc.IChainRpcClient,
	addressLogic IAddressLogic,
	blockLogic IBlockLogic,
	transactionLogic ITransactionLogic,
	balanceLogic IBalanceLogic,
) *ChainScannerLogic {

	return &ChainScannerLogic{
		svcCtx:           svcCtx,
		chainClient:      chainClient,
		addressLogic:     addressLogic,
		blockLogic:       blockLogic,
		transactionLogic: transactionLogic,
		balanceLogic:     balanceLogic,
		// config chan size
		TxChan: make(chan *BlockTxFromChan, 100), // 初始化带缓冲通道
	}
}

type BlockTxFromChan struct {
	Block        *types.Block
	Transactions []*types.Transaction
}

func (d *ChainScannerLogic) StartScanTask(ctx context.Context) {
	logc.Infof(ctx, "ChainScannerLogic start")

	// 启动交易批处理协程（消费者）
	go d.consumeTransactionBatches(ctx)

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
	// todo config confirmations

	confirmations := 6
	latestConfirmedBlockNum := latestBlockNum - uint64(confirmations) - 1
	fromBlockNum := int64(latestConfirmedBlockNum)
	toBlockNum := int64(latestConfirmedBlockNum)
	if lastBlockFromDB != nil {
		toBlockNum = int64(lastBlockFromDB.BlockNumber + 1)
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

		// 将整批交易发送到通道（生产者）
		d.TxChan <- bt
	}
}

// 新增：消费通道中的交易批数据
func (d *ChainScannerLogic) consumeTransactionBatches(ctx context.Context) {
	logc.Infof(ctx, "consumeTransactionBatches start")
	for bt := range d.TxChan {
		logc.Infof(ctx, "preparing consumeTransactionBatches, block number: %v, tx count: %v", bt.Block.BlockNumber, len(bt.Transactions))
		err := d.processTransactionsBatch(ctx, bt)
		if err != nil {
			logc.Errorf(ctx, "processTransactionsBatch err: %v, block number: %v", err, bt.Block.BlockNumber)
		}
	}
}

// 新增：处理单批交易
func (d *ChainScannerLogic) processTransactionsBatch(ctx context.Context, bt *BlockTxFromChan) error {
	txs := bt.Transactions
	block := bt.Block
	for _, tx := range txs {
		logc.Infof(ctx, "processTransactionsBatch, tx: %v", tx)

		from := tx.From
		to := tx.To
		fromAddressTab, toAddressTab, err := d.GetFromAndToAddressTab(ctx, from, to)
		if err != nil {
			logc.Errorf(ctx, "GetFromAndToAddressTab err: %v, from address: %v, to address: %v", err, from, to)
			continue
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
		// 检查交易是否已确认
		confirmed, err := d.chainClient.GetTransactionReceipt(ctx, tx.Hash)
		if err != nil {
			logc.Errorf(ctx, "GetTransactionReceipt err: %v, tx hash: %v", err, tx.Hash)
			// todo retry
			continue
		}
		if confirmed.Status == 0 {
			logc.Infof(ctx, "Transaction not confirmed, tx hash: %v", tx.Hash)
			continue
		}
		db := d.svcCtx.DB
		// todo retry
		err = db.Transaction(func(txDB *gorm.DB) error {
			err := d.transactionLogic.UpdateRawTxStatus(ctx, tx, confirmed, txDB)
			if err != nil {
				return err
			}
			err = d.transactionLogic.CreateTxRecord(ctx, tx, confirmed, txDB)
			if err != nil {
				return err
			}
			switch txType {
			case constants.TxTypeDeposit:
				// 处理存款交易
				err = d.balanceLogic.UpsertBalance(ctx, tx.To, tx.TokenAddress, constants.AddressTypeEOA,
					decimal.NewFromBigInt(tx.Amount, 0), txDB)
				if err != nil {
					logc.Errorf(ctx, "UpsertBalance err: %v, tx hash: %v", err, tx.Hash)
					return err
				}

			case constants.TxTypeWithdraw:
				// 处理取款交易
				// from-withdraw wallet, to-external wallet
				txRaw, err := d.transactionLogic.GetRawTransactionByHash(ctx, tx.Hash)
				if err != nil {
					logc.Errorf(ctx, "GetRawTransactionByHash err: %v, tx hash: %v", err, tx.Hash)
					return err
				}
				if txRaw == nil {
					return fmt.Errorf("raw transaction not found, tx hash: %v", tx.Hash)
				}
				addressTab, err := d.addressLogic.GetByID(ctx, txRaw.AddressID)
				if err != nil {
					logc.Errorf(ctx, "GetByID err: %v, address id: %v", err, txRaw.AddressID)
					return err
				}
				if addressTab == nil {
					return fmt.Errorf("address tab not found, address id: %v", txRaw.AddressID)
				}

				err = d.balanceLogic.DecreaseLockBalance(ctx, addressTab.Address, tx.TokenAddress,
					decimal.NewFromBigInt(tx.Amount, 0), txDB)
				if err != nil {
					logc.Errorf(ctx, "DecreaseLockBalance err: %v, tx hash: %v", err, tx.Hash)
					return err
				}
			case constants.TxTypeCollection:
				// 处理归集交易
			}

			return nil
		})
		if errors.Is(err, errs.ErrIdempotentOperation) {
			logc.Infof(ctx, "IdempotentOperation, tx hash: %v", tx.Hash)
			continue
		}
		if err != nil {
			logc.Errorf(ctx, "UpdateRawTxStatusAndCreateTx err: %v, tx hash: %v", err, tx.Hash)
			continue
		}

	}
	err := d.blockLogic.InsertBlock(ctx, block)
	if err != nil {
		logc.Errorf(ctx, "InsertBlock err: %v, block number: %v", err, block.BlockNumber)
		return err
	}
	return nil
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
