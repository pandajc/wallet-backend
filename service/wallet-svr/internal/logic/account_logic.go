package logic

import (
	"context"
	"errors"
	"time"
	"wallet-backend/internal/constants"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"

	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/logc"
	"gorm.io/gorm"
)

type IAccountLogic interface {
	GetByAddress(ctx context.Context, addr string) (*model.AddressTab, error)
}

type AccountLogic struct {
}

func NewAccountLogic() IAccountLogic {
	return &AccountLogic{}
}

func (l *AccountLogic) GetByAddress(ctx context.Context, addr string) (*model.AddressTab, error) {
	tab := query.AddressTab
	addressTab, err := tab.WithContext(ctx).Where(tab.Address.Eq(addr)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return addressTab, nil
}

func (l *AccountLogic) ApplyAddresses(ctx context.Context) error {
	// todo rpc generate public key and private key
	total := 100
	var addressTabs []*model.AddressTab
	var balanceTabs []*model.BalanceTab
	for i := 0; i < total; i++ {
		// todo
		addr := "0x" + "123"
		pubKey := "0x123"
		addressTabs = append(addressTabs, &model.AddressTab{
			AddressType: constants.AddressTypeEOA.String(),
			Address:     addr,
			PublicKey:   pubKey,
			CreateTime:  time.Now(),
		})
		balanceTabs = append(balanceTabs, &model.BalanceTab{
			Address:      addr,
			TokenAddress: "",
			Balance:      decimal.NewFromInt(0),
			LockBalance:  decimal.NewFromInt(0),
			CreateTime:   time.Now(),
			UpdateTime:   nil,
		})
	}

	dbBatchSize := 100
	err := query.Q.Transaction(func(tx *query.Query) error {
		err := query.AddressTab.WithContext(ctx).CreateInBatches(addressTabs, dbBatchSize)
		if err != nil {
			logc.Errorf(ctx, "ApplyAddresses call AddressTab CreateInBatches err: %v", err)
			return err
		}
		err = query.BalanceTab.WithContext(ctx).CreateInBatches(balanceTabs, dbBatchSize)
		logc.Errorf(ctx, "ApplyAddresses call BalanceTab CreateInBatches err: %v", err)
		if err != nil {
			return err
		}
		return nil
	})
	return err
}
