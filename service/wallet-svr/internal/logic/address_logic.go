package logic

import (
	"context"
	"errors"
	"time"
	"wallet-backend/internal/constants"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/pb/walletsvr"

	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/logc"
	"gorm.io/gorm"
)

type IAddressLogic interface {
	GetByAddress(ctx context.Context, addr string) (*model.AddressTab, error)
	GetByID(ctx context.Context, id int64) (*model.AddressTab, error)
	UpdateFeeDepositStatus(ctx context.Context, addr string, status constants.FeeDepositStatus) error
	BatchUpdateFeeDepositStatus(ctx context.Context, addrs []string, status constants.FeeDepositStatus) error
	ListByFeeDepositStatuses(ctx context.Context, statuses []constants.FeeDepositStatus, offset int, limit int) ([]*model.AddressTab, error)
	PageList(ctx context.Context, offset, pageSize int) ([]*model.AddressTab, error)
	ApplyAccounts(ctx context.Context, count int) ([]*walletsvr.ApplyAccountsResp_Account, error)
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

func (l *AddressLogic) ApplyAccounts(ctx context.Context, count int) (accounts []*walletsvr.ApplyAccountsResp_Account, err error) {
	total := count
	// todo determine algorithm by chain
	alg := constants.SigAlgEcdsa
	pubKeys, err := l.sigRPCClient.GenerateKeyPairs(ctx, total, alg)
	if err != nil {
		logc.Errorf(ctx, "ApplyAccounts call GenerateKeyPairs err: %v", err)
		return nil, err
	}
	var addressTabs []*model.AddressTab
	var balanceTabs []*model.BalanceTab

	for _, pubKey := range pubKeys {
		addr, err := l.chainRpcClient.EncodePublicKeyToAddress(ctx, pubKey)
		if err != nil {
			logc.Errorf(ctx, "ApplyAccounts call EncodePublicKeyToAddress err: %v", err)
			return nil, err
		}
		accounts = append(accounts, &walletsvr.ApplyAccountsResp_Account{
			Address: addr,
			PubKey:  pubKey,
		})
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
	dbBatchSize := total
	err = query.Q.Transaction(func(tx *query.Query) error {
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
	if err != nil {
		logc.Errorf(ctx, "ApplyAccounts call Transaction err: %v", err)
		return nil, err
	}
	return accounts, err
}
