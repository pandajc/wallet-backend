package dao

import (
	"context"
)

// ILocalDao 定义本地数据访问层接口
type ILocalDao interface {
	// Put 存储键值对
	Put(ctx context.Context, key, value []byte) error
	// Get 根据键获取值
	Get(ctx context.Context, key []byte) ([]byte, error)
	// Delete 根据键删除值
	Delete(ctx context.Context, key []byte) error
	// Update 更新键值对
	Update(ctx context.Context, key, value []byte) error
	// BatchPut 批量存储键值对
	BatchPut(ctx context.Context, kvPairs map[string][]byte) error
	// Close 关闭数据库连接
	Close() error
}
