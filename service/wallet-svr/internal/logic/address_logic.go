package logic

import (
	"context"
	"errors"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"

	"gorm.io/gorm"
)

type IAddressLogic interface {
	GetByAddress(ctx context.Context, addr string) (*model.AddresseTab, error)
}

type AddressLogic struct {
}

func NewAddressLogic() IAddressLogic {
	return &AddressLogic{}
}

func (l *AddressLogic) GetByAddress(ctx context.Context, addr string) (*model.AddresseTab, error) {
	tab := query.AddresseTab
	addressTab, err := tab.WithContext(ctx).Where(tab.Address.Eq(addr)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return addressTab, nil
}
