package logic

import (
	"context"
	"math/big"
	"wallet-backend/internal/constants"
	"wallet-backend/internal/utils"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"

	"github.com/shopspring/decimal"

	"github.com/zeromicro/go-zero/core/logc"
)

type IInternalLogic interface {
}

type InternalLogic struct {
	chainRpcClient   chainrpc.IChainRpcClient
	balanceLogic     IBalanceLogic
	transactionLogic ITransactionLogic
	tokenLogic       ITokenLogic
	addressLogic     IAddressLogic
	svcCtx           *svc.ServiceContext
}

func NewInternalLogic() IInternalLogic {
	return &InternalLogic{}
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
			continue
		}
		if len(bals) == 0 {
			break
		}
		l.collectToken(ctx, bals)
		offset += limit
	}
}

func (l *InternalLogic) collectToken(ctx context.Context, bals []*model.BalanceTab) {

	config := l.svcCtx.Config
	toAddress := config.CollectWalletAddresses[0]
	collectNativeTokenRemainAmount := config.CollectNativeTokenRemainAmount
	for _, b := range bals {
		threshold, err := l.tokenLogic.GetTokenCollectThreshold(ctx, b.TokenAddress)
		if err != nil {
			logc.Errorf(ctx, "GetTokenCollectThreshold err: %v", err)
			continue
		}
		nativeBal, err := l.chainRpcClient.GetBalance(ctx, b.Address, "")
		if err != nil {
			logc.Errorf(ctx, "GetBalance err: %v", err)
			continue
		}
		var amount *big.Int
		if utils.IsNativeToken(b.TokenAddress) {
			// 减掉
			if decimal.NewFromBigInt(big.NewInt(0).Sub(nativeBal, collectNativeTokenRemainAmount), 0).Compare(threshold) < 0 {
				continue
			}
			amount = big.NewInt(0).Sub(nativeBal, collectNativeTokenRemainAmount)

		} else {
			tokenBal, err := l.chainRpcClient.GetBalance(ctx, b.Address, b.TokenAddress)
			if err != nil {
				logc.Errorf(ctx, "GetBalance err: %v", err)
				continue
			}
			// 未达到归集标准
			if decimal.NewFromBigInt(tokenBal, 0).Cmp(threshold) <= 0 {
				continue
			}
			// native token 余额不足，需要打手续费
			if nativeBal.Cmp(config.MinNativeTokenAmountForFee) < 0 {
				err = l.addressLogic.UpdateFeeDepositStatus(ctx, b.Address, constants.FeeDepositStatusTodo)
				if err != nil {
					logc.Errorf(ctx, "UpdateFeeDepositStatus err: %v", err)
				}
				continue
			}
			amount = tokenBal
		}
		if amount == nil {
			continue
		}
		err = l.transactionLogic.CreateInternalTransaction(ctx, &types.TransactionDTO{
			Txtype:       constants.TxTypeCollection,
			FromAddress:  b.Address,
			ToAddress:    toAddress,
			TokenAddress: b.TokenAddress,
			Amount:       amount,
		})
		if err != nil {
			logc.Errorf(ctx, "CreateInternalTransaction err: %v", err)
			continue
		}
	}

}
