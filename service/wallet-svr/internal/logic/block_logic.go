package logic

import (
	"context"
)

type IBlockLogic interface {
	Hello(ctx context.Context) error
}

type BlockLogic struct {
}

func NewBlockLogic() IBlockLogic {
	return &BlockLogic{}
}

func (l *BlockLogic) Hello(ctx context.Context) error {
	return nil
}
