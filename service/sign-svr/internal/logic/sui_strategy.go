package logic

import (
	"context"
	"fmt"

	"wallet-backend/service/sign-svr/internal/types"

	// "crypto/ed25519"
	// crypto_rand "crypto/rand"

	// "github.com/block-vision/sui-go-sdk/signer"
	"github.com/zeromicro/go-zero/core/logc"
)

type SuiStrategy struct{}

func (e *SuiStrategy) Sign(ctx context.Context, privateKeyStr, data string) (string, error) {
	logc.Infof(ctx, "sign data: %v, privateKey: %v", data, privateKeyStr)

	return "", nil
}

func (e *SuiStrategy) Verify(ctx context.Context, req *types.VerifyRequest) (bool, error) {
	return false, fmt.Errorf("no implementation")
}

func (e *SuiStrategy) GenerateKeyPair(ctx context.Context) (*KeyPair, error) {
	// pubK, priK, err := ed25519.GenerateKey(crypto_rand.Reader)
	// if err != nil {
	// 	return nil, err
	// }
	// // signer.NewSignerWithSecretKey(priK.)
	// return &KeyPair{
	// 	PrivateKey: priK,
	// 	PublicKey:  pubK,
	// }, nil
	return nil, nil
}
