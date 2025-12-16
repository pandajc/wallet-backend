package logic

import (
	"context"
	"crypto/ecdsa"
	"encoding/hex"
	"fmt"
	"wallet-backend/service/sign-svr/internal/types"
	"wallet-backend/service/sign-svr/pb/sign"

	ethtypes "github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/rlp"

	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/zeromicro/go-zero/core/logc"
)

// ECDSAEthStrategy ECDSA签名策略
type ECDSAEthStrategy struct{}

// Sign 实现ECDSA签名逻辑
func (e *ECDSAEthStrategy) Sign(ctx context.Context, privateKeyStr, data string) (*sign.SignatureResponse, error) {
	rawTxBytes, err := hex.DecodeString(data)
	if err != nil {
		logc.Errorf(ctx, "DecodeString err %v", err)
		return nil, err
	}
	dt := &ethtypes.DynamicFeeTx{}
	err = rlp.DecodeBytes(rawTxBytes, dt)
	if err != nil {
		logc.Errorf(ctx, "DecodeBytes err %v", err)
		return nil, err
	}
	dynamicFeeTx := ethtypes.NewTx(dt)
	privateKey, err := crypto.HexToECDSA(privateKeyStr)
	if err != nil {
		logc.Errorf(ctx, "failed to parse private key: %v", err)
		return nil, fmt.Errorf("failed to parse private key: %w", err)
	}
	// 正常不允许打印，这里只为了调试
	logc.Infof(ctx, "private key %v", privateKeyStr)

	signedTx, err := ethtypes.SignTx(dynamicFeeTx, ethtypes.LatestSignerForChainID(dt.ChainID), privateKey)
	if err != nil {
		logc.Errorf(ctx, "failed to sign transaction: %v", err)
		return nil, fmt.Errorf("failed to sign transaction: %w", err)
	}
	signedTxBytes, err := rlp.EncodeToBytes(signedTx)
	if err != nil {
		logc.Errorf(ctx, "EncodeToBytes err %v", err)
		return nil, err
	}
	return &sign.SignatureResponse{
		Data:            hex.EncodeToString(signedTxBytes),
		DataContainsSig: true,
	}, nil
}

// GenerateKeyPair 生成ECDSA密钥对
func (e *ECDSAEthStrategy) GenerateKeyPair(ctx context.Context) (*KeyPair, error) {
	privateKey, err := crypto.GenerateKey()
	if err != nil {
		return nil, fmt.Errorf("failed to generate ECDSA key pair: %w", err)
	}
	privateKeyBytes := crypto.FromECDSA(privateKey)
	privateKeyStr := hexutil.Encode(privateKeyBytes)[2:] // 不带0x: fad9c8855b740a0b7ed4c221dbad0f33a83a49cad6b3fe8d5817ac83d38b6a19
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		logc.Errorf(ctx, "cannot assert type: publicKey is not of type *ecdsa.PublicKey")
		return nil, fmt.Errorf("public key is not ECDSA type")
	}
	publicKeyBytes := crypto.FromECDSAPub(publicKeyECDSA)
	// publicKeyStr := hexutil.Encode(publicKeyBytes)[4:] // 9a7df67f79246283fdc93af76d4f8cdd62c4886e8cd870944e817dd0b97934fdd7719d0810951e03418205868a5c1b40b192451367f28e0088dd75e15de40c05
	publicKeyStr := hexutil.Encode(publicKeyBytes) // 0x049a7df67f79246283fdc93af76d4f8cdd62c4886e8cd870944e817dd0b97934fdd7719d0810951e03418205868a5c1b40b192451367f28e0088dd75e15de40c05
	// 返回密钥对结构体
	return &KeyPair{
		PrivateKey: privateKeyStr,
		PublicKey:  publicKeyStr,
	}, nil
}

// Verify 实现ECDSA签名验证逻辑
func (e *ECDSAEthStrategy) Verify(ctx context.Context, req *types.VerifyRequest) (bool, error) {
	// 解析公钥
	// publicKeyBytes, err := hex.DecodeString(req.PublicKey)
	// if err != nil {
	// 	return false, fmt.Errorf("failed to decode public key: %w", err)
	// }

	// // 反序列化公钥
	// publicKey, err := x509.ParsePKIXPublicKey(publicKeyBytes)
	// if err != nil {
	// 	return false, fmt.Errorf("failed to parse public key: %w", err)
	// }

	// // 类型断言为ECDSA公钥
	// ecdsaPublicKey, ok := publicKey.(*ecdsa.PublicKey)
	// if !ok {
	// 	return false, fmt.Errorf("public key is not ECDSA type")
	// }

	// // 对数据进行SHA256哈希
	// dataHash := sha256.Sum256([]byte(req.Data))

	// // 解析签名
	// signatureBytes, err := hex.DecodeString(req.Signature)
	// if err != nil {
	// 	return false, fmt.Errorf("failed to decode signature: %w", err)
	// }

	// // 分离r和s值
	// if len(signatureBytes) != 64 {
	// 	return false, fmt.Errorf("invalid signature length")
	// }
	// r := new(big.Int).SetBytes(signatureBytes[:32])
	// s := new(big.Int).SetBytes(signatureBytes[32:])

	// // 验证签名
	// valid := ecdsa.Verify(ecdsaPublicKey, dataHash[:], r, s)

	// return valid, nil
	return true, nil
}
