//go:generate go tool kessoku $GOFILE

package kessokuinject

import (
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/logic"
	"wallet-backend/service/wallet-svr/internal/server"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/mazrean/kessoku"
)

var AllSet = kessoku.Set(
	kessoku.Provide(chainrpc.NewSigRPCClient),
	kessoku.Provide(chainrpc.NewChainRpcClient),
	kessoku.Provide(server.NewWalletServiceServer),
	kessoku.Provide(svc.NewServiceContext),
	kessoku.Provide(logic.NewBloomFilterInMemMgr),
	kessoku.Provide(logic.NewAddressLogic),
	kessoku.Provide(logic.NewTransactionLogic),
	kessoku.Provide(logic.NewChainScannerLogic),
	kessoku.Provide(logic.NewBalanceLogic),
	kessoku.Provide(logic.NewBlockLogic),
	kessoku.Provide(logic.NewInternalLogic),
	kessoku.Provide(logic.NewTokenLogic),
	kessoku.Provide(logic.NewATALogic),
	kessoku.Provide(logic.NewLogicAdaptor),
	kessoku.Provide(logic.NewWalletServiceLogic),
)
var _ = kessoku.Inject[*App](
	"InitializeApp",
	AllSet,
	kessoku.Provide(newApp),
)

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
