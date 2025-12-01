package chainrpc

import (
	"context"
	"fmt"
	"wallet-backend/internal/constants"
	sign "wallet-backend/service/sign-svr/pb/sign"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc" // 新增：引入 gRPC 包
)

// 新增：定义 gRPC 客户端拦截器，用于打印入参和出参
func LoggingInterceptor(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	err := invoker(ctx, method, req, reply, cc, opts...)
	logc.Infof(ctx, "gRPC response: method=%s, input=%+v, output=%+v, error=%v", method, req, reply, err)
	return err
}

// SigRPCClient 实现ISigRPCClient接口，用于调用sign-svr的签名服务
type SigRPCClient struct {
	client sign.SignServiceClient
	svcCtx *svc.ServiceContext
}

// NewSigRPCClient 创建新的签名RPC客户端
func NewSigRPCClient(svcCtx *svc.ServiceContext) ISigRPCClient {
	clientConf := zrpc.RpcClientConf{}
	conf.FillDefault(&clientConf) // 填充默认值，比如 trace 透传等
	clientConf.Target = "dns:///127.0.0.1:8081"
	clientConf.NonBlock = true
	conn := zrpc.MustNewClient(clientConf, zrpc.WithUnaryClientInterceptor(LoggingInterceptor))
	return &SigRPCClient{
		client: sign.NewSignServiceClient(conn.Conn()),
		svcCtx: svcCtx,
	}
}

// Sign 实现ISigRPCClient接口的Sign方法，调用远程签名服务对交易消息进行签名
func (s *SigRPCClient) Sign(ctx context.Context, sigAlg constants.SigAlg, publicKey, data string) (string, error) {
	// 构建签名请求
	req := &sign.SignatureRequest{
		Data:      data,
		Algorithm: string(sigAlg),
		ChainName: s.svcCtx.Config.Chain.ChainName,
		PublicKey: publicKey,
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

	return resp.Data, nil
}

// GenerateKeyPairs 实现ISigRPCClient接口的GenerateKeyPairs方法，调用远程服务生成密钥对
func (s *SigRPCClient) GenerateKeyPairs(ctx context.Context, count int, sigAlg constants.SigAlg) ([]string, error) {
	// 构建生成密钥对请求
	req := &sign.GenerateKeyPairsRequest{
		Count:     int32(count),
		Algorithm: string(sigAlg),
		ChainName: s.svcCtx.Config.Chain.ChainName,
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
