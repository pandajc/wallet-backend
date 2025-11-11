package logic

import (
	"context"
	"time"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/types"
)

type IBlockLogic interface {
	InsertBlock(ctx context.Context, block *types.Block) error

	GetLatestBlock(ctx context.Context) (*model.BlockTab, error)
}

type BlockLogic struct {
}

func NewBlockLogic() IBlockLogic {
	return &BlockLogic{}
}

func (l *BlockLogic) InsertBlock(ctx context.Context, block *types.Block) error {
	return query.Q.BlockTab.WithContext(ctx).Create(&model.BlockTab{
		BlockNumber: block.BlockNumber.Int64(),
		Hash:        block.BlockHash,
		ParentHash:  block.ParentHash,
		Timestamp:   block.Timestamp,
		CreateTime:  time.Now(),
	})
}

func (l *BlockLogic) GetLatestBlock(ctx context.Context) (*model.BlockTab, error) {
	return query.Q.BlockTab.WithContext(ctx).Order(query.BlockTab.BlockNumber.Desc()).First()
}
