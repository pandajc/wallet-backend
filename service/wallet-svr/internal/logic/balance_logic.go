package logic

import (
	"context"
	"errors"
	"fmt"
	"time"

	"wallet-backend/internal/constants"
	"wallet-backend/internal/errs"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/logc"

	"gorm.io/gen"
	"gorm.io/gen/field"
	"gorm.io/gorm"
)

type IBalanceLogic interface {
	ListBalanceByAddressType(ctx context.Context, offset, limit int,
		addressTypes []constants.AddressType, feeDepositStatuses []constants.FeeDepositStatus) (list []*model.BalanceTab, err error)
	UpsertBalance(ctx context.Context, address, tokenAddress string, addressType constants.AddressType, amount decimal.Decimal, db *gorm.DB) error
	SetBalance(ctx context.Context, address, tokenAddress string, amount decimal.Decimal) error
	ListBalanceByAddress(ctx context.Context, address string, offset, limit int) (list []*model.BalanceTab, err error)
	GetBalanceByAddressAndToken(ctx context.Context, address, tokenAddress string) (*model.BalanceTab, error)
	DecreaseLockBalance(ctx context.Context, address, tokenAddress string, amount decimal.Decimal, db *gorm.DB) error
	RollbackLockBalance(ctx context.Context, address, tokenAddress string, amount decimal.Decimal, db *gorm.DB) error
	LockBalance(ctx context.Context, address, tokenAddress string, amount decimal.Decimal, db *gorm.DB) error
	BatchCreate(ctx context.Context, balanceTabs []*model.BalanceTab, batchSize int, db *gorm.DB) error
}

type BalanceLogic struct {
	svcCtx *svc.ServiceContext
}

func NewBalanceLogic(svcCtx *svc.ServiceContext) IBalanceLogic {
	return &BalanceLogic{svcCtx: svcCtx}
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

func (l *BalanceLogic) SetBalance(ctx context.Context, address, tokenAddress string, amount decimal.Decimal) error {
	bt := query.BalanceTab
	_, err := bt.WithContext(ctx).Where(bt.Address.Eq(address), bt.TokenAddress.Eq(tokenAddress)).
		UpdateSimple(bt.Balance.Value(amount), bt.UpdateTime.Value(time.Now()))
	return err
}

func (l *BalanceLogic) UpsertBalance(ctx context.Context, address, tokenAddress string, addressType constants.AddressType,
	amount decimal.Decimal, db *gorm.DB) error {
	if amount.IsNegative() {
		return errs.NewParamErr("amount cannot be negative ")
	}
	if db == nil {
		db = l.svcCtx.DB
	}

	sql := `
		INSERT INTO balance_tab (address, token_address, address_type, create_time, balance, lock_balance)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT (address, token_address) DO update SET balance = balance_tab.balance + ?, update_time = ?
	`
	now := time.Now()
	args := []interface{}{
		address,
		tokenAddress,
		addressType.String(),
		now,
		amount,
		decimal.Zero,
		amount, now,
	}
	return db.Exec(sql, args...).Error
}

func (l *BalanceLogic) ListBalanceByAddress(ctx context.Context, address string, offset, limit int) (list []*model.BalanceTab, err error) {
	bt := query.BalanceTab
	return bt.WithContext(ctx).Where(bt.Address.Eq(address)).Limit(limit).Offset(offset).Find()
}

// 余额的变动一定包含在其他事务中，由其他操作保证幂等性，对于同一笔交易必须保证只有一次余额变动
func (l *BalanceLogic) DecreaseLockBalance(ctx context.Context, address, tokenAddress string, amount decimal.Decimal, db *gorm.DB) error {
	if amount.IsNegative() {
		return fmt.Errorf("amount cannot be negative")
	}
	bt := query.BalanceTab
	if bt != nil {
		bt = &query.Use(db).BalanceTab
	}
	result := db.Exec(`
		UPDATE balance_tab 
		SET lock_balance = lock_balance - ?,
		update_time = ? 
		WHERE address = ? AND token_address = ? AND lock_balance >= ?
	`, amount, time.Now(), address, tokenAddress, amount)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		balance, err := bt.WithContext(ctx).Where(
			bt.Address.Eq(address),
			bt.TokenAddress.Eq(tokenAddress),
		).First()
		if err != nil {
			return err
		}
		if balance == nil {
			return fmt.Errorf("balance record does not exist")
		}
		return fmt.Errorf("insufficient lock balance")
	}

	return nil
}

