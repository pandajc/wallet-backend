package chainrpc

import (
	"context"
	"wallet-backend/internal/constants"
)

type ISigRPCClient interface {
	Sign(ctx context.Context, sigAlg constants.SigAlg, publicKey, dataHex string) (string, error)
	GenerateKeyPairs(ctx context.Context, count int, sigAlg constants.SigAlg) ([]string, error)
}
