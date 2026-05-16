package main

import (
	"context"
	"flag"
	"fmt"

	"wallet-backend/internal/errs"
	"wallet-backend/service/wallet-svr/internal/config"
	"wallet-backend/service/wallet-svr/internal/kessokuinject"
	"wallet-backend/service/wallet-svr/pb/walletsvr"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/reflection"
	"google.golang.org/grpc/status"
)

// var configFile = flag.String("f", "etc/wallet.toml", "the config file")
var chain = flag.String("chain", "eth", "the chain to use")

func main() {
	flag.Parse()
	fmt.Printf("Current use chain: %s\n", *chain)
	var c *config.Config = &config.Config{}
	conf.MustLoad(fmt.Sprintf("etc/wallet-%s.toml", *chain), c)
	fmt.Printf("Config: %v\n", c)
	var logConf logc.LogConf
	logConf.Encoding = "plain"
	logc.MustSetup(logConf)
	ctx := context.Background()

	app := kessokuinject.InitializeApp(c, ctx)
	app.ChainScannerLogic.Prepare(ctx)
	app.ChainScannerLogic.StartInternalTasks(ctx)
	app.ChainScannerLogic.StartScan(ctx)
	if app.DashboardServer.IsAvailable() {
		defer app.DashboardServer.Stop()
		app.DashboardServer.Start()
	}

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		walletsvr.RegisterWalletServiceServer(grpcServer, app.WalletServiceServer)
		// if c.Mode == service.DevMode || c.Mode == service.TestMode {
		reflection.Register(grpcServer)
		// }
	})
	defer s.Stop()
	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.AddUnaryInterceptors(handleRespErrInterceptor)
	s.Start()
}

func handleRespErrInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler) (any, error) {
	resp, err := handler(ctx, req)
	if err != nil {
		if bizErr, ok := errs.IsBizError(err); ok {
			logc.Errorf(ctx, "BizError: code=%d msg=%s method=%s", bizErr.GetCode(), bizErr.GetMsg(), info.FullMethod)
			st, _ := status.New(codes.Unknown, bizErr.GetMsg()).
				WithDetails(bizErr)
			return nil, st.Err()
		}
	}
	return resp, err
}
