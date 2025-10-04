package logic

import (
	"context"
	"errors"
	"time"
	"wallet-backend/internal/constants"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/types"

	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/logc"
)

type ITransactionLogic interface {
	CreateNoSignTransaction(ctx context.Context, tx *types.TransactionDTO) error
	BatchCreateNoSignTransaction(ctx context.Context, txs []*types.TransactionDTO) error
}

type TransactionLogic struct {
	chainRpc chainrpc.IChainRpcClient
}

func NewTransactionLogic() ITransactionLogic {
	return &TransactionLogic{}
}

func (l *TransactionLogic) CreateNoSignTransaction(ctx context.Context, tx *types.TransactionDTO) error {
	logc.Infof(ctx, "CreateNoSignTransaction tx: %v", tx)
	feeInfo, err := l.chainRpc.GetFeeInfo(ctx)
	if err != nil {
		logc.Errorf(ctx, "GetFeeInfo err: %v", err)
		return err
	}
	maxPriorityFeePerGas := feeInfo.GasTipCapWithLevels.High
	maxFeePerGas := feeInfo.MaxFeePerGas
	gasLimit, err := l.chainRpc.GetGasLimit(ctx, tx.TokenAddress)
	if err != nil {
		logc.Errorf(ctx, "GetGasLimit err: %v", err)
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

func (l *TransactionLogic) UpdateRawTransaction(ctx context.Context, tx *types.TransactionDTO) error {
	if tx.ID == 0 || len(tx.Hash) == 0 {
		return errors.New("transaction id or hash is empty")
	}
	do := query.TransactionRawTab.WithContext(ctx)
	if tx.ID > 0 {
		do = do.Where(query.TransactionRawTab.ID.Eq(tx.ID))
	} else if len(tx.Hash) > 0 {
		do = do.Where(query.TransactionRawTab.Hash.Eq(tx.Hash))
	}
	now := time.Now()
	_, err := do.Updates(model.TransactionRawTab{
		Status:      string(tx.Status),
		TxSignHex:   tx.TxSignHex,
		Hash:        tx.Hash,
		BlockHash:   tx.BlockHash,
		BlockNumber: tx.BlockNumber,
		UpdateTime:  &now,
	})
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
	feeInfo, err := l.chainRpc.GetFeeInfo(ctx)
	if err != nil {
		logc.Errorf(ctx, "GetFeeInfo err: %v", err)
		return err
	}
	maxPriorityFeePerGas := feeInfo.GasTipCapWithLevels.High
	maxFeePerGas := feeInfo.MaxFeePerGas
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

func (l *TransactionLogic) SendRawTransaction(ctx context.Context, tx *types.TransactionDTO) error {
	if tx.ID == 0 || len(tx.TxSignHex) == 0 {
		return errors.New("transaction id or txSignHex is empty")
	}
	// txHash, err := l.chainRpc.SendRawTransaction(ctx, tx.TxSignHex)

	return nil

}
