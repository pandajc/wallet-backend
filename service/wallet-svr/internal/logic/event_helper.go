package logic

import (
	"context"
	"time"

	"wallet-backend/service/wallet-svr/internal/event"
	"wallet-backend/service/wallet-svr/internal/svc"
)

func publishEvent(ctx context.Context, svcCtx *svc.ServiceContext, txType string, action event.EventAction,
	from, to, amount, token, status, txHash string) {
	svcCtx.EventBus.Publish(&event.DashboardEvent{
		Timestamp: time.Now(),
		TxType:    txType,
		Action:    string(action),
		From:      from,
		To:        to,
		Amount:    amount,
		Token:     token,
		Status:    status,
		TxHash:    txHash,
	})
}
