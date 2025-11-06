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

type IAccountLogic interface {
	GetByAddress(ctx context.Context, addr string) (*model.AddressTab, error)
	ApplyAccounts(ctx context.Context, count int) ([]*walletsvr.ApplyAccountsResp_Account, error)
}

type AccountLogic struct {
	svcCtx         *svc.ServiceContext
	chainRpcClient chainrpc.IChainRpcClient
	sigRPCClient   chainrpc.ISigRPCClient
}

func NewAccountLogic(svcCtx *svc.ServiceContext, chainClient chainrpc.IChainRpcClient,
	sigRpcClient chainrpc.ISigRPCClient) IAccountLogic {
	return &AccountLogic{
		svcCtx:         svcCtx,
		chainRpcClient: chainClient,
		sigRPCClient:   sigRpcClient,
	}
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

func (l *AccountLogic) ApplyAccounts(ctx context.Context, count int) (accounts []*walletsvr.ApplyAccountsResp_Account, err error) {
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
