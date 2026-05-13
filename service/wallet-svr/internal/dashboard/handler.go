package dashboard

import (
	"context"
	"fmt"
	"html/template"
	"net/http"
	"sort"
	"time"

	"wallet-backend/internal/constants"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/event"
	"wallet-backend/service/wallet-svr/internal/logic"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/shopspring/decimal"
)

type DashboardHandler struct {
	svcCtx           *svc.ServiceContext
	sseHandler       *event.SseHandler
	tmpl             *template.Template
	blockLogic       logic.IBlockLogic
	balanceLogic     logic.IBalanceLogic
	transactionLogic logic.ITransactionLogic
	chainRpc         chainrpc.IChainRpcClient
	sigRpc           chainrpc.ISigRPCClient
}

func NewDashboardHandler(svcCtx *svc.ServiceContext, sseHandler *event.SseHandler,
	blockLogic logic.IBlockLogic, balanceLogic logic.IBalanceLogic,
	transactionLogic logic.ITransactionLogic, chainRpc chainrpc.IChainRpcClient,
	sigRpc chainrpc.ISigRPCClient) *DashboardHandler {
	tmpl := template.Must(template.ParseFS(embedFS, "templates/*.html"))
	return &DashboardHandler{
		svcCtx:           svcCtx,
		sseHandler:       sseHandler,
		tmpl:             tmpl,
		blockLogic:       blockLogic,
		balanceLogic:     balanceLogic,
		transactionLogic: transactionLogic,
		chainRpc:         chainRpc,
		sigRpc:           sigRpc,
	}
}

func (h *DashboardHandler) HandleDashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	data := map[string]interface{}{
		"Services":     h.getServices(),
		"ScanStatus":   h.getScanStatus(ctx),
		"Wallets":      h.getWallets(ctx),
		"Transactions": h.getRecentTransactions(ctx),
	}
	h.tmpl.ExecuteTemplate(w, "dashboard.html", data)
}

func (h *DashboardHandler) HandleStatus(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{"Services": h.getServices()}
	h.tmpl.ExecuteTemplate(w, "status_partial", data)
}

func (h *DashboardHandler) HandleScanStatus(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{"ScanStatus": h.getScanStatus(r.Context())}
	h.tmpl.ExecuteTemplate(w, "scan_status_partial", data)
}

func (h *DashboardHandler) HandleWallets(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{"Wallets": h.getWallets(r.Context())}
	h.tmpl.ExecuteTemplate(w, "wallets_partial", data)
}

func (h *DashboardHandler) HandleTransactions(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{"Transactions": h.getRecentTransactions(r.Context())}
	h.tmpl.ExecuteTemplate(w, "transactions_partial", data)
}

func (h *DashboardHandler) getServices() []map[string]interface{} {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	_, nodeErr := h.chainRpc.GetBlockNum(ctx)
	sigOnline := h.sigRpc.CheckHealth(ctx)

	return []map[string]interface{}{
		{"Name": "Wallet-SVR", "Addr": h.svcCtx.Config.ListenOn, "Online": true},
		{"Name": "Sign-SVR", "Addr": h.svcCtx.Config.GRpcClientConf.SigSvrEndpoints[0], "Online": sigOnline},
		{"Name": "Blockchain Node", "Addr": h.svcCtx.Config.Chain.ChainRpcUrls[0], "Online": nodeErr == nil},
	}
}

func (h *DashboardHandler) getScanStatus(ctx context.Context) map[string]interface{} {
	status := map[string]interface{}{
		"Chain":        h.svcCtx.Config.Chain.ChainName,
		"ScannedBlock": 0,
		"LatestBlock":  0,
		"Progress":     0,
	}
	lastBlock, _ := h.blockLogic.GetLatestBlock(ctx)
	if lastBlock != nil {
		status["LatestBlock"] = lastBlock.BlockNumber
	}
	return status
}

func (h *DashboardHandler) getWallets(ctx context.Context) []map[string]interface{} {
	internalTypes := constants.GetInternalAddressTypes()
	internalBals, _ := h.balanceLogic.ListBalanceByAddressType(ctx, 0, 500, internalTypes, nil)
	eoaBals, _ := h.balanceLogic.ListBalanceByAddressType(ctx, 0, 500,
		[]constants.AddressType{constants.AddressTypeEOA}, nil)

	var wallets []map[string]interface{}
	for _, b := range internalBals {
		wallets = append(wallets, walletItem(b.Address, b.AddressType, b.TokenAddress, b.Balance, b.LockBalance, true))
	}
	for _, b := range eoaBals {
		wallets = append(wallets, walletItem(b.Address, b.AddressType, b.TokenAddress, b.Balance, b.LockBalance, false))
	}
	return wallets
}

func walletItem(addr, addrType, token string, balance, lockBalance decimal.Decimal, isSystem bool) map[string]interface{} {
	return map[string]interface{}{
		"Address":  addr,
		"AddrType": addrType,
		"Token":    tokenDisplayName(token, ""),
		"Balance":  balance.String(),
		"Locked":   lockBalance.String(),
		"IsSystem": isSystem,
	}
}

func (h *DashboardHandler) getRecentTransactions(ctx context.Context) []map[string]interface{} {
	rawTxs, _ := h.transactionLogic.ListRecentRawTxs(ctx, 10)
	txRecords, _ := h.transactionLogic.ListRecentTxRecords(ctx, 10)

	type txItem struct {
		ID     int64
		TxType string
		From   string
		To     string
		Amount string
		Token  string
		Fee    string
		Status string
		Time   time.Time
	}

	var items []txItem
	for _, t := range rawTxs {
		items = append(items, txItem{
			ID:     t.ID,
			TxType: t.TxType,
			From:   t.FromAddress,
			To:     t.ToAddress,
			Amount: t.Amount.String(),
			Token:  tokenDisplayName(t.TokenAddress, ""),
			Fee:    calcFee(t.MaxFeePerGas, t.MaxPriorityFeePerGas, t.GasLimit),
			Status: t.Status,
			Time:   t.CreateTime,
		})
	}
	for _, t := range txRecords {
		items = append(items, txItem{
			ID:     t.ID,
			TxType: t.TxType,
			From:   t.FromAddress,
			To:     t.ToAddress,
			Amount: t.Amount.String(),
			Token:  tokenDisplayName(t.TokenAddress, ""),
			Fee:    t.Fee.String(),
			Status: txRecordStatus(t.Status),
			Time:   t.CreateTime,
		})
	}

	sort.Slice(items, func(i, j int) bool {
		return items[i].Time.After(items[j].Time)
	})
	if len(items) > 10 {
		items = items[:10]
	}

	var result []map[string]interface{}
	for _, item := range items {
		result = append(result, map[string]interface{}{
			"ID":     item.ID,
			"TxType": item.TxType,
			"From":   item.From,
			"To":     item.To,
			"Amount": item.Amount,
			"Token":  item.Token,
			"Fee":    item.Fee,
			"Status": item.Status,
			"Time":   item.Time.Format("01-02 15:04:05"),
		})
	}
	return result
}

func tokenDisplayName(tokenAddress, chainName string) string {
	if tokenAddress == "" {
		return chainName
	}
	return tokenAddress
}

func calcFee(maxFee, priorityFee decimal.Decimal, gasLimit int32) string {
	fee := maxFee.Mul(decimal.NewFromInt(int64(gasLimit)))
	return fee.String()
}

func txRecordStatus(status int32) string {
	switch status {
	case 1:
		return "success"
	case 0:
		return "failed"
	default:
		return fmt.Sprintf("%d", status)
	}
}
