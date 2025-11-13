package logic

import (
	"context"
	"math/rand"
	"time"
	"wallet-backend/internal/errs"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/patrickmn/go-cache"
	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/logc"
)

type ITokenLogic interface {
	GetTokenCollectThreshold(ctx context.Context, tokenAddress string) (decimal.Decimal, error)
	AddToken(ctx context.Context, tokenAddress string, collectThreshold decimal.Decimal) error
	GetTokenByAddress(ctx context.Context, tokenAddress string) (*model.TokenTab, error)
}

type TokenLogic struct {
	svcCtx      *svc.ServiceContext
	tokenCache  *cache.Cache
	chainClient chainrpc.IChainRpcClient
}

func NewTokenLogic(svcCtx *svc.ServiceContext, chainClient chainrpc.IChainRpcClient) ITokenLogic {
	return &TokenLogic{
		svcCtx:      svcCtx,
		tokenCache:  cache.New(time.Minute, time.Hour),
		chainClient: chainClient,
	}
}

func (l *TokenLogic) GetTokenCollectThreshold(ctx context.Context, tokenAddress string) (decimal.Decimal, error) {

	// 尝试从缓存中获取阈值
	if threshold, found := l.tokenCache.Get(tokenAddress); found {
		return threshold.(decimal.Decimal), nil
	}
	// todo 使用golang的原生锁加锁查库

	// 缓存中未找到，从数据库查询
	allTokens, err := query.TokenTab.WithContext(ctx).Find()
	if err != nil {
		logc.Errorf(ctx, "Find err: %v", err)
		return decimal.Zero, err
	}

	// 将所有记录缓存起来
	for _, t := range allTokens {
		// 过期时间改为加一个随机数，避免缓存雪崩
		randNum := rand.Intn(10)
		l.tokenCache.Set(t.TokenAddress, t.CollectThreshold, time.Hour+time.Duration(randNum)*time.Minute)
	}

	// 再次尝试从缓存中获取所需的阈值
	if threshold, found := l.tokenCache.Get(tokenAddress); found {
		return threshold.(decimal.Decimal), nil
	}

	return decimal.Zero, nil

}

// 写一个插入一条token_tab记录的方法
func (l *TokenLogic) AddToken(ctx context.Context, tokenAddress string, collectThreshold decimal.Decimal) error {
	tokenTab, err := l.GetTokenByAddress(ctx, tokenAddress)
	if err != nil {
		logc.Errorf(ctx, "GetTokenByAddress err: %v", err)
		return err
	}
	if tokenTab != nil {
		return errs.NewParamErr("token already exists")
	}
	tokenName, err := l.chainClient.GetTokenName(ctx, tokenAddress)
	if err != nil {
		logc.Errorf(ctx, "GetTokenName err: %v", err)
		return err
	}
	decimals, err := l.chainClient.GetTokenDecimals(ctx, tokenAddress)
	if err != nil {
		logc.Errorf(ctx, "GetTokenDecimals err: %v", err)
		return err
	}
	tokenSymbol, err := l.chainClient.GetTokenSymbol(ctx, tokenAddress)
	if err != nil {
		logc.Errorf(ctx, "GetTokenSymbol err: %v", err)
		return err
	}
	newToken := &model.TokenTab{
		TokenAddress:     tokenAddress,
		CollectThreshold: collectThreshold,
		Decimals:         int16(decimals),
		TokenName:        tokenName,
		TokenSymbol:      tokenSymbol,
		CreateTime:       time.Now(),
	}

	err = query.TokenTab.WithContext(ctx).Create(newToken)
	if err != nil {
		logc.Errorf(ctx, "Create err: %v", err)
		return err
	}
	return nil
}

// GetTokenByAddress 根据token地址获取token记录
func (l *TokenLogic) GetTokenByAddress(ctx context.Context, tokenAddress string) (*model.TokenTab, error) {
	// 尝试从缓存中获取token记录
	if tokenTab, found := l.tokenCache.Get(tokenAddress); found {
		return tokenTab.(*model.TokenTab), nil
	}

	tokenTab, err := query.TokenTab.WithContext(ctx).Where(query.TokenTab.TokenAddress.Eq(tokenAddress)).First()
	if err != nil {
		logc.Errorf(ctx, "First err: %v", err)
		return nil, err
	}
	// 缓存token记录
	l.tokenCache.Set(tokenAddress, tokenTab, time.Minute)

	return tokenTab, nil
}
