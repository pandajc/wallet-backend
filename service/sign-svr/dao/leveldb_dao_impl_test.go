package dao

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestLevelDBDao_PutAndGet(t *testing.T) {
	// 创建临时目录用于测试
	tmpDir, err := os.MkdirTemp("", "leveldb_test")
	assert.NoError(t, err)
	// defer os.RemoveAll(tmpDir)

	// 创建LevelDBDao实例
	dbPath := filepath.Join(tmpDir, "test_db")
	dao, err := NewLevelDBDao(dbPath)
	assert.NoError(t, err)
	defer dao.Close()

	ctx := context.Background()
	key := []byte("test_key")
	value := []byte("test_value")

	// 测试Put方法
	err = dao.Put(ctx, key, value)
	assert.NoError(t, err)

	// 测试Get方法
	retrievedValue, err := dao.Get(ctx, key)
	assert.NoError(t, err)
	assert.Equal(t, value, retrievedValue)
}

func TestLevelDBDao_GetNonExistentKey(t *testing.T) {
	// 创建临时目录用于测试
	tmpDir, err := os.MkdirTemp("", "leveldb_test")
	assert.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// 创建LevelDBDao实例
	dbPath := filepath.Join(tmpDir, "test_db")
	dao, err := NewLevelDBDao(dbPath)
	assert.NoError(t, err)
	defer dao.Close()

	ctx := context.Background()
	key := []byte("non_existent_key")

	// 测试获取不存在的键
	retrievedValue, err := dao.Get(ctx, key)
	assert.NoError(t, err)
	assert.Nil(t, retrievedValue)
}

func TestLevelDBDao_Update(t *testing.T) {
	// 创建临时目录用于测试
	tmpDir, err := os.MkdirTemp("", "leveldb_test")
	assert.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// 创建LevelDBDao实例
	dbPath := filepath.Join(tmpDir, "test_db")
	dao, err := NewLevelDBDao(dbPath)
	assert.NoError(t, err)
	defer dao.Close()

	ctx := context.Background()
	key := []byte("test_key")
	value := []byte("original_value")
	updatedValue := []byte("updated_value")

	// 首先插入一个键值对
	err = dao.Put(ctx, key, value)
	assert.NoError(t, err)

	// 测试Update方法
	err = dao.Update(ctx, key, updatedValue)
	assert.NoError(t, err)

	// 验证值已被更新
	retrievedValue, err := dao.Get(ctx, key)
	assert.NoError(t, err)
	assert.Equal(t, updatedValue, retrievedValue)
}

func TestLevelDBDao_Delete(t *testing.T) {
	// 创建临时目录用于测试
	tmpDir, err := os.MkdirTemp("", "leveldb_test")
	assert.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// 创建LevelDBDao实例
	dbPath := filepath.Join(tmpDir, "test_db")
	dao, err := NewLevelDBDao(dbPath)
	assert.NoError(t, err)
	defer dao.Close()

	ctx := context.Background()
	key := []byte("test_key")
	value := []byte("test_value")

	// 首先插入一个键值对
	err = dao.Put(ctx, key, value)
	assert.NoError(t, err)

	// 测试Delete方法
	err = dao.Delete(ctx, key)
	assert.NoError(t, err)

	// 验证键已被删除
	retrievedValue, err := dao.Get(ctx, key)
	assert.NoError(t, err)
	assert.Nil(t, retrievedValue)
}

func TestLevelDBDao_Close(t *testing.T) {
	// 创建临时目录用于测试
	tmpDir, err := os.MkdirTemp("", "leveldb_test")
	assert.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// 创建LevelDBDao实例
	dbPath := filepath.Join(tmpDir, "test_db")
	dao, err := NewLevelDBDao(dbPath)
	assert.NoError(t, err)

	// 测试Close方法
	err = dao.Close()
	assert.NoError(t, err)
}

func TestLevelDBDao_BatchPut(t *testing.T) {
	// 创建临时目录用于测试
	tmpDir, err := os.MkdirTemp("", "leveldb_test")
	assert.NoError(t, err)
	defer os.RemoveAll(tmpDir)

	// 创建LevelDBDao实例
	dbPath := filepath.Join(tmpDir, "test_db")
	dao, err := NewLevelDBDao(dbPath)
	assert.NoError(t, err)
	defer dao.Close()

	ctx := context.Background()
	kvPairs := map[string][]byte{
		"key1": []byte("value1"),
		"key2": []byte("value2"),
		"key3": []byte("value3"),
	}

	// 测试BatchPut方法
	err = dao.BatchPut(ctx, kvPairs)
	assert.NoError(t, err)

	// 验证所有键值对都已插入
	for key, expectedValue := range kvPairs {
		retrievedValue, err := dao.Get(ctx, []byte(key))
		assert.NoError(t, err)
		assert.Equal(t, expectedValue, retrievedValue)
	}
}
