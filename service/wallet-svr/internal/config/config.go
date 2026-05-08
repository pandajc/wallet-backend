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
	CollectWalletAddresses         []string `json:",default=[]"`
	WithdrawWalletAddresses        []string `json:",default=[]"`
	FeeWalletAddresses             []string `json:",default=[]"`
	ColdWalletAddresses            []string `json:",default=[]"`
	CollectNativeTokenRemainAmount *big.Int
	MinNativeTokenAmountForFee     *big.Int
	// 扫块 归集 分配 热转冷 同步内部钱包余额 定时任务时间间隔
	ScanTaskIntervalSeconds            int64
	CollectTaskIntervalSeconds         int64
	AllocateTaskIntervalSeconds        int64
	DepositFeeTaskIntervalSeconds      int64
	HotToColdTaskIntervalSeconds       int64
	SyncInternalBalanceIntervalSeconds int64
	// 区块确认数
	Confirmations  int
	UseBloomFilter bool
}
