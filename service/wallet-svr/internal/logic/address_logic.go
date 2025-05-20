package logic

import (
	"context"
	"errors"
	"wallet-backend/internal/constants"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"

	"github.com/zeromicro/go-zero/core/logc"
	"gorm.io/gorm"
)

type IAddressLogic interface {
	GetByAddress(ctx context.Context, addr string) (*model.AddressTab, error)
	UpdateFeeDepositStatus(ctx context.Context, addr string, status constants.FeeDepositStatus) error
	BatchUpdateFeeDepositStatus(ctx context.Context, addrs []string, status constants.FeeDepositStatus) error
	ListByFeeDepositStatuses(ctx context.Context, statuses []constants.FeeDepositStatus, offset int, limit int) ([]*model.AddressTab, error)
}

type AddressLogic struct {
}

func NewAddressLogic() IAddressLogic {
	return &AddressLogic{}
}

func (l *AddressLogic) GetByAddress(ctx context.Context, addr string) (*model.AddressTab, error) {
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

func (l *AddressLogic) UpdateFeeDepositStatus(ctx context.Context, addr string, status constants.FeeDepositStatus) error {
	logc.Infof(ctx, "UpdateFeeDepositStatus addr: %v, FeeDepositStatus: %v", addr, status)
	tab := query.AddressTab
	_, err := tab.WithContext(ctx).Where(tab.Address.Eq(addr)).Update(tab.FeeDepositStatus, status.String())
	if err != nil {
		return err
	}
	return nil
}

func (l *AddressLogic) BatchUpdateFeeDepositStatus(ctx context.Context, addrs []string, status constants.FeeDepositStatus) error {
	logc.Infof(ctx, "BatchUpdateFeeDepositStatus addrs: %v, FeeDepositStatus: %v", addrs, status)
	tab := query.AddressTab
	_, err := tab.WithContext(ctx).Where(tab.Address.In(addrs...)).Update(tab.FeeDepositStatus, status.String())
	if err != nil {
		return err
	}
	return nil
}

func (l *AddressLogic) ListByFeeDepositStatuses(ctx context.Context, statuses []constants.FeeDepositStatus, offset int, limit int) ([]*model.AddressTab, error) {
	tab := query.AddressTab
	statusStrings := make([]string, len(statuses))
	for i, status := range statuses {
		statusStrings[i] = status.String()
	}
	addressTabs, err := tab.WithContext(ctx).Where(tab.FeeDepositStatus.In(statusStrings...)).Offset(offset).Limit(limit).Find()
	if err != nil {
		return nil, err
	}
	return addressTabs, nil
}
