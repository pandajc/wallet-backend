package constants

import (
	"errors"
	"fmt"
	"strings"
)

const (
	ACTIVE   = 1
	INACTIVE = 2
)

type TxStatus string

const (
	TxStatusCreateUnsigned TxStatus = "create_unsigned"
	TxStatusSigned         TxStatus = "signed"
	TxStatusBroadcasted    TxStatus = "broadcasted"
	TxStatusSuccess        TxStatus = "success"
	TxStatusFailed         TxStatus = "failed"
)

type AddressType string

const (
	AddressTypeEOA      AddressType = "eoa"
	AddressTypeCollect  AddressType = "collect"
	AddressTypeWithdraw AddressType = "withdraw"
	AddressTypeFee      AddressType = "fee"
	AddressTypeCold     AddressType = "cold"
)

func GetInternalAddressTypes() []AddressType {
	return []AddressType{
		AddressTypeCollect,
		AddressTypeCold,
		AddressTypeFee,
		AddressTypeWithdraw,
	}
}

func (at AddressType) String() string {
	return string(at)
}

func ParseAddressType(s string) (AddressType, error) {
	switch strings.ToLower(s) {
	case string(AddressTypeEOA):
		return AddressTypeEOA, nil
	case string(AddressTypeCollect):
		return AddressTypeCollect, nil
	case string(AddressTypeWithdraw):
		return AddressTypeWithdraw, nil
	case string(AddressTypeFee):
		return AddressTypeFee, nil
	case string(AddressTypeCold):
		return AddressTypeCold, nil
	default:
		return "", fmt.Errorf("invalid address type: %s", s)
	}
}

type TransactionType string

const (
	TxTypeUnKnow     TransactionType = "unknow"
	TxTypeDeposit    TransactionType = "deposit"
	TxTypeWithdraw   TransactionType = "withdraw"
	TxTypeCollection TransactionType = "collection"
	TxTypeAllocate   TransactionType = "allocate"
	TxTypeHot2Cold   TransactionType = "hot2cold"
	TxTypeCold2Hot   TransactionType = "cold2hot"
	TxTypeDepositFee TransactionType = "depositfee"
	TxTypeAbnormal   TransactionType = "abnormal"
)

func ParseTransactionType(s string) (TransactionType, error) {
	switch s {
	case string(TxTypeDeposit):
		return TxTypeDeposit, nil
	case string(TxTypeWithdraw):
		return TxTypeWithdraw, nil
	case string(TxTypeCollection):
		return TxTypeCollection, nil
	case string(TxTypeAllocate):
		return TxTypeAllocate, nil
	case string(TxTypeHot2Cold):
		return TxTypeHot2Cold, nil
	case string(TxTypeCold2Hot):
		return TxTypeCold2Hot, nil
	case string(TxTypeDepositFee):
		return TxTypeDepositFee, nil
	case string(TxTypeAbnormal):
		return TxTypeAbnormal, nil
	default:
		return TxTypeUnKnow, errors.New("unknown transaction type")
	}
}

func IsInternalTxType(txType TransactionType) bool {
	return txType == TxTypeCollection || txType == TxTypeAllocate || txType == TxTypeHot2Cold ||
		txType == TxTypeCold2Hot || txType == TxTypeDepositFee
}

type SigAlg string

const (
	SigAlgEcdsa   SigAlg = "ECDSA"
	SigAlgEddsa   SigAlg = "EDDSA"
	SigAlgED25519 SigAlg = "ED25519"
)

func GetSigAlgByChain(chainName string) SigAlg {
	switch chainName {
	case ChainNameSolana:
		return SigAlgED25519
	case ChainNameEthereum:
		return SigAlgEcdsa
	case ChainNameSui:
		return SigAlgED25519
	default:
		return SigAlgEcdsa
	}
}

type FeeDepositStatus string

const (
	FeeDepositStatusNone    FeeDepositStatus = ""
	FeeDepositStatusTodo    FeeDepositStatus = "todo"
	FeeDepositStatusPending FeeDepositStatus = "pending"
	FeeDepositStatusDone    FeeDepositStatus = "done"
)

func (fd FeeDepositStatus) String() string {
	return string(fd)
}

const (
	ChainNameEthereum = "ethereum"
	ChainNameSolana   = "solana"
	ChainNameSui      = "sui"
)
