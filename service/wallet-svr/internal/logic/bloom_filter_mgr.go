package logic

import (
	"context"
	"time"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/bits-and-blooms/bloom/v3"
	"github.com/zeromicro/go-zero/core/logc"
)

type IBloomFilterMgr interface {
	InitBloomFilter(ctx context.Context) error
	Test(ctx context.Context, str string) (bool, error)
	Add(ctx context.Context, str string) error
}

type BloomFilterInMemMgr struct {
	svcCtx       *svc.ServiceContext
	filter       *bloom.BloomFilter
	addressLogic IAddressLogic
}

// 预留 redis 实现

func NewBloomFilterInMemMgr(svcCtx *svc.ServiceContext, addressLogic IAddressLogic) IBloomFilterMgr {
	return &BloomFilterInMemMgr{
		svcCtx: svcCtx,
		// 初始化bloom filter
		// 正式使用应该可配置filter大小和错误率
		filter:       bloom.NewWithEstimates(10000, 0.1),
		addressLogic: addressLogic,
	}
}

func (b *BloomFilterInMemMgr) InitBloomFilter(ctx context.Context) error {
	if !b.svcCtx.Config.Business.UseBloomFilter {
		logc.Infof(ctx, "Not use bloom filter")
		return nil
	}
	logc.Infof(ctx, "Init bloom filter start...")

	startTime := time.Now()
	offset := 0
	// 正式使用要很大
	pageSize := 10
	total := 0
	for {
		addressTabs, err := b.addressLogic.PageList(ctx, offset, pageSize)
		if err != nil {
			logc.Errorf(ctx, "PageList err: %v", err)
			return err
		}
		if len(addressTabs) == 0 {
			break
		}
		for _, addressTab := range addressTabs {
			logc.Debugf(ctx, "Bloom filter add address: %v", addressTab.Address)
			b.filter.AddString(addressTab.Address)
		}
		offset += pageSize
		total += len(addressTabs)
	}
	logc.Infof(ctx, "Init bloom filter done, cost: %v, total: %v", time.Since(startTime), total)

	return nil
}

func (b *BloomFilterInMemMgr) Test(ctx context.Context, str string) (bool, error) {
	return b.filter.TestString(str), nil
}

func (b *BloomFilterInMemMgr) Add(ctx context.Context, str string) error {
	b.filter.AddString(str)
	return nil
}
