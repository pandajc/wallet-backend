package logic

import (
	"context"

	"github.com/shopspring/decimal"
)

type ITokenLogic interface {
	GetTokenCollectThreshold(ctx context.Context, tokenAddress string) (decimal.Decimal, error)
}

type TokenLogic struct {
}

func NewTokenLogic() ITokenLogic {
	return &TokenLogic{}
}

func (l *TokenLogic) GetTokenCollectThreshold(ctx context.Context, tokenAddress string) (decimal.Decimal, error) {
	// query.TokenTab.WithContext(ctx).Find()
	return decimal.Zero, nil
}
