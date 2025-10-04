package dao

// import (
// 	"context"
// 	"fmt"

// 	"github.com/linxGnu/grocksdb"
// )

// // RocksDBDao 实现ILocalDao接口
// type RocksDBDao struct {
// 	db *grocksdb.DB
// }

// // NewRocksDBDao 创建RocksDBDao实例
// func NewRocksDBDao(dbPath string) (ILocalDao, error) {
// 	opts := grocksdb.NewDefaultOptions()
// 	opts.SetCreateIfMissing(true)
// 	db, err := grocksdb.OpenDb(opts, dbPath)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to open rocksdb: %v", err)
// 	}
// 	return &RocksDBDao{db: db}, nil
// }

// // Put 存储键值对
// func (d *RocksDBDao) Put(ctx context.Context, key, value []byte) error {
// 	writeOpts := grocksdb.NewDefaultWriteOptions()
// 	defer writeOpts.Destroy()
// 	return d.db.Put(writeOpts, key, value)
// }

// // Get 根据键获取值
// func (d *RocksDBDao) Get(ctx context.Context, key []byte) ([]byte, error) {
// 	readOpts := grocksdb.NewDefaultReadOptions()
// 	defer readOpts.Destroy()
// 	data, err := d.db.Get(readOpts, key)
// 	if err != nil {
// 		return nil, fmt.Errorf("failed to get key: %v", err)
// 	}
// 	defer data.Free()
// 	if data.Exists() {
// 		return append([]byte(nil), data.Data()...), nil
// 	}
// 	return nil, nil
// }

// // Delete 根据键删除值
// func (d *RocksDBDao) Delete(ctx context.Context, key []byte) error {
// 	writeOpts := grocksdb.NewDefaultWriteOptions()
// 	defer writeOpts.Destroy()
// 	return d.db.Delete(writeOpts, key)
// }

// // Update 更新键值对
// func (d *RocksDBDao) Update(ctx context.Context, key, value []byte) error {
// 	// RocksDB的更新操作本质上是覆盖写入
// 	return d.Put(ctx, key, value)
// }

// // Close 关闭数据库连接
// func (d *RocksDBDao) Close() error {
// 	d.db.Close()
// 	return nil
// }

// // BatchPut 批量存储键值对
// func (d *RocksDBDao) BatchPut(ctx context.Context, kvPairs map[string][]byte) error {
// 	batch := grocksdb.NewWriteBatch()
// 	defer batch.Destroy()

// 	for key, value := range kvPairs {
// 		batch.Put([]byte(key), value)
// 	}

// 	writeOpts := grocksdb.NewDefaultWriteOptions()
// 	defer writeOpts.Destroy()

// 	return d.db.Write(writeOpts, batch)
// }
