package dashboard

import (
	"embed"
	"html/template"
	"io/fs"
	"net/http"

	"wallet-backend/service/wallet-svr/internal/config"
	"wallet-backend/service/wallet-svr/internal/event"
	"wallet-backend/service/wallet-svr/internal/logic"

	"github.com/zeromicro/go-zero/rest"
)

//go:embed templates/* static/*
var embedFS embed.FS

type DashboardServer struct {
	server     *rest.Server
	handler    *DashboardHandler
	sseHandler *event.SseHandler
}

func NewDashboardServer(c *config.Config, sseHandler *event.SseHandler,
	blockLogic logic.IBlockLogic, balanceLogic logic.IBalanceLogic, transactionLogic logic.ITransactionLogic) *DashboardServer {
	tmpl := template.Must(template.ParseFS(embedFS, "templates/*.html"))
	subFS, _ := fs.Sub(embedFS, "static")

	handler := NewDashboardHandler(c, sseHandler, tmpl, blockLogic, balanceLogic, transactionLogic)

	server := rest.MustNewServer(c.Rest,
		rest.WithCors("*"), rest.WithFileServer("/static", http.FS(subFS)))

	ds := &DashboardServer{
		server:     server,
		handler:    handler,
		sseHandler: sseHandler,
	}

	ds.registerRoutes()
	return ds
}

func (ds *DashboardServer) registerRoutes() {
	ds.server.AddRoutes([]rest.Route{
		{Method: http.MethodGet, Path: "/", Handler: ds.handler.HandleDashboard},
	})
	ds.server.AddRoute(rest.Route{
		Method:  http.MethodGet,
		Path:    "/api/events",
		Handler: ds.sseHandler.Serve,
	}, rest.WithTimeout(0))
}

func (ds *DashboardServer) Start() {
	ds.server.Start()
}

func (ds *DashboardServer) Stop() {
	ds.sseHandler.Stop()
	ds.server.Stop()
}
