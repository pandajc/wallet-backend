package logic

import (
	"context"
	"wallet-backend/internal/constants"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"

	"gorm.io/gen/field"
)

type IBalanceLogic interface {
	ListBalanceByAddressType(ctx context.Context, offset, limit int,
		addressTypes []constants.AddressType, feeDepositStatuses []constants.FeeDepositStatus) (list []*model.BalanceTab, err error)
}

type BalanceLogic struct {
}

func NewBalanceLogic() IBalanceLogic {
	return &BalanceLogic{}
}

func (l *BalanceLogic) ListBalanceByAddressType(ctx context.Context, offset, limit int,
	addressTypes []constants.AddressType, feeDepositStatuses []constants.FeeDepositStatus) (list []*model.BalanceTab, err error) {
	bt := query.BalanceTab
	if len(addressTypes) > 0 {
		var ats []string
		for _, a := range addressTypes {
			ats = append(ats, a.String())
		}
		bt.Where(bt.AddressType.In(ats...))
	}
	joinOnConds := []field.Expr{
		query.AddressTab.Address.EqCol(bt.Address),
	}
	if len(feeDepositStatuses) > 0 {
		var fds []string
		for _, a := range feeDepositStatuses {
			fds = append(fds, a.String())
		}
		joinOnConds = append(joinOnConds, query.AddressTab.FeeDepositStatus.In(fds...))
	}
	return bt.WithContext(ctx).Join(query.AddressTab, joinOnConds...).Limit(limit).Offset(offset).Find()
}
