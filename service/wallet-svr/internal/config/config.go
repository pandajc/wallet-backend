package config

import (
	"math/big"

	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	zrpc.RpcServerConf
	Chain    ChainConfig
	Database DatabaseConfig
	Business Business
}

type DatabaseConfig struct {
	DSN string
}

type ChainConfig struct {
	ChainRpcUrls []string
	ChainID      int64
}

type Business struct {
	ConfigFromDB
	CollectNativeTokenRemainAmount *big.Int
	MinNativeTokenAmountForFee     *big.Int
}

type ConfigFromDB struct {
	CollectWalletAddresses  []string
	WithdrawWalletAddresses []string
	FeeWalletAddresses      []string
	ColdWalletAddresses     []string
}
