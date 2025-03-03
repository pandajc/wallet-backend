package logic

import (
	"context"
	"wallet-backend/internal/constants"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
)

type IBalanceLogic interface {
	ListBalanceByAddressType(ctx context.Context, offset, limit int,
		addressTypes []constants.AddressType) (list []*model.BalanceTab, err error)
}

type BalanceLogic struct {
}

func NewBalanceLogic() IBalanceLogic {
	return &BalanceLogic{}
}

func (l *BalanceLogic) ListBalanceByAddressType(ctx context.Context, offset, limit int,
	addressTypes []constants.AddressType) (list []*model.BalanceTab, err error) {
	bt := query.BalanceTab
	if len(addressTypes) > 0 {
		var ats []string
		for _, a := range addressTypes {
			ats = append(ats, a.String())
		}
		bt.Where(bt.AddressType.In(ats...))
	}
	return bt.WithContext(ctx).Limit(limit).Offset(offset).Find()
}
