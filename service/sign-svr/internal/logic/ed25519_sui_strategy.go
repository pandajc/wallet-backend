package logic

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"

	"crypto/ed25519"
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
	privateKey, err := e.ed25519Base64KeyStore2PrivateKey(privateKeyStr)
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
	pk := e.ed25519PriKey2Base64KeyStore(signer.PriKey)
	return &KeyPair{
		PrivateKey: pk,
		PublicKey:  hexutil.Encode(signer.PubKey),
	}, nil
}

func (e *Ed25519SuiStrategy) ed25519PriKey2Base64KeyStore(priKey ed25519.PrivateKey) string {
	flag := byte(0x00)
	// ed25519.PrivateKey total 64 bytes, 32 privateKey + 32 publicKey
	// only use 32 privateKey
	// append ed25519 flag at the beginning
	keyWithFlag := append([]byte{flag}, priKey[:32]...)
	keystoreStr := base64.StdEncoding.EncodeToString(keyWithFlag)
	return keystoreStr
}

func (e *Ed25519SuiStrategy) ed25519Base64KeyStore2PrivateKey(b64Key string) (ed25519.PrivateKey, error) {
	decoded, err := base64.StdEncoding.DecodeString(b64Key)
	if err != nil {
		return nil, err
	}
	return decoded[1:], nil
}
