package logic

import (
	"context"
)

type IBalanceLogic interface {
	Hello(ctx context.Context) error
}

type BalanceLogic struct {
}

func NewBalanceLogic() IBalanceLogic {
	return &BalanceLogic{}
}

func (l *BalanceLogic) Hello(ctx context.Context) error {
	// query.BalanceTab.WithContext(ctx).
	return nil
}
