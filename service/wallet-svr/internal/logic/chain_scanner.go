package logic

import (
	"context"
	"math/big"

	"wallet-backend/internal/constants"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/svc"

	"github.com/zeromicro/go-zero/core/logc"
)

type ChainScannerLogic struct {
	svcCtx       *svc.ServiceContext
	chainClient  *chainrpc.ETHClient
	addressLogic IAddressLogic
}

func NewChainScannerLogic(svcCtx *svc.ServiceContext) *ChainScannerLogic {
	return &ChainScannerLogic{
		svcCtx:       svcCtx,
		addressLogic: NewAddressLogic(),
	}
}

func (d *ChainScannerLogic) start(ctx context.Context) {
	logc.Infof(ctx, "ChainScannerLogic start")
	var (
		fromBlockNum = big.NewInt(0)
		toBlockNum   = big.NewInt(0)
	)
	for i := fromBlockNum; i.Cmp(toBlockNum) <= 0; i.Add(i, big.NewInt(1)) {
		transactions, err := d.chainClient.GetTransactionsByBlockNum(ctx, i)
		if err != nil {
			logc.Errorf(ctx, "GetTransaction err: %v", err)
		}
		for _, tx := range transactions {
			logc.Info(ctx, tx)
			big.NewInt(0)
			from := tx.From
			to := tx.To
			fromAddressTab, toAddressTab, err := d.GetFromAndToAddressTab(ctx, from, to)
			if err != nil {
				// todo
				continue
			}
			txType := d.DeterminTxType(fromAddressTab, toAddressTab)
			if txType == constants.TxTypeUnKnow {
				continue
			}

		}
	}
}

func (d *ChainScannerLogic) GetFromAndToAddressTab(ctx context.Context, from string, to string) (*model.AddressTab, *model.AddressTab, error) {
	fromAddressTab, err := d.addressLogic.GetByAddress(ctx, from)
	if err != nil {
		logc.Errorf(ctx, "GetByAddress err: %v, from address: %v", err, from)
		return nil, nil, err
	}
	toAddressTab, err := d.addressLogic.GetByAddress(ctx, to)
	if err != nil {
		logc.Errorf(ctx, "GetByAddress err: %v, to address: %v", err, to)
		return nil, nil, err
	}
	return fromAddressTab, toAddressTab, nil

}

func (d *ChainScannerLogic) DeterminTxType(fromAddressTab, toAddressTab *model.AddressTab) constants.TransactionType {
	txType := constants.TxTypeUnKnow
	if fromAddressTab == nil && toAddressTab == nil {
		// not need handle
		return txType
	}
	if fromAddressTab == nil && toAddressTab != nil {
		// from not in system and to in system, deposit
		txType = constants.TxTypeDeposit
	} else if fromAddressTab != nil && fromAddressTab.AddressType == constants.AddressTypeWithdraw.String() {
		// from in system and from is withdraw wallet, withdraw
		txType = constants.TxTypeWithdraw
	} else if fromAddressTab != nil && fromAddressTab.AddressType == constants.AddressTypeEOA.String() &&
		toAddressTab != nil && toAddressTab.AddressType == constants.AddressTypeCollect.String() {
		// from in system and from is eoa wallet and to is collect wallet, collection
		txType = constants.TxTypeCollection
	} else if fromAddressTab != nil &&
		toAddressTab != nil && toAddressTab.AddressType == constants.AddressTypeCold.String() {
		// from in system and from is collect wallet and to is cold wallet, hot to cold
		txType = constants.TxTypeHot2Cold
	} else if fromAddressTab != nil && fromAddressTab.AddressType == constants.AddressTypeCollect.String() &&
		toAddressTab != nil && (toAddressTab.AddressType == constants.AddressTypeWithdraw.String() || toAddressTab.AddressType == constants.AddressTypeFee.String()) {
		// from in system and from is collect wallet and to is withdraw or fee wallet, allocate
		txType = constants.TxTypeAllocate
	} else if fromAddressTab != nil && fromAddressTab.AddressType == constants.AddressTypeFee.String() &&
		toAddressTab != nil && toAddressTab.AddressType == constants.AddressTypeEOA.String() {
		// from in system and from is fee wallet and to is eoa wallet, support fee
		txType = constants.TxTypeDepositFee
	} else if fromAddressTab != nil && fromAddressTab.AddressType == constants.AddressTypeCold.String() &&
		// from in system and from is cold wallet and to in system, cold to hot
		toAddressTab != nil && (toAddressTab.AddressType == constants.AddressTypeCollect.String() || toAddressTab.AddressType == constants.AddressTypeWithdraw.String() || toAddressTab.AddressType == constants.AddressTypeFee.String()) {
		txType = constants.TxTypeCold2Hot
	} else {
		txType = constants.TxTypeAbnormal
	}
	return txType
}

func (d *ChainScannerLogic) DeterminNeedSupportFee(ctx context.Context, fromAddress string, needMinBal *big.Int) (bool, error) {
	bal, err := d.chainClient.GetBalance(ctx, fromAddress, "")
	if err != nil {
		logc.Errorf(ctx, "GetBalance err: %v", err)
		return false, err
	}

	if bal.Cmp(needMinBal) < 0 {
		return true, nil
	}
	return false, nil
}
