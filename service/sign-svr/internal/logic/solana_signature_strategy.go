package logic

import (
	"context"
	"crypto/ed25519"
	"encoding/hex"
	"fmt"

	"wallet-backend/service/sign-svr/internal/types"
)

// SolanaSignatureStrategy Solana签名策略
type SolanaSignatureStrategy struct{}

// Sign 实现Solana签名逻辑
func (s *SolanaSignatureStrategy) Sign(ctx context.Context, privateKeyStr, data string) (string, error) {
	// 解析私钥
	privateKey, err := s.parsePrivateKey(privateKeyStr)
	if err != nil {
		return "", fmt.Errorf("failed to parse private key: %w", err)
	}

	// 使用Ed25519签名
	signature := ed25519.Sign(privateKey, []byte(data))

	// 将签名结果编码为十六进制字符串
	signatureStr := hex.EncodeToString(signature)

	return signatureStr, nil
}

// parsePrivateKey 解析私钥字符串
func (s *SolanaSignatureStrategy) parsePrivateKey(privateKeyStr string) (ed25519.PrivateKey, error) {
	// 尝试解析十六进制格式的私钥
	privateKeyBytes, err := hex.DecodeString(privateKeyStr)
	if err == nil && len(privateKeyBytes) == ed25519.PrivateKeySize {
		return ed25519.PrivateKey(privateKeyBytes), nil
	}

	// 如果十六进制解析失败，尝试解析Base58格式的私钥
	// 注意：这里需要引入第三方库来处理Base58解码
	// 例如：github.com/mr-tron/base58
	// 暂时返回错误，直到添加Base58支持
	return nil, fmt.Errorf("invalid private key format: must be hex encoded or base58 encoded Ed25519 private key")
}

// Verify 实现Solana签名验证逻辑
func (s *SolanaSignatureStrategy) Verify(ctx context.Context, req *types.VerifyRequest) (bool, error) {
	// 解析公钥
	publicKeyBytes, err := hex.DecodeString(req.PublicKey)
	if err != nil {
		return false, fmt.Errorf("failed to decode public key: %w", err)
	}

	// 解析签名
	signatureBytes, err := hex.DecodeString(req.Signature)
	if err != nil {
		return false, fmt.Errorf("failed to decode signature: %w", err)
	}

	// 验证签名
	valid := ed25519.Verify(publicKeyBytes, []byte(req.Data), signatureBytes)

	return valid, nil
}

// GenerateKeyPair 生成Solana密钥对
func (s *SolanaSignatureStrategy) GenerateKeyPair(ctx context.Context) (*KeyPair, error) {
	// 生成Ed25519密钥对
	publicKey, privateKey, err := ed25519.GenerateKey(nil)
	if err != nil {
		return nil, fmt.Errorf("failed to generate Ed25519 key pair: %w", err)
	}

	// 将私钥编码为十六进制字符串
	privateKeyStr := hex.EncodeToString(privateKey)

	// 将公钥编码为十六进制字符串
	publicKeyStr := hex.EncodeToString(publicKey)

	// 返回密钥对结构体
	return &KeyPair{
		PrivateKey: privateKeyStr,
		PublicKey:  publicKeyStr,
	}, nil
}
