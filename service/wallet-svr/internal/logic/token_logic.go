package logic

import (
	"context"
)

type ITokenLogic interface {
	Hello(ctx context.Context) error
}

type TokenLogic struct {
}

func NewTokenLogic() ITokenLogic {
	return &TokenLogic{}
}

func (l *TokenLogic) Hello(ctx context.Context) error {
	return nil
}
