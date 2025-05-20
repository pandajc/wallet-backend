package logic

import (
	"context"
	"fmt"
	"time"

	"wallet-backend/internal/constants"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"

	"github.com/shopspring/decimal"

	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm"
)

type IBalanceLogic interface {
	ListBalanceByAddressType(ctx context.Context, offset, limit int,
		addressTypes []constants.AddressType, feeDepositStatuses []constants.FeeDepositStatus) (list []*model.BalanceTab, err error)
	UpsertBalanceByAddressAndToken(ctx context.Context, address, tokenAddress string, addressType constants.AddressType, diff decimal.Decimal) error
	ListBalanceByAddress(ctx context.Context, address string, offset, limit int) (list []*model.BalanceTab, err error)
}

type BalanceLogic struct{}

func NewBalanceLogic() IBalanceLogic {
	return &BalanceLogic{}
}

func (l *BalanceLogic) ListBalanceByAddressType(ctx context.Context, offset, limit int,
	addressTypes []constants.AddressType, feeDepositStatuses []constants.FeeDepositStatus) (list []*model.BalanceTab, err error) {
	bt := query.BalanceTab
	var conds []gen.Condition
	if len(addressTypes) > 0 {
		var ats []string
		for _, a := range addressTypes {
			ats = append(ats, a.String())
		}
		conds = append(conds, bt.AddressType.In(ats...))
	}
	joinOnConds := []field.Expr{
		query.AddressTab.Address.EqCol(bt.Address),
	}
	if len(feeDepositStatuses) > 0 {
		var fds []string
		for _, a := range feeDepositStatuses {
			fds = append(fds, a.String())
		}
		joinOnConds = append(joinOnConds, query.AddressTab.FeeDepositStatus.In(fds...))
	}
	return bt.WithContext(ctx).LeftJoin(query.AddressTab, joinOnConds...).Where(conds...).Limit(limit).Offset(offset).Find()
}

func (l *BalanceLogic) UpsertBalanceByAddressAndToken(ctx context.Context, address, tokenAddress string, addressType constants.AddressType, diff decimal.Decimal) error {
	// todo
	var db *gorm.DB

	now := time.Now()

	// 校验当记录不存在时，balanceDiff 不应该是负数
	if diff.IsNegative() {
		bt, err := query.BalanceTab.WithContext(ctx).Where(
			query.BalanceTab.Address.Eq(address),
			query.BalanceTab.TokenAddress.Eq(tokenAddress),
		).First()

		if err != nil {
			return err
		}
		if bt == nil {
			return fmt.Errorf("balanceDiff cannot be negative when record does not exist")
		}
	}

	// 拼接 SQL 语句
	sql := `
		INSERT INTO balance_tab (address, token_address, address_type, create_time, balance, lock_balance)
		VALUES (?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE 
	`
	if diff.IsNegative() {
		sql += " balance = balance - ?, "
	} else {
		sql += " balance = balance + ?, "
	}
	sql += `update_time = ?`
	if diff.IsNegative() {
		sql += ", lock_balance = lock_balance + ?"
	}

	// 准备参数
	args := []interface{}{
		address,
		tokenAddress,
		addressType.String(),
		now,
		diff,
		decimal.Zero,
	}
	if diff.IsNegative() {
		args = append(args, diff.Abs())
	} else {
		args = append(args, diff)
	}
	args = append(args, now)
	if diff.IsNegative() {
		args = append(args, diff.Abs())
	}
	result := db.Exec(sql, args...)
	return result.Error
}

func (l *BalanceLogic) ListBalanceByAddress(ctx context.Context, address string, offset, limit int) (list []*model.BalanceTab, err error) {
	bt := query.BalanceTab
	return bt.WithContext(ctx).Where(bt.Address.Eq(address)).Limit(limit).Offset(offset).Find()
}
