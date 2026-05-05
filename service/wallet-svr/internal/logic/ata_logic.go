package logic

import (
	"context"
	"errors"

	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/zeromicro/go-zero/core/logc"
	"gorm.io/gorm"
)

type IATALogic interface {
	GetByATA(ctx context.Context, ata string) (*model.AtaTab, error)
	BatchCreate(ctx context.Context, ataTabs []*model.AtaTab, batchSize int, db *gorm.DB) error
	PageList(ctx context.Context, offset, pageSize int) ([]*model.AtaTab, error)
}

type ATALogic struct {
	svcCtx *svc.ServiceContext
}

func NewATALogic(serviceContext *svc.ServiceContext) IATALogic {
	return &ATALogic{
		svcCtx: serviceContext,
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

func (a *ATALogic) BatchCreate(ctx context.Context, ataTabs []*model.AtaTab, batchSize int, db *gorm.DB) error {
	if len(ataTabs) == 0 {
		return nil
	}
	if db == nil {
		db = a.svcCtx.DB
	}
	tab := query.AtaTab
	if db != nil {
		tab = &query.Use(db).AtaTab
	}
	err := tab.WithContext(ctx).CreateInBatches(ataTabs, batchSize)
	if err != nil {
		logc.Errorf(ctx, "BatchCreate ataTabs failed, err: %v", err)
		return err
	}
	return nil
}

func (a *ATALogic) PageList(ctx context.Context, offset, pageSize int) ([]*model.AtaTab, error) {
	tab := query.AtaTab
	ataTabs, err := tab.WithContext(ctx).Order(tab.ID.Desc()).Offset(offset).Limit(pageSize).Find()
	if err != nil {
		return nil, err
	}
	return ataTabs, nil
}
