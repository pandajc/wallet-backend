package logic

import (
	"context"
	"errors"

	"time"
	"wallet-backend/internal/constants"
	"wallet-backend/internal/errs"
	"wallet-backend/service/wallet-svr/dao/model"
	"wallet-backend/service/wallet-svr/dao/query"
	"wallet-backend/service/wallet-svr/internal/chainrpc"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/pb/walletsvr"

	"github.com/shopspring/decimal"
	"github.com/zeromicro/go-zero/core/logc"
	"gorm.io/gorm"
)

type IWalletServiceLogic interface {
	ApplyAccounts(ctx context.Context, count uint32, addressType string) (accounts []*walletsvr.ApplyAccountsResp_Account, err error)
	InsertWalletsAtaByTokenAddress(ctx context.Context, addresses []string, tokenAddress string, db *gorm.DB) (*walletsvr.InitATAResp, error)
	InsertWalletsAllTokenATA(ctx context.Context, addresses []string, db *gorm.DB) error
	InsertInternalWalletsAllTokenATA(ctx context.Context, db *gorm.DB) error
	AddToken(ctx context.Context, req *walletsvr.AddTokenReq) error
	InsertInternalWalletsAtaByTokenAddress(ctx context.Context, tokenAddress string, db *gorm.DB) error
	InitATA(ctx context.Context, owners []string, tokenAddress string) (*walletsvr.InitATAResp, error)
}

type WalletServiceLogic struct {
	svcCtx         *svc.ServiceContext
	chainRpcClient chainrpc.IChainRpcClient
	sigRPCClient   chainrpc.ISigRPCClient
	addressLogic   IAddressLogic
	balanceLogic   IBalanceLogic
	ataLogic       IATALogic
	tokenLogic     ITokenLogic
	bloomFilterMgr IBloomFilterMgr
}

func NewWalletServiceLogic(svcCtx *svc.ServiceContext, chainRpcClient chainrpc.IChainRpcClient, sigRPCClient chainrpc.ISigRPCClient,
	addressLogic IAddressLogic, balanceLogic IBalanceLogic, ataLogic IATALogic, tokenLogic ITokenLogic, bloomFilterMgr IBloomFilterMgr) IWalletServiceLogic {
	return &WalletServiceLogic{
		svcCtx:         svcCtx,
		chainRpcClient: chainRpcClient,
		sigRPCClient:   sigRPCClient,
		addressLogic:   addressLogic,
		balanceLogic:   balanceLogic,
		ataLogic:       ataLogic,
		tokenLogic:     tokenLogic,
		bloomFilterMgr: bloomFilterMgr,
	}
}

func (l *WalletServiceLogic) ApplyAccounts(ctx context.Context, count uint32, addressType string) (accounts []*walletsvr.ApplyAccountsResp_Account, err error) {
	if len(addressType) == 0 {
		addressType = constants.AddressTypeEOA.String()
	} else {
		addrTye, err := constants.ParseAddressType(addressType)
		if err != nil {
			logc.Errorf(ctx, "ApplyAccounts call ParseAddressType err: %v", err)
			return nil, errs.NewParamErr("invalid address type: " + addressType)
		}
		addressType = addrTye.String()
	}
	needsInitAta := addressType != constants.AddressTypeEOA.String() && l.svcCtx.Config.Chain.ChainName == constants.ChainNameSolana

	total := int(count)
	alg := constants.GetSigAlgByChain(l.svcCtx.Config.Chain.ChainName)
	pubKeys, err := l.sigRPCClient.GenerateKeyPairs(ctx, total, alg)
	if err != nil {
		logc.Errorf(ctx, "ApplyAccounts call GenerateKeyPairs err: %v", err)
		return nil, err
	}
	var addressTabs []*model.AddressTab
	var balanceTabs []*model.BalanceTab
	var addresses []string

	for _, pubKey := range pubKeys {
		addr, err := l.chainRpcClient.EncodePublicKeyToAddress(ctx, pubKey)
		if err != nil {
			logc.Errorf(ctx, "ApplyAccounts call EncodePublicKeyToAddress err: %v", err)
			return nil, err
		}
		accounts = append(accounts, &walletsvr.ApplyAccountsResp_Account{
			Address: addr,
			PubKey:  pubKey,
		})
		addresses = append(addresses, addr)
		addressTabs = append(addressTabs, &model.AddressTab{
			AddressType: addressType,
			Address:     addr,
			PublicKey:   pubKey,
			CreateTime:  time.Now(),
		})
		balanceTabs = append(balanceTabs, &model.BalanceTab{
			Address:      addr,
			TokenAddress: "",
			AddressType:  addressType,
			Balance:      decimal.NewFromInt(0),
			LockBalance:  decimal.NewFromInt(0),
			CreateTime:   time.Now(),
			UpdateTime:   nil,
		})
	}
	dbBatchSize := total
	err = l.svcCtx.DB.Transaction(func(txDB *gorm.DB) error {
		if err := l.addressLogic.BatchCreate(ctx, addressTabs, dbBatchSize, txDB); err != nil {
			logc.Errorf(ctx, "ApplyAccounts call AddressLogic.BatchCreate err: %v", err)
			return err
		}
		if err := l.balanceLogic.BatchCreate(ctx, balanceTabs, dbBatchSize, txDB); err != nil {
			logc.Errorf(ctx, "ApplyAccounts call BalanceLogic.BatchCreate err: %v", err)
			return err
		}
		if needsInitAta {
			if err := l.InsertWalletsAllTokenATA(ctx, addresses, txDB); err != nil {
				logc.Errorf(ctx, "ApplyAccounts call InsertWalletsAllTokenATA err: %v", err)
				return err
			}
		}
		return nil
	})

	if err != nil {
		logc.Errorf(ctx, "ApplyAccounts call db tx err: %v", err)
		return nil, err
	}
	return accounts, err
}

