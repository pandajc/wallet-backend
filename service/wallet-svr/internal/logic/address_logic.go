package logic

import (
	"context"
	"errors"
	"wallet-backend/internal/constants"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/zeromicro/go-zero/core/logc"
	"gorm.io/gorm"
)

type IAddressLogic interface {
	GetByAddress(ctx context.Context, addr string) (*model.AddressTab, error)
	ListAddressByAddresses(ctx context.Context, addresses []string) ([]*model.AddressTab, error)
	GetByID(ctx context.Context, id int64) (*model.AddressTab, error)
	UpdateFeeDepositStatus(ctx context.Context, addr string, status constants.FeeDepositStatus) error
	BatchUpdateFeeDepositStatus(ctx context.Context, addrs []string, status constants.FeeDepositStatus) error
	ListByFeeDepositStatuses(ctx context.Context, statuses []constants.FeeDepositStatus, offset int, limit int) ([]*model.AddressTab, error)
	ListByAddressTypes(ctx context.Context, addressTypes []constants.AddressType, offset, limit int) ([]*model.AddressTab, error)
	PageList(ctx context.Context, offset, pageSize int) ([]*model.AddressTab, error)
	BatchCreate(ctx context.Context, addressTabs []*model.AddressTab, batchSize int, db *gorm.DB) error
}

type AddressLogic struct {
	svcCtx         *svc.ServiceContext
	chainRpcClient chainrpc.IChainRpcClient
	sigRPCClient   chainrpc.ISigRPCClient
}

func NewAddressLogic(svcCtx *svc.ServiceContext, chainClient chainrpc.IChainRpcClient,
	sigRpcClient chainrpc.ISigRPCClient) IAddressLogic {
	return &AddressLogic{
		svcCtx:         svcCtx,
		chainRpcClient: chainClient,
		sigRPCClient:   sigRpcClient,
	}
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

func (l *AddressLogic) GetByID(ctx context.Context, id int64) (*model.AddressTab, error) {
	tab := query.AddressTab
	addressTab, err := tab.WithContext(ctx).Where(tab.ID.Eq(id)).First()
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

func (l *AddressLogic) PageList(ctx context.Context, offset, pageSize int) ([]*model.AddressTab, error) {
	tab := query.AddressTab
	addressTabs, err := tab.WithContext(ctx).Order(tab.ID.Desc()).Offset(offset).Limit(pageSize).Find()
	if err != nil {
		return nil, err
	}
	return addressTabs, nil
}

func (l *AddressLogic) BatchCreate(ctx context.Context, addressTabs []*model.AddressTab, batchSize int, db *gorm.DB) error {
	if len(addressTabs) == 0 {
		return nil
	}
	if db == nil {
		db = l.svcCtx.DB
	}
	tab := query.AddressTab
	if db != nil {
		tab = &query.Use(db).AddressTab
	}
	err := tab.WithContext(ctx).CreateInBatches(addressTabs, batchSize)
	if err != nil {
		logc.Errorf(ctx, "BatchCreate addressTabs failed, err: %v", err)
		return err
	}
	return nil
}

func (l *AddressLogic) ListAddressByAddresses(ctx context.Context, addresses []string) ([]*model.AddressTab, error) {
	tab := query.AddressTab
	addressTabs, err := tab.WithContext(ctx).Where(tab.Address.In(addresses...)).Find()
	if err != nil {
		return nil, err
	}
	return addressTabs, nil
}

func (l *AddressLogic) ListByAddressTypes(ctx context.Context, addressTypes []constants.AddressType, offset, limit int) ([]*model.AddressTab, error) {
	tab := query.AddressTab
	if len(addressTypes) == 0 {
		return tab.WithContext(ctx).Order(tab.ID.Desc()).Offset(offset).Limit(limit).Find()
	}
	typeStrings := make([]string, len(addressTypes))
	for i, t := range addressTypes {
		typeStrings[i] = t.String()
	}
	addressTabs, err := tab.WithContext(ctx).Where(tab.AddressType.In(typeStrings...)).Order(tab.ID.Desc()).Offset(offset).Limit(limit).Find()
	if err != nil {
		return nil, err
	}
	return addressTabs, nil
}
