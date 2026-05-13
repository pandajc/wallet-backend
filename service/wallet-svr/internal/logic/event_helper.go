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

func publishScanProgress(ctx context.Context, svcCtx *svc.ServiceContext, scannedBlock, latestBlock int64) {
	var progress float64
	if latestBlock > 0 {
		progress = float64(scannedBlock) / float64(latestBlock) * 100
		if progress > 100 {
			progress = 100
		}
	}
	svcCtx.EventBus.Publish(&event.DashboardEvent{
		Timestamp:    time.Now(),
		TxType:       "scan_progress",
		Action:       "update",
		ScannedBlock: scannedBlock,
		LatestBlock:  latestBlock,
		Progress:     progress,
	})
}
