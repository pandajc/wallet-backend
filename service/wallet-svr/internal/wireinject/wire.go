//go:build wireinject
// +build wireinject

package wireinject

import (
	"context"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/config"
	"wallet-backend/service/wallet-svr/internal/logic"
	"wallet-backend/service/wallet-svr/internal/server"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/google/wire"
)

var Set = wire.NewSet(
	chainrpc.NewSigRPCClient,
	chainrpc.NewChainRpcClient,
	server.NewWalletServiceServer,
	svc.NewServiceContext,
	logic.NewAddressLogic,
	logic.NewTransactionLogic,
	logic.NewChainScannerLogic,
	logic.NewBalanceLogic,
	logic.NewBlockLogic,
	logic.NewInternalLogic,
	logic.NewTokenLogic,
	logic.NewATALogic,
	logic.NewLogicAdaptor,
)

func InitApp(ctx context.Context, c *config.Config) *App {
	wire.Build(
		Set,
		newApp,
	)
	return &App{}
}

type App struct {
	WalletServiceServer *server.WalletServiceServer
	ChainScannerLogic   logic.IChainScannerLogic
}

func newApp(
	walletServiceServer *server.WalletServiceServer,
	chainScannerLogic logic.IChainScannerLogic) *App {
	app := &App{
		WalletServiceServer: walletServiceServer,
		ChainScannerLogic:   chainScannerLogic,
	}
	return app
}
