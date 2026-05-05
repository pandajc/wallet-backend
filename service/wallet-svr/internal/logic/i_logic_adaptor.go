package logic

import (
	"context"
	"wallet-backend/internal/constants"
	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"
)

type ILogicAdaptor interface {
	GetWalletAndTokenByAta(ctx context.Context, tx *types.Transaction) (address, tokenAddress string, err error)
}

func NewLogicAdaptor(svcCtx *svc.ServiceContext, ataLogic IATALogic) ILogicAdaptor {
	chainName := svcCtx.Config.Chain.ChainName
	switch chainName {
	case constants.ChainNameSolana:
		return NewSolanaLogicAdaptor(svcCtx, ataLogic)
	case constants.ChainNameEthereum:
		return NewETHLogicAdaptor(svcCtx, ataLogic)
	default:
		return NewETHLogicAdaptor(svcCtx, ataLogic)
	}
}

type SolanaLogicAdaptor struct {
	serviceContext *svc.ServiceContext
	ATALogic       IATALogic
}

func NewSolanaLogicAdaptor(serviceContext *svc.ServiceContext, ataLogic IATALogic) ILogicAdaptor {
	return &SolanaLogicAdaptor{
		serviceContext: serviceContext,
		ATALogic:       ataLogic,
	}
}

func (s *SolanaLogicAdaptor) GetWalletAndTokenByAta(ctx context.Context, tx *types.Transaction) (address, tokenAddress string, err error) {
	// ignore inputToken, maybe empty string because solana spl token transfer transaction does not contain token address
	ataTab, err := s.ATALogic.GetByATA(ctx, tx.To)
	if err != nil {
		return "", "", err
	}
	if ataTab == nil {
		return "", "", nil
	}
	return ataTab.Address, ataTab.TokenAddress, nil
}

type ETHLogicAdaptor struct {
	serviceContext *svc.ServiceContext
	ATALogic       IATALogic
}

func NewETHLogicAdaptor(serviceContext *svc.ServiceContext, ataLogic IATALogic) ILogicAdaptor {
	return &ETHLogicAdaptor{
		serviceContext: serviceContext,
		ATALogic:       ataLogic,
	}
}

func (s *ETHLogicAdaptor) GetWalletAndTokenByAta(ctx context.Context, tx *types.Transaction) (address, tokenAddress string, err error) {
	// eth does not have ata concept, just directly return from and token address
	return tx.From, tx.TokenAddress, nil
}
