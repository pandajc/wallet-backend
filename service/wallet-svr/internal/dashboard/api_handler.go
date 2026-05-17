package dashboard

import (
	"context"
	"errors"
	"net/http"

	"wallet-backend/internal/errs"
	"wallet-backend/internal/pb/commonpb"
	"wallet-backend/service/wallet-svr/internal/logic"
	"wallet-backend/service/wallet-svr/pb/walletsvr"

	"github.com/zeromicro/go-zero/rest/httpx"
)

type (
	WithdrawReq struct {
		From   string `json:"from"`
		To     string `json:"to"`
		Amount string `json:"amount"`
		Token  string `json:"token"`
	}

	ApplyAccountsReq struct {
		Count       uint32 `json:"count"`
		AddressType string `json:"address_type"`
	}

	AddTokenReq struct {
		TokenAddress     string `json:"token_address"`
		CollectThreshold string `json:"collect_threshold"`
	}

	InitATAReq struct {
		Owners       []string `json:"owners"`
		TokenAddress string   `json:"token_address"`
	}
)

type ApiHandler struct {
	walletServiceLogic logic.IWalletServiceLogic
	transactionLogic   logic.ITransactionLogic
}

func NewApiHandler(wsl logic.IWalletServiceLogic, tl logic.ITransactionLogic) *ApiHandler {
	return &ApiHandler{
		walletServiceLogic: wsl,
		transactionLogic:   tl,
	}
}

func (h *ApiHandler) HandleWithdraw(w http.ResponseWriter, r *http.Request) {
	var req WithdrawReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}
	err := h.transactionLogic.Withdraw(r.Context(), &walletsvr.WithdrawReq{
		From:   req.From,
		To:     req.To,
		Amount: req.Amount,
		Token:  req.Token,
	})
	if err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}
	httpx.OkJsonCtx(r.Context(), w, nil)
}

func (h *ApiHandler) HandleApplyAccounts(w http.ResponseWriter, r *http.Request) {
	var req ApplyAccountsReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}
	if req.Count == 0 {
		req.Count = 1
	}
	accounts, err := h.walletServiceLogic.ApplyAccounts(r.Context(), req.Count, req.AddressType)
	if err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}
	httpx.OkJsonCtx(r.Context(), w, accounts)
}

func (h *ApiHandler) HandleAddToken(w http.ResponseWriter, r *http.Request) {
	var req AddTokenReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}
	err := h.walletServiceLogic.AddToken(r.Context(), &walletsvr.AddTokenReq{
		TokenAddress:     req.TokenAddress,
		CollectThreshold: req.CollectThreshold,
	})
	if err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}
	httpx.OkJsonCtx(r.Context(), w, nil)
}

func (h *ApiHandler) HandleInitATA(w http.ResponseWriter, r *http.Request) {
	var req InitATAReq
	if err := httpx.Parse(r, &req); err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}
	resp, err := h.walletServiceLogic.InitATA(r.Context(), req.Owners, req.TokenAddress)
	if err != nil {
		httpx.ErrorCtx(r.Context(), w, err)
		return
	}
	httpx.OkJsonCtx(r.Context(), w, resp)
}

// registerErrorHandler 注册自定义错误处理器，让 httpx.ErrorCtx 自动处理 BizError
func registerErrorHandler() {
	httpx.SetErrorHandlerCtx(func(ctx context.Context, err error) (int, any) {
		var bizErr *commonpb.BizError
		if errors.As(err, &bizErr) {
			return http.StatusOK, map[string]interface{}{
				"code": bizErr.GetCode(),
				"msg":  bizErr.GetMsg(),
			}
		}
		return http.StatusOK, map[string]interface{}{
			"code": errs.ErrCodeSystemError,
			"msg":  "internal server error",
		}
	})
}
