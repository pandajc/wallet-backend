package logic

import (
	"context"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
)

type IBlockLogic interface {
	InsertBlock(ctx context.Context, block *model.BlockTab) error
	GetLatestBlock(ctx context.Context) (*model.BlockTab, error)
}

type BlockLogic struct {
}

func NewBlockLogic() IBlockLogic {
	return &BlockLogic{}
}

func (l *BlockLogic) InsertBlock(ctx context.Context, block *model.BlockTab) error {
	return query.Q.BlockTab.WithContext(ctx).Create(block)
}

func (l *BlockLogic) GetLatestBlock(ctx context.Context) (*model.BlockTab, error) {
	return query.Q.BlockTab.WithContext(ctx).Order(query.BlockTab.BlockNumber.Desc()).First()
}
