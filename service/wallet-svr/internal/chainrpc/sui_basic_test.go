package chainrpc

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"math/big"
	"testing"

	"wallet-backend/service/wallet-svr/internal/config"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"

	"github.com/block-vision/sui-go-sdk/constant"
	"github.com/block-vision/sui-go-sdk/models"
	"github.com/block-vision/sui-go-sdk/signer"
	"github.com/btcsuite/btcutil/bech32"
	"github.com/stretchr/testify/assert"
	// "github.com/stretchr/testify/mock"
)

var (
	sk    = "suiprivkey1qrefwyrmm5rh4w9f5t7un6xkzxv05elr36g89u8v8a28mcu8vpe4sy0pc4c"
	b64sk = "APKXEHvdB3q4qaL9yejWEZj6Z+OOkHLw7D9UfeOHYHNY"
)

func TestSigner(t *testing.T) {
	sk, err := Base64SecretToBech32(sk)
	if err != nil {
		t.Errorf("failed to convert base64 secret to bech32 err: %v", err)
	}
	t.Logf("bech32 secret: %s", sk)
	sr, err := signer.NewSignerWithSecretKey(sk)
	if err != nil {
		t.Errorf("failed to create signer err: %v", err)
	}

	t.Logf("signer: %v", sr.Address)
}

func TestToBase64(t *testing.T) {
	sr, err := signer.NewSignerWithSecretKey(sk)
	if err != nil {
		t.Errorf("failed to create signer err: %v", err)
	}
	keystoreStr := pkByte2B64(sr.PriKey)
	t.Logf("base64 secret: %s", keystoreStr)
}

func pkByte2B64(priKey ed25519.PrivateKey) string {
	flag := byte(0x00) // Ed25519 的 flag
	keyWithFlag := append([]byte{flag}, priKey[:32]...)

	// 2. Base64 编码
	keystoreStr := base64.StdEncoding.EncodeToString(keyWithFlag)
	return keystoreStr
}

func TestBase64ToSigner(t *testing.T) {
	decoded, err := base64.StdEncoding.DecodeString(b64sk)
	if err != nil {
		t.Errorf("failed to decode base64 secret err: %v", err)
	}
	sr := signer.NewSigner(decoded[1:])

	t.Logf("signer: %v", sr.Address)
	keystoreStr := pkByte2B64(sr.PriKey)
	t.Logf("base64 secret: %s", keystoreStr)
}

func Base64SecretToBech32(sk string) (string, error) {
	decoded, err := base64.StdEncoding.DecodeString(sk)
	if err != nil {
		return "", err
	}
	fiveBit, err := bech32.ConvertBits(decoded, 8, 5, true)
	if err != nil {
		return "", err
	}
	sk, err = bech32.Encode("suiprivkey", fiveBit)
	if err != nil {
		return "", err
	}
	return sk, nil
}

func TestSuiClient_BuildRawTx(t *testing.T) {
	ctx := context.Background()
	from := "0x09e79670e2d43964a0cbcb32a35b4a4381b265fecf604663e9d576340281b0a0"
	to := "0xa0c8afa0741d5aed69996e9ac90653f83396894751cea93d07fd155a22d45fb3"
	sc := newSuiClient(ctx, &svc.ServiceContext{
		Config: &config.Config{
			Chain: config.ChainConfig{
				ChainID:      1,
				ChainName:    "sui",
				ChainRpcUrls: []string{"http://127.0.0.1:9000"},
			},
		},
	})
	var s *SuiClient = sc.(*SuiClient)
	b64Tx, err := s.BuildRawTx(ctx, types.TransactionDTO{
		FromAddress: from,
		ToAddress:   to,
		Amount:      big.NewInt(123),
	})
	if err != nil {
		t.Errorf("failed to build raw transaction err: %v", err)
	}
	signer, err := signer.NewSignerWithSecretKey(sk)
	if err != nil {
		t.Errorf("failed to create signer err: %v", err)
	}
	signedTx, err := signer.SignMessage(b64Tx, constant.TransactionDataIntentScope)
	if err != nil {
		t.Errorf("failed to sign transaction err: %v", err)
	}
	req := models.SuiExecuteTransactionBlockRequest{
		TxBytes:   signedTx.Message,
		Signature: []string{signedTx.Signature},
		Options: models.SuiTransactionBlockOptions{
			ShowInput:          true,
			ShowRawInput:       true,
			ShowEffects:        true,
			ShowEvents:         true,
			ShowObjectChanges:  true,
			ShowBalanceChanges: true,
		},
		RequestType: "WaitForLocalExecution",
	}
	t.Logf("req: %v", req)
	resp, err := s.client.SuiExecuteTransactionBlock(ctx, req)
	assert.NoError(t, err)
	t.Logf("digest :%v", resp.Digest)
	t.Logf("resp: %v", resp)
}

/*

# 启动本地节点
# 不保存状态
RUST_LOG="off,sui_node=info" sui start --with-faucet --force-regenesis
# 保存状态
# 生成一个genesis
sui genesis  --with-faucet   --force
# 启动
RUST_LOG="off,sui_node=info" sui start

# 创建一个新的环境，别名local，rpc地址为本地节点
sui client new-env --alias local --rpc http://127.0.0.1:9000

# 切换到local环境
sui client switch --env local

# 查看当前环境
sui client active-env

# 创建一个新的地址
sui client new-address ed25519
# 转换私钥 base64 -> bech32
sui keytool convert AJ3ZrjbuUbkSoDZMWMHyEzO82tLZGRGqEnImxRK+KFEC


# 列出地址，带别名和active状态
sui client addresses
# 更改别名
sui keytool update-alias <OLD-ALIAS> <NEW-ALIAS>

# 正在使用的地址
sui client active-address
# 切换使用的地址
sui client switch --address <ADDRESS>
# 列出地址的详细信息
sui keytool list


# 请求水龙头
sui client faucet

# 查看gas对象
sui client gas
# 查看余额
sui client balance

# 列出地址的所有对象
sui client objects <ADDRESS>

# 查看交易信息
sui client tx-block HJKPh6QC2GfCVsUUA6a3zEFUyadPYdTJ6q7QEuDGXemW

 curl --location --request POST 'http://127.0.0.1:9000' --header 'Content-Type: application/json' --data-raw '{
  "jsonrpc": "2.0",
  "id": 1,
  "method": "sui_getLatestCheckpointSequenceNumber",
  "params": []
}'



*/
