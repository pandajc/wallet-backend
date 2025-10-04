package logic

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/hex"
	"fmt"
	"math/big"

	"wallet-backend/service/sign-svr/internal/types"
)

// EthSignatureStrategy 以太坊签名策略
type EthSignatureStrategy struct{}

// Sign 实现以太坊签名逻辑
func (e *EthSignatureStrategy) Sign(ctx context.Context, privateKeyStr, data string) (string, error) {
	// 解析私钥
	privateKey, err := e.parsePrivateKey(privateKeyStr)
	if err != nil {
		return "", fmt.Errorf("failed to parse private key: %w", err)
	}

	// 对数据进行SHA256哈希
	dataHash := sha256.Sum256([]byte(data))

	// 使用ECDSA签名
	r, s, err := ecdsa.Sign(rand.Reader, privateKey, dataHash[:])
	if err != nil {
		return "", fmt.Errorf("failed to sign data: %w", err)
	}

	// 将签名结果编码为十六进制字符串
	signature := fmt.Sprintf("%x%x", r, s)

	return signature, nil
}

// parsePrivateKey 解析私钥字符串
func (e *EthSignatureStrategy) parsePrivateKey(privateKeyStr string) (*ecdsa.PrivateKey, error) {
	// 解析十六进制格式的私钥
	privateKeyBytes, err := hex.DecodeString(privateKeyStr)
	if err != nil {
		return nil, fmt.Errorf("failed to decode private key: %w", err)
	}

	// 反序列化ECDSA私钥
	privateKey, err := x509.ParseECPrivateKey(privateKeyBytes)
	if err != nil {
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	return privateKey, nil
}

// Verify 实现以太坊签名验证逻辑
func (e *EthSignatureStrategy) Verify(ctx context.Context, req *types.VerifyRequest) (bool, error) {
	// 解析公钥
	publicKeyBytes, err := hex.DecodeString(req.PublicKey)
	if err != nil {
		return false, fmt.Errorf("failed to decode public key: %w", err)
	}

	// 反序列化公钥
	publicKey, err := x509.ParsePKIXPublicKey(publicKeyBytes)
	if err != nil {
		return false, fmt.Errorf("failed to parse public key: %w", err)
	}

	// 类型断言为ECDSA公钥
	ecdsaPublicKey, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		return false, fmt.Errorf("public key is not ECDSA type")
	}

	// 对数据进行SHA256哈希
	dataHash := sha256.Sum256([]byte(req.Data))

	// 解析签名
	signatureBytes, err := hex.DecodeString(req.Signature)
	if err != nil {
		return false, fmt.Errorf("failed to decode signature: %w", err)
	}

	// 分离r和s值
	if len(signatureBytes) != 64 {
		return false, fmt.Errorf("invalid signature length")
	}
	r := new(big.Int).SetBytes(signatureBytes[:32])
	s := new(big.Int).SetBytes(signatureBytes[32:])

	// 验证签名
	valid := ecdsa.Verify(ecdsaPublicKey, dataHash[:], r, s)

	return valid, nil
}

// GenerateKeyPair 生成以太坊密钥对
func (e *EthSignatureStrategy) GenerateKeyPair(ctx context.Context) (*KeyPair, error) {
	// 生成ECDSA密钥对
	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate ECDSA key pair: %w", err)
	}

	// 序列化私钥为十六进制字符串
	privateKeyBytes, err := x509.MarshalECPrivateKey(privateKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal private key: %w", err)
	}
	privateKeyStr := hex.EncodeToString(privateKeyBytes)

	// 序列化公钥为十六进制字符串
	publicKeyBytes, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal public key: %w", err)
	}
	publicKeyStr := hex.EncodeToString(publicKeyBytes)

	// 返回密钥对结构体
	return &KeyPair{
		PrivateKey: privateKeyStr,
		PublicKey:  publicKeyStr,
	}, nil
}
