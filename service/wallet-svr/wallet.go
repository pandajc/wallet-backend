package main

import (
	"context"
	"flag"
	"fmt"

	"wallet-backend/internal/errs"
	"wallet-backend/service/wallet-svr/internal/dashboard"
	"wallet-backend/service/wallet-svr/internal/config"
	"wallet-backend/service/wallet-svr/internal/event"
	"wallet-backend/service/wallet-svr/internal/kessokuinject"
	"wallet-backend/service/wallet-svr/pb/walletsvr"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/service"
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

	if c.Rest.Port != 0 {
		startSseBridge(app.EventBus, app.SseHandler)
		dashboardSvr := dashboard.NewDashboardServer(c, app.SseHandler, app.BlockLogic, app.BalanceLogic, app.TransactionLogic)
		defer dashboardSvr.Stop()
		go dashboardSvr.Start()
		fmt.Printf("Starting dashboard at 0.0.0.0:%d...\n", c.Rest.Port)
	}

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {
		walletsvr.RegisterWalletServiceServer(grpcServer, app.WalletServiceServer)
		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	defer s.Stop()
	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.AddUnaryInterceptors(handleRespErrInterceptor)
	s.Start()
}

func startSseBridge(bus *event.EventBus, sse *event.SseHandler) {
	ch := bus.Subscribe()
	go func() {
		for evt := range ch {
			sse.Publish(evt)
		}
	}()
}

func handleRespErrInterceptor(ctx context.Context, req any, info *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler) (any, error) {
	resp, err := handler(ctx, req)
	if err != nil {
		if respErr, ok := err.(*errs.RespErr); ok {
			return nil, status.Error(codes.Code(respErr.Code), respErr.Msg)
		}
	}
	return resp, err
}
