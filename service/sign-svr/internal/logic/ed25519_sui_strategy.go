package logic

import (
	"context"
	"fmt"
	"io"

	crypto_rand "crypto/rand"
	"wallet-backend/service/sign-svr/internal/types"
	"wallet-backend/service/sign-svr/pb/sign"

	"github.com/block-vision/sui-go-sdk/constant"
	"github.com/block-vision/sui-go-sdk/signer"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/zeromicro/go-zero/core/logc"
)

type Ed25519SuiStrategy struct{}

func (e *Ed25519SuiStrategy) Sign(ctx context.Context, privateKeyStr, base64Data string) (*sign.SignatureResponse, error) {
	privateKey, err := hexutil.Decode(privateKeyStr)
	if err != nil {
		logc.Errorf(ctx, "failed to decode private key err: %v", err)
		return nil, err
	}
	signer := signer.NewSigner(privateKey)
	signedTx, err := signer.SignMessage(base64Data, constant.TransactionDataIntentScope)
	if err != nil {
		logc.Errorf(ctx, "failed to sign transaction err: %v", err)
		return nil, err
	}
	return &sign.SignatureResponse{
		Data:            signedTx.Message,
		Signature:       signedTx.Signature,
		DataContainsSig: false,
	}, nil
}

func (e *Ed25519SuiStrategy) Verify(ctx context.Context, req *types.VerifyRequest) (bool, error) {
	return false, fmt.Errorf("no implementation")
}

func (e *Ed25519SuiStrategy) GenerateKeyPair(ctx context.Context) (*KeyPair, error) {
	rand := crypto_rand.Reader
	seed := make([]byte, 32)
	if _, err := io.ReadFull(rand, seed); err != nil {
		return nil, err
	}
	signer := signer.NewSigner(seed)
	return &KeyPair{
		PrivateKey: hexutil.Encode(signer.PriKey),
		PublicKey:  hexutil.Encode(signer.PubKey),
	}, nil
}
