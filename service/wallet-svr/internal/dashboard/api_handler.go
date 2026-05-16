package dashboard

import (
	"encoding/json"
	"errors"
	"net/http"

	"wallet-backend/internal/errs"
	"wallet-backend/internal/pb/commonpb"
	"wallet-backend/service/wallet-svr/internal/logic"
	"wallet-backend/service/wallet-svr/pb/walletsvr"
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
	var req struct {
		From   string `json:"from"`
		To     string `json:"to"`
		Amount string `json:"amount"`
		Token  string `json:"token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"code": errs.ErrCodeInvalidParam, "msg": "invalid request body"})
		return
	}
	err := h.transactionLogic.Withdraw(r.Context(), &walletsvr.WithdrawReq{
		From:   req.From,
		To:     req.To,
		Amount: req.Amount,
		Token:  req.Token,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, nil)
}

func (h *ApiHandler) HandleApplyAccounts(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Count       uint32 `json:"count"`
		AddressType string `json:"address_type"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"code": errs.ErrCodeInvalidParam, "msg": "invalid request body"})
		return
	}
	if req.Count == 0 {
		req.Count = 1
	}
	accounts, err := h.walletServiceLogic.ApplyAccounts(r.Context(), req.Count, req.AddressType)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, map[string]interface{}{
		"accounts": accounts,
	})
}

func (h *ApiHandler) HandleAddToken(w http.ResponseWriter, r *http.Request) {
	var req struct {
		TokenAddress     string `json:"token_address"`
		CollectThreshold string `json:"collect_threshold"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"code": errs.ErrCodeInvalidParam, "msg": "invalid request body"})
		return
	}
	err := h.walletServiceLogic.AddToken(r.Context(), &walletsvr.AddTokenReq{
		TokenAddress:     req.TokenAddress,
		CollectThreshold: req.CollectThreshold,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, nil)
}

func (h *ApiHandler) HandleInitATA(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Owners       []string `json:"owners"`
		TokenAddress string   `json:"token_address"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{"code": errs.ErrCodeInvalidParam, "msg": "invalid request body"})
		return
	}
	resp, err := h.walletServiceLogic.InitATA(r.Context(), req.Owners, req.TokenAddress)
	if err != nil {
		writeError(w, err)
		return
	}
	writeSuccess(w, resp)
}

func writeJSON(w http.ResponseWriter, statusCode int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, err error) {
	var bizErr *commonpb.BizError
	if errors.As(err, &bizErr) {
		writeJSON(w, http.StatusBadRequest, map[string]interface{}{
			"code": bizErr.GetCode(),
			"msg":  bizErr.GetMsg(),
		})
	} else {
		writeJSON(w, http.StatusInternalServerError, map[string]interface{}{
			"code": errs.ErrCodeSystemError,
			"msg":  "internal server error",
		})
	}
}

func writeSuccess(w http.ResponseWriter, data interface{}) {
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"code": 0,
		"msg":  "success",
		"data": data,
	})
}
