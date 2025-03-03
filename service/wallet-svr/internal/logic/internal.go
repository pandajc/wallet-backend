package logic

import (
	"context"
	"math/big"
	"wallet-backend/internal/constants"
	"wallet-backend/internal/utils"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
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
}

func NewInternalLogic() IInternalLogic {
	return &InternalLogic{}
}

func (l *InternalLogic) Collect(ctx context.Context) {
	offset := 0
	limit := 100
	// todo
	toAddress := ""
	// todo
	collectNativeTokenRemainAmount := big.NewInt(0)
	addressTypes := []constants.AddressType{constants.AddressTypeEOA}
	for {
		bals, err := l.balanceLogic.ListBalanceByAddressType(ctx, offset, limit, addressTypes)
		if err != nil {
			logc.Errorf(ctx, "ListBalanceByAddressType err: %v", err)
			continue
		}
		if len(bals) == 0 {
			break
		}
		for _, b := range bals {
			threshold, err := l.tokenLogic.GetTokenCollectThreshold(ctx, b.TokenAddress)
			if err != nil {
				logc.Errorf(ctx, "GetTokenCollectThreshold err: %v", err)
				continue
			}
			bal, err := l.chainRpcClient.GetBalance(ctx, b.Address, b.TokenAddress)
			if err != nil {
				logc.Errorf(ctx, "GetBalance err: %v", err)
				continue
			}

			if decimal.NewFromBigInt(big.NewInt(0).Sub(bal, collectNativeTokenRemainAmount), 0).Compare(threshold) < 0 {
				continue
			}

			amount := bal
			if utils.IsNativeToken(b.TokenAddress) {
				amount = big.NewInt(0).Sub(bal, collectNativeTokenRemainAmount)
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
}
