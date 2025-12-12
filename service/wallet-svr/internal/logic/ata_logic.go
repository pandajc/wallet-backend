package logic

import (
	"context"
	"errors"

	"wallet-backend/internal/errs"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/zeromicro/go-zero/core/logc"
	"gorm.io/gorm"
)

type IATALogic interface {
	GetByATA(ctx context.Context, ata string) (*model.AtaTab, error)
	InsertATA(ctx context.Context, address, tokenAddress string) error
}

type ATALogic struct {
	serviceContext *svc.ServiceContext
	chainRpcClient chainrpc.IChainRpcClient
	AddressLogic   IAddressLogic
}

func NewATALogic(serviceContext *svc.ServiceContext, chainRpcClient chainrpc.IChainRpcClient, addressLogic IAddressLogic) IATALogic {
	return &ATALogic{
		serviceContext: serviceContext,
		chainRpcClient: chainRpcClient,
		AddressLogic:   addressLogic,
	}
}

func (a *ATALogic) GetByATA(ctx context.Context, ata string) (*model.AtaTab, error) {
	ataTab, err := query.AtaTab.WithContext(ctx).Where(query.AtaTab.Ata.Eq(ata)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return ataTab, nil
}

func (a *ATALogic) InsertATA(ctx context.Context, address, tokenAddress string) error {
	addressTab, err := a.AddressLogic.GetByAddress(ctx, address)
	if err != nil {
		logc.Errorf(ctx, "GetByAddress err: %v", err)
		return err
	}
	if addressTab == nil {
		return errs.NewParamErr("address not exists")
	}
	ata, err := a.chainRpcClient.FindAtaByWalletAndTokenAddress(ctx, address, tokenAddress)
	if err != nil {
		logc.Errorf(ctx, "FindAtaByWalletAndTokenAddress err: %v", err)
		return err
	}
	err = query.AtaTab.WithContext(ctx).Create(&model.AtaTab{
		Ata:          ata,
		TokenAddress: tokenAddress,
		Address:      address,
	})
	if err != nil {
		return err
	}
	return nil
}

// 根据钱包地址和token地址获取ATA地址
func (a *ATALogic) GetAtaByAddressAndTokenAddress(ctx context.Context, address, tokenAddress string) (string, error) {
	ataTab, err := query.AtaTab.WithContext(ctx).Where(query.AtaTab.Address.Eq(address),
		query.AtaTab.TokenAddress.Eq(tokenAddress)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "", nil
		}
		return "", err
	}
	return ataTab.Ata, nil
}
