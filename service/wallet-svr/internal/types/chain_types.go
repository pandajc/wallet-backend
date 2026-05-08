package types

import (
	"math/big"
	"wallet-backend/internal/constants"
)

type Wallet struct {
	Address    string
	PublicKey  string
	PrivateKey string
}

type Transaction struct {
	BlockNumber     *big.Int // 区块号
	BlockHash       string   // 区块哈希
	Hash            string   // 交易hash
	From            string   // 交易者
	To              string   // 接收者
	FromAddressType string
	ToAddressType   string
	Status          uint     // 状态（0：未完成，1：已完成）
	TokenAddress    string   // 合约地址
	Amount          *big.Int // 交易额
	IsToken         bool
	// GasFee       *big.Int // gas费
	// GasPrice *big.Int // 每单位gas价格
	Nonce     uint64 // 交易nonce
	FailedMsg string // 失败信息
}

type Block struct {
	BlockNumber *big.Int // 区块号
	BlockHash   string   // 区块哈希
	ParentHash  string   // 父区块哈希
	Timestamp   int64    // 时间戳
}

type TransactionConfirmed struct {
	BlockNumber       *big.Int // 区块号
	BlockHash         string   // 区块哈希
	Hash              string   // 交易hash
	Status            uint     // 状态（0：失败，1：成功）
	GasUsed           *big.Int // gas消耗
	EffectiveGasPrice *big.Int // 有效gas价格，包含小费
	GasFee            *big.Int // 实际gas费用
	FailedMsg         string
}

type FeeInfo struct {
	SuggestGasPrice     *big.Int
	SuggestGasTipCap    *big.Int
	MaxFeePerGas        *big.Int
	GasTipCapWithLevels *GasTipCapWithLevels
}

type GasTipCapWithLevels struct {
	Low            *big.Int
	Medium         *big.Int
	High           *big.Int
	LowMultiple    float32
	MediumMultiple float32
	HighMultiple   float32
}

type TransactionDTO struct {
	ID                   int64
	FromAddress          string
	ToAddress            string
	TokenAddress         string
	Amount               *big.Int
	GasLimit             int64
	MaxFeePerGas         *big.Int
	MaxPriorityFeePerGas *big.Int
	TxSignHex            string
	Nonce                uint64
	Status               constants.TxStatus
	Txtype               constants.TransactionType
	Hash                 string
	BlockHash            string
	BlockNumber          int64
	Fee                  *big.Int
	AddressID            int64 // 发起提现用户的地址ID
	OwnerAddress         string
}

type TokenInfo struct {
	Name     string
	Decimals uint8
	Symbol   string
}

type UpdateTxParams struct {
	Tx        *Transaction
	Confirmed *TransactionConfirmed
	TxType    constants.TransactionType
}
