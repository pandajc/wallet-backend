package logic

import (
	"context"
	"fmt"

	"wallet-backend/service/sign-svr/internal/types"
	"wallet-backend/service/sign-svr/pb/sign"

	"github.com/gagliardetto/solana-go"
	"github.com/zeromicro/go-zero/core/logc"
)

type Ed25519SolanaStrategy struct{}

func (e *Ed25519SolanaStrategy) Sign(ctx context.Context, privateKeyStr, data string) (*sign.SignatureResponse, error) {
	privateKey, err := solana.PrivateKeyFromBase58(privateKeyStr)
	if err != nil {
		logc.Errorf(ctx, "failed to parse private key: %v, err: %v", privateKeyStr, err)
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}
	tx, err := solana.TransactionFromBase64(data)
	if err != nil {
		logc.Errorf(ctx, "failed to parse transaction: %v, err: %v", data, err)
		return nil, fmt.Errorf("failed to parse transaction: %w", err)
	}
	tx.Sign(func(key solana.PublicKey) *solana.PrivateKey {
		if key == privateKey.PublicKey() {
			return &privateKey
		}
		return nil
	})
	base64Tx, err := tx.ToBase64()
	if err != nil {
		logc.Errorf(ctx, "failed to serialize transaction: %v, err: %v", data, err)
		return nil, fmt.Errorf("failed to serialize transaction err: %v", err)
	}
	return &sign.SignatureResponse{
		Data:            base64Tx,
		DataContainsSig: true,
	}, nil
}

func (e *Ed25519SolanaStrategy) Verify(ctx context.Context, req *types.VerifyRequest) (bool, error) {
	return false, fmt.Errorf("no implementation")
}

func (e *Ed25519SolanaStrategy) GenerateKeyPair(ctx context.Context) (*KeyPair, error) {
	wallet := solana.NewWallet()
	return &KeyPair{
		PrivateKey: wallet.PrivateKey.String(),
		PublicKey:  wallet.PublicKey().String(),
	}, nil
}
