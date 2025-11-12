package logic

import (
	"context"
	"crypto/ecdsa"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"testing"
	"time"
	"wallet-backend/service/sign-svr/internal/types"
	"wallet-backend/service/sign-svr/pb/sign"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/common/math"

	// ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/crypto/secp256k1"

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
			PublicKey: "pubkey123",
			Data:      "testdata",
			Algorithm: "ECDSA",
			ChainName: "eth",
		}

		// 设置mock期望
		mockDao.On("Get", ctx, []byte("pubkey123")).Return([]byte("privkey123"), nil)

		// 通过策略工厂获取ECDSA策略进行测试
		signLogic, _ := logic.(*SignLogic)
		strategy, err := signLogic.getStrategy("ECDSA", "eth")

		assert.NoError(t, err)
		assert.NotNil(t, strategy)

		resp, err := logic.CreateSignature(ctx, req)

		assert.NoError(t, err)
		assert.NotNil(t, resp)
		assert.Equal(t, "pubkey123", resp.PublicKey)
		assert.NotEmpty(t, resp.Data)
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
			PublicKey: "pubkey123",
			Data:      "testdata",
			Algorithm: "UNSUPPORTED",
			ChainName: "eth",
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
			PublicKey: "pubkey123",
			Data:      "testdata",
			Algorithm: "ECDSA",
			ChainName: "eth",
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
		strategy, err := signLogic.getStrategy("ECDSA", "eth")
		assert.NoError(t, err)
		assert.NotNil(t, strategy)

		// 设置mock期望
		mockDao.On("BatchPut", ctx, mock.AnythingOfType("map[string][]uint8")).Return(nil)

		resp, err := logic.GenerateKeyPairs(ctx, &sign.GenerateKeyPairsRequest{
			Count:     int32(count),
			Algorithm: "ECDSA",
			ChainName: "eth",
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
		strategy, err := signLogic.getStrategy("ED25519", "sol")

		assert.NoError(t, err)
		assert.NotNil(t, strategy)

		// 设置mock期望
		mockDao.On("BatchPut", ctx, mock.AnythingOfType("map[string][]uint8")).Return(nil)

		_, err = logic.GenerateKeyPairs(ctx, &sign.GenerateKeyPairsRequest{
			Count:     int32(count),
			Algorithm: "ED25519",
			ChainName: "sol",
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
			ChainName: "eth",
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
			ChainName: "eth",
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
			ChainName: "eth",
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
		strategy, err := signLogic.getStrategy("ECDSA", "eth")

		assert.NoError(t, err)
		assert.NotNil(t, strategy)

		// 设置mock期望
		mockDao.On("BatchPut", ctx, mock.AnythingOfType("map[string][]uint8")).Return(errors.New("database error"))

		_, err = logic.GenerateKeyPairs(ctx, &sign.GenerateKeyPairsRequest{
			Count:     int32(count),
			Algorithm: "ECDSA",
			ChainName: "eth",
		})

		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to batch put key pairs to database")
		mockDao.AssertExpectations(t)
	})
}

func TestSignLogic_Sign(t *testing.T) {
	ctx := context.Background()
	mockDao := new(MockLocalDao)
	// logic := NewSignLogic(mockDao)

	sl := &SignLogic{
		localDao: mockDao,
	}
	algo := "ECDSA"
	eCDSAStrategy, err := sl.getStrategy(algo, "eth")
	assert.NoError(t, err)
	assert.NotNil(t, eCDSAStrategy)
	kp, err := eCDSAStrategy.GenerateKeyPair(ctx)
	assert.NoError(t, err)
	assert.NotNil(t, kp)

	privateKey := kp.PrivateKey
	publicKey := kp.PublicKey
	t.Logf("privateKey: %s, publicKey: %s", privateKey, publicKey)
	data := "testdata"
	signature, err := eCDSAStrategy.Sign(ctx, privateKey, data)
	t.Logf("signature: %s", signature)
	assert.NoError(t, err)
	assert.NotNil(t, signature)
	verifyResp, err := eCDSAStrategy.Verify(ctx, &types.VerifyRequest{
		PublicKey: publicKey,
		Algorithm: algo,
		Data:      data,
		Signature: signature,
	})
	assert.NoError(t, err)
	assert.True(t, verifyResp)
	t.Logf("verifyResp: %v", verifyResp)

	e := &ECDSAStrategy{}
	prv, err := e.parsePrivateKey(privateKey)
	assert.NoError(t, err)
	// ethtypes.NewEIP155Signer(nil)
	// ethtypes.SignTx(&ethtypes.Transaction{}, ethtypes.NewEIP155Signer(nil), prv)
	seckey := math.PaddedBigBytes(prv.D, prv.Params().BitSize/8)
	//  defer zeroBytes(seckey)
	// secp256k1.Sign(digestHash, seckey)
	digestHash := sha256.Sum256([]byte(data))
	sig, err := secp256k1.Sign(digestHash[:], seckey)
	assert.NoError(t, err)
	assert.NotNil(t, sig)

	t.Logf("sig: %s", hex.EncodeToString(sig))
	r, s, v := decodeSignature(sig)
	t.Logf("r: %s, s: %s, v: %s", r, s, v)
}
func decodeSignature(sig []byte) (r, s, v *big.Int) {
	if len(sig) != crypto.SignatureLength {
		panic(fmt.Sprintf("wrong size for signature: got %d, want %d", len(sig), crypto.SignatureLength))
	}
	r = new(big.Int).SetBytes(sig[:32])
	s = new(big.Int).SetBytes(sig[32:64])
	v = new(big.Int).SetBytes([]byte{sig[64] + 27})
	return r, s, v
}

func TestXxx(t *testing.T) {
	rand.Seed(time.Now().UnixNano())
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		t.Errorf("failed to generate ECDSA key pair: %v", err)

	}
	privateKeyBytes := crypto.FromECDSA(privateKey)
	privateKeyStr := hexutil.Encode(privateKeyBytes)[2:] // 不带0x: bf54f6478e37504751205d4eab309edff88aa2d91f9d7333f13169c195b786cc
	t.Logf("privateKeyStr: %s", privateKeyStr)

	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		t.Errorf("public key is not ECDSA type")

	}
	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)
	publicKeyStr1 := hexutil.Encode(publicKeyBytes)[4:] // 0f8ecfa7036ca0ecdd34a9456979d9a7531ed84b0e535679c9ae8a2cc223dcc9aef03042271be2c697eb48640e69462c5539f9b9341a377e0806d28d60f22b1d
	publicKeyStr2 := hexutil.Encode(publicKeyBytes)     // 0x040f8ecfa7036ca0ecdd34a9456979d9a7531ed84b0e535679c9ae8a2cc223dcc9aef03042271be2c697eb48640e69462c5539f9b9341a377e0806d28d60f22b1d
	t.Logf("publicKeyStr1: %s", publicKeyStr1)
	t.Logf("publicKeyStr2: %s", publicKeyStr2)

}

// 1598d117f5815a14b0e958ee072dc7bfd170edeed53c241f0051a243baf71714
// 0x0490a7e1c845ac2ea8d3ef3907439e8886f7531767b056d16cc8f9fb831f1c8ab8a1a958ac1db0789837fb4497fc30fc55778dca290714408f1160313383a0aa25
// 1598d117f5815a14b0e958ee072dc7bfd170edeed53c241f0051a243baf71714
// 0x0490a7e1c845ac2ea8d3ef3907439e8886f7531767b056d16cc8f9fb831f1c8ab8a1a958ac1db0789837fb4497fc30fc55778dca290714408f1160313383a0aa25
