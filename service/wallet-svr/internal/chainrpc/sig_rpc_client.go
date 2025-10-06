package chainrpc

import (
	"context"
	"fmt"
	"wallet-backend/internal/constants"
	sign "wallet-backend/service/sign-svr/pb/sign"

	"github.com/zeromicro/go-zero/core/logc"
	"google.golang.org/grpc"
)

// SigRPCClient 实现ISigRPCClient接口，用于调用sign-svr的签名服务
type SigRPCClient struct {
	client sign.SignServiceClient
}

// NewSigRPCClient 创建新的签名RPC客户端
func NewSigRPCClient(conn *grpc.ClientConn) *SigRPCClient {
	return &SigRPCClient{
		client: sign.NewSignServiceClient(conn),
	}
}

// Sign 实现ISigRPCClient接口的Sign方法，调用远程签名服务对交易消息进行签名
func (s *SigRPCClient) Sign(ctx context.Context, sigAlg constants.SigAlg, dataHex string) (string, error) {
	// 构建签名请求
	req := &sign.SignatureRequest{
		RequestId: "wallet-svr-sign-request", // 可以根据需要生成唯一ID
		Data:      dataHex,
		Algorithm: string(sigAlg),
	}

	// 调用远程签名服务
	resp, err := s.client.CreateSignature(ctx, req)
	if err != nil {
		logc.Errorf(ctx, "Sign failed, err: %v", err)
		return "", err
	}

	if resp == nil {
		return "", fmt.Errorf("sign service response is nil")
	}

	return resp.Signature, nil
}

// GenerateKeyPairs 实现ISigRPCClient接口的GenerateKeyPairs方法，调用远程服务生成密钥对
func (s *SigRPCClient) GenerateKeyPairs(ctx context.Context, count int, sigAlg constants.SigAlg) ([]string, error) {
	// 构建生成密钥对请求
	req := &sign.GenerateKeyPairsRequest{
		Count:     int32(count),
		Algorithm: string(sigAlg),
	}

	// 调用远程生成密钥对服务
	resp, err := s.client.GenerateKeyPairs(ctx, req)
	if err != nil {
		logc.Errorf(ctx, "GenerateKeyPairs failed, err: %v", err)
		return nil, err
	}
	if resp == nil {
		return nil, fmt.Errorf("generate key pairs service response is nil")
	}
	if len(resp.PublicKeys) == 0 {
		return nil, fmt.Errorf("generate key pairs service failed, no public keys returned")
	}
	return resp.PublicKeys, nil
}
