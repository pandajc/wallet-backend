package main

import (
	"context"
	"flag"
	"fmt"

	"wallet-backend/service/wallet-svr/internal/config"
	"wallet-backend/service/wallet-svr/internal/wireinject"
	"wallet-backend/service/wallet-svr/pb/walletsvr"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logc"
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/zrpc"
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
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
	logc.MustSetup(logConf)
	ctx := context.Background()
	app := wireinject.InitApp(ctx, c)

	s := zrpc.MustNewServer(c.RpcServerConf, func(grpcServer *grpc.Server) {

		walletsvr.RegisterWalletServiceServer(grpcServer, app.WalletServiceServer)

		if c.Mode == service.DevMode || c.Mode == service.TestMode {
			reflection.Register(grpcServer)
		}
	})
	app.ChainScannerLogic.StartInternalTasks(ctx)
	app.ChainScannerLogic.StartScan(ctx)
	defer s.Stop()
	fmt.Printf("Starting rpc server at %s...\n", c.ListenOn)
	s.Start()
}

// todo load chain config from db
// todo timer
// todo abstract queue
