package chainrpc

import (
	"context"
	"wallet-backend/internal/constants"
	sign "wallet-backend/service/sign-svr/pb/sign"
)

type ISigRPCClient interface {
	Sign(ctx context.Context, sigAlg constants.SigAlg, publicKey, dataHex string) (*sign.SignatureResponse, error)
	GenerateKeyPairs(ctx context.Context, count int, sigAlg constants.SigAlg) ([]string, error)
	CheckHealth(ctx context.Context) bool
}
