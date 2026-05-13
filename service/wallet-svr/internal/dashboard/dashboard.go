package dashboard

import (
	"embed"
	"fmt"
	"io/fs"
	"net/http"

	"wallet-backend/service/wallet-svr/internal/event"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/zeromicro/go-zero/rest"
)

//go:embed templates/* static/*
var embedFS embed.FS

type DashboardServer struct {
	svcCtx           *svc.ServiceContext
	handler          *DashboardHandler
	server           *rest.Server
	sseHandler       *SseHandler
	eventBus         *event.EventBus
	DashboardHandler *DashboardHandler
	subscribeCh      chan *event.DashboardEvent
	available        bool
}

func NewDashboardServer(svcCtx *svc.ServiceContext, sseHandler *SseHandler,
	handler *DashboardHandler) *DashboardServer {

	subFS, _ := fs.Sub(embedFS, "static")
	server := rest.MustNewServer(svcCtx.Config.Rest,
		rest.WithCors("*"), rest.WithFileServer("/static", http.FS(subFS)))

	ds := &DashboardServer{
		svcCtx:           svcCtx,
		available:        true,
		server:           server,
		handler:          handler,
		sseHandler:       sseHandler,
		eventBus:         svcCtx.EventBus,
		DashboardHandler: handler,
	}
	if svcCtx.Config.Rest.Port > 0 {
		ds.available = true
		ds.registerRoutes()
	}
	return ds
}

func (ds *DashboardServer) registerRoutes() {
	ds.server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/", Handler: ds.handler.HandleDashboard},
		{Method: http.MethodGet, Path: "/api/status", Handler: ds.handler.HandleStatus},
		{Method: http.MethodGet, Path: "/api/scan-status", Handler: ds.handler.HandleScanStatus},
		{Method: http.MethodGet, Path: "/api/wallets", Handler: ds.handler.HandleWallets},
		{Method: http.MethodGet, Path: "/api/transactions", Handler: ds.handler.HandleTransactions},
	})
	ds.server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/api/events",
		Handler: ds.sseHandler.Serve,
	}, rest.WithTimeout(0))
}

func (ds *DashboardServer) Start() {
	go ds.server.Start()
	ds.startSseBridge()
	fmt.Printf("Starting dashboard at 0.0.0.0:%d...\n", ds.svcCtx.Config.Rest.Port)
}

func (ds *DashboardServer) Stop() {
	if ds.subscribeCh != nil {
		ds.eventBus.Unsubscribe(ds.subscribeCh)
	}
	ds.sseHandler.Stop()
	ds.server.Stop()
}

func (ds *DashboardServer) startSseBridge() {
	ds.subscribeCh = ds.eventBus.Subscribe()
	go func() {
		for evt := range ds.subscribeCh {
			ds.sseHandler.Publish(evt)
		}
	}()
}

func (ds *DashboardServer) IsAvailable() bool {
	return ds.available
}
