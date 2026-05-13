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
	"google.golang.org/grpc"
	"google.golang.org/grpc/health/grpc_health_v1"
)

func LoggingInterceptor(ctx context.Context, method string, req, reply interface{}, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
	err := invoker(ctx, method, req, reply, cc, opts...)
	logc.Infof(ctx, "gRPC response: method=%s, input=%+v, output=%+v, error=%v", method, req, reply, err)
	return err
}

type SigRPCClient struct {
	client   sign.SignServiceClient
	zrpcConn zrpc.Client
	svcCtx   *svc.ServiceContext
}

func NewSigRPCClient(svcCtx *svc.ServiceContext) ISigRPCClient {
	clientConf := zrpc.RpcClientConf{}
	conf.FillDefault(&clientConf)
	clientConf.Endpoints = svcCtx.Config.GRpcClientConf.SigSvrEndpoints
	// clientConf.Target = "dns:///127.0.0.1:8081"
	clientConf.NonBlock = true
	clientConf.Timeout = 1000 // 连接超时 1 秒，快速失败
	zrpcConn, err := zrpc.NewClient(clientConf, zrpc.WithUnaryClientInterceptor(LoggingInterceptor))
	if err != nil {
		logc.Errorf(context.Background(), "NewSigRPCClient failed (will retry when using), err: %v", err)
	}
	return &SigRPCClient{
		client:   sign.NewSignServiceClient(zrpcConn.Conn()),
		zrpcConn: zrpcConn,
		svcCtx:   svcCtx,
	}
}

func (s *SigRPCClient) CheckHealth(ctx context.Context) bool {
	resp, err := grpc_health_v1.NewHealthClient(s.zrpcConn.Conn()).Check(ctx, &grpc_health_v1.HealthCheckRequest{})
	return err == nil && resp.GetStatus() == grpc_health_v1.HealthCheckResponse_SERVING
}

func (s *SigRPCClient) Sign(ctx context.Context, sigAlg constants.SigAlg, publicKey, data string) (*sign.SignatureResponse, error) {
	req := &sign.SignatureRequest{
		Data:      data,
		Algorithm: string(sigAlg),
		ChainName: s.svcCtx.Config.Chain.ChainName,
		PublicKey: publicKey,
	}
	resp, err := s.client.CreateSignature(ctx, req)
	if err != nil {
		logc.Errorf(ctx, "Sign failed, err: %v", err)
		return nil, err
	}
	if resp == nil {
		return nil, fmt.Errorf("sign service response is nil")
	}
	return resp, nil
}

func (s *SigRPCClient) GenerateKeyPairs(ctx context.Context, count int, sigAlg constants.SigAlg) ([]string, error) {

	req := &sign.GenerateKeyPairsRequest{
		Count:     int32(count),
		Algorithm: string(sigAlg),
		ChainName: s.svcCtx.Config.Chain.ChainName,
	}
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
