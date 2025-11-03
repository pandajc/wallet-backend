package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// TransactionRawTabAllPtr 与 TransactionRawTab 字段名一致，所有属性均为指针类型
type TransactionRawTabPtr struct {
	ID                   *int64           `json:"id"`
	FromAddress          *string          `json:"from_address"`
	ToAddress            *string          `json:"to_address"`
	TokenAddress         *string          `json:"token_address"`
	Amount               *decimal.Decimal `json:"amount"`
	GasLimit             *int32           `json:"gas_limit"`
	MaxFeePerGas         *decimal.Decimal `json:"max_fee_per_gas"`
	MaxPriorityFeePerGas *decimal.Decimal `json:"max_priority_fee_per_gas"`
	TxSignHex            *string          `json:"tx_sign_hex"`
	Status               *string          `json:"status"`
	TxType               *string          `json:"tx_type"`
	BlockHash            *string          `json:"block_hash"`
	BlockNumber          *int64           `json:"block_number"`
	Hash                 *string          `json:"hash"`
	CreateTime           *time.Time       `json:"create_time"`
	UpdateTime           *time.Time       `json:"update_time"`
}
