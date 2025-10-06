package logic

import (
	"context"
	"errors"
	"testing"

	"wallet-backend/service/sign-svr/internal/types"
	"wallet-backend/service/sign-svr/pb/sign"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockLocalDao 是ILocalDao接口的模拟实现
type MockLocalDao struct {
	mock.Mock
}

func (m *MockLocalDao) Put(ctx context.Context, key, value []byte) error {
	args := m.Called(ctx, key, value)
	return args.Error(0)
}

func (m *MockLocalDao) Get(ctx context.Context, key []byte) ([]byte, error) {
	args := m.Called(ctx, key)
	return args.Get(0).([]byte), args.Error(1)
}

func (m *MockLocalDao) Delete(ctx context.Context, key []byte) error {
	args := m.Called(ctx, key)
	return args.Error(0)
}

func (m *MockLocalDao) Update(ctx context.Context, key, value []byte) error {
	args := m.Called(ctx, key, value)
	return args.Error(0)
}

func (m *MockLocalDao) BatchPut(ctx context.Context, kvPairs map[string][]byte) error {
	args := m.Called(ctx, kvPairs)
	return args.Error(0)
}

func (m *MockLocalDao) Close() error {
	args := m.Called()
	return args.Error(0)
}

// MockSignStrategy 是SignStrategy接口的模拟实现
type MockSignStrategy struct {
	mock.Mock
}

func (m *MockSignStrategy) Sign(ctx context.Context, privateKey, data string) (string, error) {
	args := m.Called(ctx, privateKey, data)
	return args.String(0), args.Error(1)
}

func (m *MockSignStrategy) Verify(ctx context.Context, req *types.VerifyRequest) (bool, error) {
	args := m.Called(ctx, req)
	return args.Bool(0), args.Error(1)
}

func (m *MockSignStrategy) GenerateKeyPair(ctx context.Context) (*KeyPair, error) {
	args := m.Called(ctx)
	return args.Get(0).(*KeyPair), args.Error(1)
}

func TestSignLogic_CreateSignature(t *testing.T) {
	ctx := context.Background()

	// 测试正常流程
	t.Run("Successful signature creation", func(t *testing.T) {
		mockDao := new(MockLocalDao)
		logic := NewSignLogic(mockDao)

		req := &sign.SignatureRequest{
			RequestId: "tx123",
			PublicKey: "pubkey123",
			Data:      "testdata",
			Algorithm: "ECDSA",
		}

		// 设置mock期望
		mockDao.On("Get", ctx, []byte("pubkey123")).Return([]byte("privkey123"), nil)

		// 通过策略工厂获取ECDSA策略进行测试
		signLogic, _ := logic.(*SignLogic)
		strategy, err := signLogic.getStrategy("ECDSA")
		assert.NoError(t, err)
		assert.NotNil(t, strategy)

		resp, err := logic.CreateSignature(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "tx123", resp.RequestId)
		assert.Equal(t, "pubkey123", resp.PublicKey)
		assert.NotEmpty(t, resp.Signature)
		mockDao.AssertExpectations(t)
	})

	// 测试无效请求参数
	t.Run("Invalid request parameters", func(t *testing.T) {
		mockDao := new(MockLocalDao)
		logic := NewSignLogic(mockDao)

		req := &sign.SignatureRequest{}

		resp, err := logic.CreateSignature(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Equal(t, "invalid signature request parameters", err.Error())
	})

	// 测试不支持的算法
	t.Run("Unsupported algorithm", func(t *testing.T) {
		mockDao := new(MockLocalDao)
		logic := NewSignLogic(mockDao)

		req := &sign.SignatureRequest{
			RequestId: "tx123",
			PublicKey: "pubkey123",
			Data:      "testdata",
			Algorithm: "UNSUPPORTED",
		}

		resp, err := logic.CreateSignature(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "unsupported algorithm")
	})

	// 测试数据库查询失败
	t.Run("Database query failure", func(t *testing.T) {
		mockDao := new(MockLocalDao)
		logic := NewSignLogic(mockDao)

		req := &sign.SignatureRequest{
			RequestId: "tx123",
			PublicKey: "pubkey123",
			Data:      "testdata",
			Algorithm: "ECDSA",
		}

		mockDao.On("Get", ctx, []byte("pubkey123")).Return([]byte(nil), errors.New("database error"))

		resp, err := logic.CreateSignature(ctx, req)

		assert.Error(t, err)
		assert.Nil(t, resp)
		assert.Contains(t, err.Error(), "failed to get private key from database")
		mockDao.AssertExpectations(t)
	})
}

func TestSignLogic_GenerateKeyPairs(t *testing.T) {
	ctx := context.Background()

	// 测试正常流程 - ECDSA
	t.Run("Successful key pair generation - ECDSA", func(t *testing.T) {
		mockDao := new(MockLocalDao)
		logic := NewSignLogic(mockDao)

		count := 2

		// 通过策略工厂获取ECDSA策略进行测试
		signLogic, _ := logic.(*SignLogic)
		strategy, err := signLogic.getStrategy("ECDSA")
		assert.NoError(t, err)
		assert.NotNil(t, strategy)

		// 设置mock期望
		mockDao.On("BatchPut", ctx, mock.AnythingOfType("map[string][]uint8")).Return(nil)

		resp, err := logic.GenerateKeyPairs(ctx, &sign.GenerateKeyPairsRequest{
			Count:     int32(count),
			Algorithm: "ECDSA",
		})

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Len(t, resp.PublicKeys, count)
		mockDao.AssertExpectations(t)
	})

	// 测试正常流程 - ED25519
	t.Run("Successful key pair generation - ED25519", func(t *testing.T) {
		mockDao := new(MockLocalDao)
		logic := NewSignLogic(mockDao)

		count := 2

		// 通过策略工厂获取ED25519策略进行测试
		signLogic, _ := logic.(*SignLogic)
		strategy, err := signLogic.getStrategy("ED25519")
		assert.NoError(t, err)
		assert.NotNil(t, strategy)

		// 设置mock期望
		mockDao.On("BatchPut", ctx, mock.AnythingOfType("map[string][]uint8")).Return(nil)

		_, err = logic.GenerateKeyPairs(ctx, &sign.GenerateKeyPairsRequest{
			Count:     int32(count),
			Algorithm: "ED25519",
		})

		assert.NoError(t, err)
		mockDao.AssertExpectations(t)
	})

	// 测试无效数量参数
	t.Run("Invalid count parameter", func(t *testing.T) {
		mockDao := new(MockLocalDao)
		logic := NewSignLogic(mockDao)

		count := 0

		_, err := logic.GenerateKeyPairs(ctx, &sign.GenerateKeyPairsRequest{
			Count:     int32(count),
			Algorithm: "ECDSA",
		})

		assert.Error(t, err)
		assert.Equal(t, "invalid count parameter", err.Error())
	})

	// 测试不支持的算法
	t.Run("Unsupported algorithm", func(t *testing.T) {
		mockDao := new(MockLocalDao)
		logic := NewSignLogic(mockDao)

		count := 2

		_, err := logic.GenerateKeyPairs(ctx, &sign.GenerateKeyPairsRequest{
			Count:     int32(count),
			Algorithm: "UNSUPPORTED",
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "unsupported algorithm")
	})

	// 测试密钥生成失败
	t.Run("Key generation failure", func(t *testing.T) {
		mockDao := new(MockLocalDao)
		logic := NewSignLogic(mockDao)

		count := 2

		// 创建一个会失败的策略
		mockStrategy := new(MockSignStrategy)

		mockStrategy.On("GenerateKeyPair", ctx).Return((*KeyPair)(nil), errors.New("key generation failed"))

		_, err := logic.GenerateKeyPairs(ctx, &sign.GenerateKeyPairsRequest{
			Count:     int32(count),
			Algorithm: "?",
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to generate key pair")
		mockStrategy.AssertExpectations(t)
	})

	// 测试数据库存储失败
	t.Run("Database storage failure", func(t *testing.T) {
		mockDao := new(MockLocalDao)
		logic := NewSignLogic(mockDao)

		count := 2

		// 通过策略工厂获取ECDSA策略进行测试
		signLogic, _ := logic.(*SignLogic)
		strategy, err := signLogic.getStrategy("ECDSA")
		assert.NoError(t, err)
		assert.NotNil(t, strategy)

		// 设置mock期望
		mockDao.On("BatchPut", ctx, mock.AnythingOfType("map[string][]uint8")).Return(errors.New("database error"))

		_, err = logic.GenerateKeyPairs(ctx, &sign.GenerateKeyPairsRequest{
			Count:     int32(count),
			Algorithm: "ECDSA",
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to batch put key pairs to database")
		mockDao.AssertExpectations(t)
	})
}
