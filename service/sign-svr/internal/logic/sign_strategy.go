package logic

import (
	"context"
	"wallet-backend/service/sign-svr/internal/types"
	"wallet-backend/service/sign-svr/pb/sign"
)

// KeyPair 密钥对结构体
type KeyPair struct {
	PrivateKey string `json:"privateKey"`
	PublicKey  string `json:"publicKey"`
}

// SignStrategy 签名策略接口
type SignStrategy interface {
	// Sign 对数据进行签名，入参为上下文、私钥和数据，出参为签名结果
	Sign(ctx context.Context, privateKey, data string) (*sign.SignatureResponse, error)

	// Verify 验证签名
	Verify(ctx context.Context, req *types.VerifyRequest) (bool, error)

	// GenerateKeyPair 生成密钥对
	GenerateKeyPair(ctx context.Context) (*KeyPair, error)
}