func (l *WalletServiceLogic) InsertInternalWalletsAllTokenATA(ctx context.Context, db *gorm.DB) error {
	addressTabs, err := l.addressLogic.ListByAddressTypes(ctx, []constants.AddressType{constants.AddressTypeCollect,
		constants.AddressTypeWithdraw, constants.AddressTypeFee, constants.AddressTypeCold}, 0, 1000)
	if err != nil {
		logc.Errorf(ctx, "ListByAddressTypes err: %v", err)
		return err
	}
	var addresses []string
	for _, addr := range addressTabs {
		addresses = append(addresses, addr.Address)
	}
	if err := l.InsertWalletsAllTokenATA(ctx, addresses, db); err != nil {
		logc.Errorf(ctx, "InsertWalletsAllTokenATA err: %v", err)
		return err
	}
	return nil
}

func (l *WalletServiceLogic) InsertWalletsAllTokenATA(ctx context.Context, addresses []string, db *gorm.DB) error {
	if err := l.checkAddressCount(addresses); err != nil {
		return err
	}
	at := query.AddressTab
	if db != nil {
		at = &query.Use(db).AddressTab
	}
	addressTabs, err := at.WithContext(ctx).Where(at.Address.In(addresses...)).Find()
	if err != nil {
		logc.Errorf(ctx, "InsertWalletsAllTokenATA Find addressTabs err: %v", err)
		return err
	}
	tokenTabs, err := l.tokenLogic.ListAllToken(ctx)
	if err != nil {
		logc.Errorf(ctx, "ListAllToken err: %v", err)
		return err
	}
	addressMap := make(map[string]bool)
	for _, addr := range addressTabs {
		addressMap[addr.Address] = true
	}
	var ataTabs []*model.AtaTab
	for _, addr := range addresses {
		if !addressMap[addr] {
			return errs.NewParamErr("address not exists " + addr)
		}
		for _, t := range tokenTabs {
			ata, err := l.chainRpcClient.FindAtaByWalletAndTokenAddress(ctx, addr, t.TokenAddress)
			if err != nil {
				logc.Errorf(ctx, "FindAtaByWalletAndTokenAddress err: %v, tokenAddress: %s, address: %s", err, t.TokenAddress, addr)
				return err
			}
			ataTabs = append(ataTabs, &model.AtaTab{
				Ata:          ata,
				TokenAddress: t.TokenAddress,
				Address:      addr,
			})
		}
	}
	if l.svcCtx.Config.Business.UseBloomFilter {
		for _, ataTab := range ataTabs {
			l.bloomFilterMgr.Add(ctx, ataTab.Ata)
		}
	}
	return l.ataLogic.BatchCreate(ctx, ataTabs, 1000, db)
}

func (l *WalletServiceLogic) checkAddressCount(addresses []string) error {
	if len(addresses) == 0 {
		return errs.NewParamErr("addresses is empty")
	}
	if len(addresses) > 1000 {
		return errs.NewParamErr("addresses count must be less than 1000")
	}
	return nil
}

func (l *WalletServiceLogic) InsertInternalWalletsAtaByTokenAddress(ctx context.Context, tokenAddress string, db *gorm.DB) error {
	addressTabs, err := l.addressLogic.ListByAddressTypes(ctx, []constants.AddressType{constants.AddressTypeCollect,
		constants.AddressTypeWithdraw, constants.AddressTypeFee, constants.AddressTypeCold}, 0, 1000)
	if err != nil {
		logc.Errorf(ctx, "InsertInternalWalletsAtaByTokenAddress call ListByAddressTypes err: %v", err)
		return err
	}
	var addresses []string
	for _, addr := range addressTabs {
		addresses = append(addresses, addr.Address)
	}
	if _, err := l.InsertWalletsAtaByTokenAddress(ctx, addresses, tokenAddress, db); err != nil {
		logc.Errorf(ctx, "InsertInternalWalletsAtaByTokenAddress call InsertWalletsAtaByTokenAddress err: %v", err)
		return err
	}
	return nil
}

