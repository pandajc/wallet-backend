//go:generate go tool kessoku $GOFILE

package kessokuinject

import (
	"wallet-backend/service/wallet-svr/internal/chainrpc"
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
)
var _ = kessoku.Inject[*App](
	"InitializeApp",
	AllSet,
	kessoku.Provide(newApp),
)

type App struct {
	WalletServiceServer *server.WalletServiceServer
	ChainScannerLogic   logic.IChainScannerLogic
	SseHandler          *event.SseHandler
	EventBus            *event.EventBus
	BlockLogic          logic.IBlockLogic
	BalanceLogic        logic.IBalanceLogic
	TransactionLogic    logic.ITransactionLogic
	ServiceContext      *svc.ServiceContext
}

func newApp(
	walletServiceServer *server.WalletServiceServer,
	chainScannerLogic logic.IChainScannerLogic,
	sseHandler *event.SseHandler,
	eventBus *event.EventBus,
	blockLogic logic.IBlockLogic,
	balanceLogic logic.IBalanceLogic,
	transactionLogic logic.ITransactionLogic,
	serviceContext *svc.ServiceContext) *App {
	serviceContext.EventBus = eventBus
	app := &App{
		WalletServiceServer: walletServiceServer,
		ChainScannerLogic:   chainScannerLogic,
		SseHandler:          sseHandler,
		EventBus:            eventBus,
		BlockLogic:          blockLogic,
		BalanceLogic:        balanceLogic,
		TransactionLogic:    transactionLogic,
		ServiceContext:      serviceContext,
	}
	return app
}
