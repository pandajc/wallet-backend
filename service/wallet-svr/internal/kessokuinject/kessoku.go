//go:generate go tool kessoku $GOFILE

package kessokuinject

import (
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/dashboard"
	"wallet-backend/service/wallet-svr/internal/event"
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
	kessoku.Provide(event.NewSseHandler),
	kessoku.Provide(event.NewEventBus),
	kessoku.Provide(dashboard.NewDashboardHandler),
	kessoku.Provide(dashboard.NewDashboardServer),
)
var _ = kessoku.Inject[*App](
	"InitializeApp",
	AllSet,
	kessoku.Provide(newApp),
)

type App struct {
	WalletServiceServer *server.WalletServiceServer
	ChainScannerLogic   logic.IChainScannerLogic
	DashboardServer     *dashboard.DashboardServer
}

func newApp(
	walletServiceServer *server.WalletServiceServer,
	chainScannerLogic logic.IChainScannerLogic,
	dashboardServer *dashboard.DashboardServer,
) *App {

	app := &App{
		WalletServiceServer: walletServiceServer,
		ChainScannerLogic:   chainScannerLogic,
		DashboardServer:     dashboardServer,
	}
	return app
}
