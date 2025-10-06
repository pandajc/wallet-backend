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
	sigRpc   chainrpc.ISigRPCClient
}

func NewTransactionLogic() ITransactionLogic {
	return &TransactionLogic{}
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

func (l *TransactionLogic) SendRawTransaction(ctx context.Context, tx *types.TransactionDTO) error {
	if tx.ID == 0 || len(tx.TxSignHex) == 0 {
		return errors.New("transaction id or txSignHex is empty")
	}
	rawTxHex, err := l.chainRpc.BuildRawTx(ctx, types.TransactionDTO{
		FromAddress:  tx.FromAddress,
		ToAddress:    tx.ToAddress,
		TokenAddress: tx.TokenAddress,
		Amount:       tx.Amount,
		Nonce:        tx.Nonce,
		GasLimit:     tx.GasLimit,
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
	// todo update database
	// tx.BlockHash = txHash
	// tx.BlockNumber = big.NewInt(0)
	//  tx.Status = constants.TxStatusSuccess
	return l.UpdateRawTransaction(ctx, tx)

}
