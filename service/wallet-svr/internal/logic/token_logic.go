package logic

import (
	"context"
	"errors"
	"math/rand"
	"sync"
	"time"
	"wallet-backend/internal/errs"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/logc"
	"gorm.io/gorm"
)

type ITokenLogic interface {
	GetTokenCollectThreshold(ctx context.Context, tokenAddress string) (decimal.Decimal, error)
	AddToken(ctx context.Context, tokenAddress, collectThresholdStr string, txDb *gorm.DB) error
	GetTokenByAddress(ctx context.Context, tokenAddress string) (*model.TokenTab, error)
	ListAllToken(ctx context.Context) ([]*model.TokenTab, error)
}

type TokenLogic struct {
	svcCtx      *svc.ServiceContext
	chainClient chainrpc.IChainRpcClient
	ataLogic    IATALogic
}

func NewTokenLogic(svcCtx *svc.ServiceContext, chainClient chainrpc.IChainRpcClient, ataLogic IATALogic) ITokenLogic {
	return &TokenLogic{
		svcCtx:      svcCtx,
		chainClient: chainClient,
		ataLogic:    ataLogic,
	}
}

func (l *TokenLogic) GetTokenCollectThreshold(ctx context.Context, tokenAddress string) (decimal.Decimal, error) {

	cacheKey := "tokenCollectThreshold:" + tokenAddress

	// 尝试从缓存中获取阈值
	if threshold, found := l.svcCtx.LocalCache.Get(cacheKey); found {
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
		l.svcCtx.LocalCache.Set(cacheKey, t.CollectThreshold, time.Hour+time.Duration(randNum)*time.Minute)
	}

	// 再次尝试从缓存中获取所需的阈值
	if threshold, found := l.svcCtx.LocalCache.Get(cacheKey); found {
		return threshold.(decimal.Decimal), nil
	}

	return decimal.Zero, nil

}

func AA(fs []func() error) {

	wg := sync.WaitGroup{}
	wg.Add(len(fs))
	var err error
	for _, f := range fs {
		err = f()
		if err != nil {
			break
		}
	}

}

func (l *TokenLogic) AddToken(ctx context.Context, tokenAddress, collectThresholdStr string, txDb *gorm.DB) error {
	collectThreshold, err := decimal.NewFromString(collectThresholdStr)
	if err != nil {
		logc.Errorf(ctx, "NewFromString err: %v", err)
		return errs.NewParamErr("collectThreshold format error")
	}
	tokenTab, err := l.queryToken(ctx, tokenAddress)
	if err != nil {
		logc.Errorf(ctx, "queryToken err: %v", err)
		return err
	}
	if tokenTab != nil {
		return errs.NewParamErr("token already exists")
	}

	tokenInfo, err := l.chainClient.GetTokenInfo(ctx, tokenAddress)
	if err != nil {
		logc.Errorf(ctx, "GetTokenInfo err: %v", err)
		return err
	}
	newToken := &model.TokenTab{
		TokenAddress:     tokenAddress,
		CollectThreshold: collectThreshold,
		Decimals:         int16(tokenInfo.Decimals),
		TokenName:        tokenInfo.Name,
		TokenSymbol:      tokenInfo.Symbol,
		CreateTime:       time.Now(),
	}
	tt := query.TokenTab
	if txDb != nil {
		tt = &query.Use(txDb).TokenTab
	}
	err = tt.WithContext(ctx).Create(newToken)
	if err != nil {
		logc.Errorf(ctx, "Create err: %v", err)
		return err
	}
	return nil
}

// GetTokenByAddress 根据token地址获取token记录
func (l *TokenLogic) GetTokenByAddress(ctx context.Context, tokenAddress string) (*model.TokenTab, error) {
	cacheKey := "tokenTab:" + tokenAddress
	// 尝试从缓存中获取token记录
	if tokenTab, found := l.svcCtx.LocalCache.Get(cacheKey); found {
		return tokenTab.(*model.TokenTab), nil
	}
	tokenTab, err := l.queryToken(ctx, tokenAddress)
	if err != nil {
		logc.Errorf(ctx, "queryToken err: %v", err)
		return nil, err
	}
	if tokenTab == nil {
		return nil, errs.NewParamErr("invalid token address " + tokenAddress)
	}
	// 缓存token记录
	l.svcCtx.LocalCache.Set(cacheKey, tokenTab, time.Minute)

	return tokenTab, nil
}

// queryToken 查询token记录
func (l *TokenLogic) queryToken(ctx context.Context, tokenAddress string) (*model.TokenTab, error) {
	tokenTab, err := query.TokenTab.WithContext(ctx).Where(query.TokenTab.TokenAddress.Eq(tokenAddress)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		logc.Errorf(ctx, "First err: %v", err)
		return nil, err
	}
	return tokenTab, nil
}

// ListAllToken 查询所有token记录
func (l *TokenLogic) ListAllToken(ctx context.Context) ([]*model.TokenTab, error) {
	return query.TokenTab.WithContext(ctx).Find()
}
