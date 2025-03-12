package logic

import (
	"context"
	"time"
	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/patrickmn/go-cache"
	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/logc"
)

type ITokenLogic interface {
	GetTokenCollectThreshold(ctx context.Context, tokenAddress string) (decimal.Decimal, error)
}

type TokenLogic struct {
	svcCtx     *svc.ServiceContext
	tokenCache *cache.Cache
}

func NewTokenLogic(svcCtx *svc.ServiceContext) ITokenLogic {
	return &TokenLogic{
		svcCtx:     svcCtx,
		tokenCache: cache.New(1*time.Hour, 2*time.Hour),
	}
}

func (l *TokenLogic) GetTokenCollectThreshold(ctx context.Context, tokenAddress string) (decimal.Decimal, error) {

	// 尝试从缓存中获取阈值
	if threshold, found := l.tokenCache.Get(tokenAddress); found {
		return threshold.(decimal.Decimal), nil
	}

	// 缓存中未找到，从数据库查询
	allTokens, err := query.TokenTab.WithContext(ctx).Find()
	if err != nil {
		logc.Errorf(ctx, "Find err: %v", err)
		return decimal.Zero, err
	}

	// 将所有记录缓存起来
	for _, t := range allTokens {
		l.tokenCache.Set(t.TokenAddress, t.CollectThreshold, cache.DefaultExpiration)
	}

	// 再次尝试从缓存中获取所需的阈值
	if threshold, found := l.tokenCache.Get(tokenAddress); found {
		return threshold.(decimal.Decimal), nil
	}

	return decimal.Zero, nil

}
