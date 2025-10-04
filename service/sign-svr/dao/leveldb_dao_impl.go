package dao

import (
	"context"
	"fmt"

	"github.com/syndtr/goleveldb/leveldb"
)

// LevelDBDao 实现ILocalDao接口
type LevelDBDao struct {
	db *leveldb.DB
}

// NewLevelDBDao 创建LevelDBDao实例
func NewLevelDBDao(dbPath string) (ILocalDao, error) {
	db, err := leveldb.OpenFile(dbPath, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to open leveldb: %v", err)
	}
	return &LevelDBDao{db: db}, nil
}

// Put 存储键值对
func (d *LevelDBDao) Put(ctx context.Context, key, value []byte) error {
	return d.db.Put(key, value, nil)
}

// Get 根据键获取值
func (d *LevelDBDao) Get(ctx context.Context, key []byte) ([]byte, error) {
	data, err := d.db.Get(key, nil)
	if err != nil {
		if err == leveldb.ErrNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get key: %v", err)
	}
	return append([]byte(nil), data...), nil
}

// Delete 根据键删除值
func (d *LevelDBDao) Delete(ctx context.Context, key []byte) error {
	return d.db.Delete(key, nil)
}

// Update 更新键值对
func (d *LevelDBDao) Update(ctx context.Context, key, value []byte) error {
	// LevelDB的更新操作本质上是覆盖写入
	return d.Put(ctx, key, value)
}

// Close 关闭数据库连接
func (d *LevelDBDao) Close() error {
	return d.db.Close()
}

// BatchPut 批量存储键值对
func (d *LevelDBDao) BatchPut(ctx context.Context, kvPairs map[string][]byte) error {
	batch := new(leveldb.Batch)

	for key, value := range kvPairs {
		batch.Put([]byte(key), value)
	}

	return d.db.Write(batch, nil)
}