func (l *WalletServiceLogic) InsertWalletsAtaByTokenAddress(ctx context.Context, addresses []string,
	tokenAddress string, db *gorm.DB) (*walletsvr.InitATAResp, error) {
	if err := l.checkAddressCount(addresses); err != nil {
		return nil, err
	}
	if len(tokenAddress) == 0 {
		return nil, errs.NewParamErr("tokenAddress is empty")
	}
	tt := query.TokenTab
	if db != nil {
		tt = &query.Use(db).TokenTab
	}
	_, err := tt.WithContext(ctx).Where(query.TokenTab.TokenAddress.Eq(tokenAddress)).First()
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errs.NewParamErr("invalid token address " + tokenAddress)
		}
		logc.Errorf(ctx, "InsertWalletsAtaByTokenAddress Find err: %v", err)
		return nil, err
	}
	at := query.AddressTab
	if db != nil {
		at = &query.Use(db).AddressTab
	}
	addressTabs, err := at.WithContext(ctx).Where(at.Address.In(addresses...)).Find()
	if err != nil {
		logc.Errorf(ctx, "InsertWalletsAtaByTokenAddress Find addressTabs err: %v", err)
		return nil, err
	}

	addressMap := make(map[string]bool)
	for _, addr := range addressTabs {
		addressMap[addr.Address] = true
	}
	var ataTabs []*model.AtaTab
	var tokenAccounts []*walletsvr.InitATAResp_TokenAccount
	for _, addr := range addresses {
		if !addressMap[addr] {
			return nil, errs.NewParamErr("address not exists " + addr)
		}
		ata, err := l.chainRpcClient.FindAtaByWalletAndTokenAddress(ctx, addr, tokenAddress)
		if err != nil {
			logc.Errorf(ctx, "FindAtaByWalletAndTokenAddress err: %v, tokenAddress: %s, address: %s", err, tokenAddress, addr)
			return nil, err
		}
		ataTabs = append(ataTabs, &model.AtaTab{
			Ata:          ata,
			TokenAddress: tokenAddress,
			Address:      addr,
		})
		tokenAccounts = append(tokenAccounts, &walletsvr.InitATAResp_TokenAccount{
			Owner: addr,
			Ata:   ata,
		})
	}
	if l.svcCtx.Config.Business.UseBloomFilter {
		for _, ataTab := range ataTabs {
			l.bloomFilterMgr.Add(ctx, ataTab.Ata)
		}
	}

	if err = l.ataLogic.BatchCreate(ctx, ataTabs, 1000, db); err != nil {
		return nil, err
	}
	return &walletsvr.InitATAResp{
		TokenAddress:  tokenAddress,
		TokenAccounts: tokenAccounts,
	}, nil
}

func (l *WalletServiceLogic) InitATA(ctx context.Context, owners []string, tokenAddress string) (*walletsvr.InitATAResp, error) {
	if err := l.checkAddressCount(owners); err != nil {
		return nil, err
	}
	if len(tokenAddress) == 0 {
		return nil, errs.NewParamErr("tokenAddress is empty")
	}

	existingAtas, err := query.AtaTab.WithContext(ctx).
		Where(query.AtaTab.Address.In(owners...)).
		Where(query.AtaTab.TokenAddress.Eq(tokenAddress)).
		Find()
	if err != nil {
		logc.Errorf(ctx, "InitATA query existing atas err: %v", err)
		return nil, err
	}

	existMap := make(map[string]string, len(existingAtas))
	for _, ata := range existingAtas {
		existMap[ata.Address] = ata.Ata
	}

	var newOwners []string
	for _, owner := range owners {
		if _, ok := existMap[owner]; !ok {
			newOwners = append(newOwners, owner)
		}
	}

	var allAccounts []*walletsvr.InitATAResp_TokenAccount
	for _, ata := range existingAtas {
		allAccounts = append(allAccounts, &walletsvr.InitATAResp_TokenAccount{
			Owner: ata.Address,
			Ata:   ata.Ata,
			IsNew: false,
		})
	}

	if len(newOwners) > 0 {
		resp, err := l.InsertWalletsAtaByTokenAddress(ctx, newOwners, tokenAddress, nil)
		if err != nil {
			return nil, err
		}
		for _, acc := range resp.TokenAccounts {
			acc.IsNew = true
			allAccounts = append(allAccounts, acc)
		}
	}

	return &walletsvr.InitATAResp{
		TokenAddress:  tokenAddress,
		TokenAccounts: allAccounts,
	}, nil
}

func (l *WalletServiceLogic) AddToken(ctx context.Context, req *walletsvr.AddTokenReq) error {

	return l.svcCtx.DB.Transaction(func(txDB *gorm.DB) error {
		if err := l.tokenLogic.AddToken(ctx, req.GetTokenAddress(), req.GetCollectThreshold(), txDB); err != nil {
			logc.Errorf(ctx, "AddToken err: %v", err)
			return err
		}
		if l.svcCtx.Config.Chain.ChainName == constants.ChainNameSolana {
			if err := l.InsertInternalWalletsAtaByTokenAddress(ctx, req.GetTokenAddress(), txDB); err != nil {
				logc.Errorf(ctx, "InsertInternalWalletsAtaByTokenAddress err: %v", err)
				return err
			}
		}
		return nil
	})
}