// 回滚余额锁定
func (l *BalanceLogic) RollbackLockBalance(ctx context.Context, address, tokenAddress string, amount decimal.Decimal, db *gorm.DB) error {
	if amount.IsNegative() {
		return fmt.Errorf("amount cannot be negative")
	}
	bt := query.BalanceTab
	if db != nil {
		bt = &query.Use(db).BalanceTab
	}

	result := db.Exec(`
		UPDATE balance_tab 
		SET lock_balance = lock_balance - ?, balance = balance + ? , update_time = ?
		WHERE address = ? AND token_address = ? AND lock_balance >= ?
	`, amount, amount, time.Now(), address, tokenAddress, amount)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		balance, err := bt.WithContext(ctx).Where(
			bt.Address.Eq(address),
			bt.TokenAddress.Eq(tokenAddress),
		).First()
		if err != nil {
			return err
		}
		if balance == nil {
			return fmt.Errorf("balance record does not exist")
		}
		return fmt.Errorf("insufficient lock balance")
	}
	return nil
}

// 锁定余额，将balance减少指定金额，lock_balance增加相同金额
func (l *BalanceLogic) LockBalance(ctx context.Context, address, tokenAddress string, amount decimal.Decimal, db *gorm.DB) error {
	if amount.IsNegative() {
		return fmt.Errorf("amount cannot be negative")
	}
	bt := query.BalanceTab
	if db != nil {
		bt = &query.Use(db).BalanceTab
	}

	result := db.Exec(`
		UPDATE balance_tab 
		SET balance = balance - ?, lock_balance = lock_balance + ? 
		WHERE address = ? AND token_address = ? AND balance >= ?
	`, amount, amount, address, tokenAddress, amount)

	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		balance, err := bt.WithContext(ctx).Where(
			bt.Address.Eq(address),
			bt.TokenAddress.Eq(tokenAddress),
		).First()
		if err != nil {
			return err
		}
		if balance == nil {
			return fmt.Errorf("balance record does not exist")
		}
		return fmt.Errorf("insufficient balance")
	}
	return nil
}

func (l *BalanceLogic) GetBalanceByAddressAndToken(ctx context.Context, address, tokenAddress string) (*model.BalanceTab, error) {
	bt := query.BalanceTab
	balance, err := bt.WithContext(ctx).Where(bt.Address.Eq(address), bt.TokenAddress.Eq(tokenAddress)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return balance, nil
}

// 充值 出块后增加余额，无需冻结
// 提现 提交时-balance,+lock_balance，出块后-lock_balance，对用户的balance动账，而不是提现钱包的balance
// 归集 用户的balance不动
// 打手续费 用户的balance不动
// 热转冷 用户的balance不动
// 冷转热 用户的balance不动

func (l *BalanceLogic) BatchCreate(ctx context.Context, balanceTabs []*model.BalanceTab, batchSize int, db *gorm.DB) error {
	if len(balanceTabs) == 0 {
		return nil
	}
	bt := query.BalanceTab
	if db != nil {
		bt = &query.Use(db).BalanceTab
	}
	err := bt.WithContext(ctx).CreateInBatches(balanceTabs, batchSize)
	if err != nil {
		logc.Errorf(ctx, "BatchCreate balanceTabs failed, err: %v", err)
		return err
	}
	return nil
}
