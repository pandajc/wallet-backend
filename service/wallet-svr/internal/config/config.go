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
	ChainName    string
}

type Business struct {
	ConfigFromDB
	CollectNativeTokenRemainAmount *big.Int
	MinNativeTokenAmountForFee     *big.Int
	// 归集 分配 热转冷 定时任务时间间隔
	// 区块确认数

}

type ConfigFromDB struct {
	CollectWalletAddresses  []string
	WithdrawWalletAddresses []string
	FeeWalletAddresses      []string
	ColdWalletAddresses     []string
}
