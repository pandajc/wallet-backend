package config

import (
	"math/big"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
	Business
}

type Business struct {
	ConfigFromDB
	ChainRpcUrls []string
	ChainID      int64
}

type ConfigFromDB struct {
	CollectWalletAddresses         []string
	WithdrawWalletAddresses        []string
	FeeWalletAddresses             []string
	ColdWalletAddresses            []string
	CollectNativeTokenRemainAmount *big.Int
	MinNativeTokenAmountForFee     *big.Int
}
