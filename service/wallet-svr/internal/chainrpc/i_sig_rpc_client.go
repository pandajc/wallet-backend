package chainrpc

import (
	"context"
	"wallet-backend/internal/constants"
)

type ISigRPCClient interface {
	SignTxMsg(ctx context.Context, sigAlgType constants.SigAlgType, rawTxHex string) (string, error)
}
