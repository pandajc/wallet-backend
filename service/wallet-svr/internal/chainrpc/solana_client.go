package chainrpc

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math/big"
	"strings"

	"wallet-backend/service/wallet-svr/internal/svc"
	"wallet-backend/service/wallet-svr/internal/types"

	ag_binary "github.com/gagliardetto/binary"
	token_metadata "github.com/gagliardetto/metaplex-go/clients/token-metadata"
	"github.com/gagliardetto/solana-go"
	associatedtokenaccount "github.com/gagliardetto/solana-go/programs/associated-token-account"
	"github.com/gagliardetto/solana-go/programs/system"

	soltoken "github.com/gagliardetto/solana-go/programs/token"

	"github.com/gagliardetto/solana-go/rpc"
	"github.com/zeromicro/go-zero/core/logc"
)

type SolanaClient struct {
	client *rpc.Client
	svcCtx *svc.ServiceContext
}

func newSolanaClient(ctx context.Context, svcCtx *svc.ServiceContext) IChainRpcClient {
	rpcUrl := svcCtx.Config.Chain.ChainRpcUrls[0]
	client := rpc.New(rpcUrl)
	return &SolanaClient{client: client, svcCtx: svcCtx}
}

func (s *SolanaClient) GetGasLimit(ctx context.Context, token string) (uint64, error) {
	// Solana 不支持获取交易的Gas Limit，返回0
	return 0, nil
}

func (s *SolanaClient) GetBlockNum(ctx context.Context) (int64, error) {
	slot, err := s.client.GetSlot(ctx, rpc.CommitmentFinalized)
	if err != nil {
		logc.Errorf(ctx, "GetBlockNum GetSlot failed, err: %v", err)
	} else {
		logc.Infof(ctx, "GetBlockNum GetSlot %v", slot)
	}
	firstAvailableBlock, err := s.client.GetFirstAvailableBlock(ctx)
	if err != nil {
		logc.Errorf(ctx, "GetBlockNum GetFirstAvailableBlock failed, err: %v", err)
		return 0, err
	}
	logc.Infof(ctx, "GetBlockNum GetFirstAvailableBlock %v", firstAvailableBlock)
	if slot >= firstAvailableBlock {
		return int64(slot), nil
	}
	return int64(firstAvailableBlock), nil
}

func (s *SolanaClient) parseAccountMetas(ctx context.Context, msg *solana.Message, inst *solana.CompiledInstruction) (
	[]*solana.AccountMeta, error) {
	accountMetas := make([]*solana.AccountMeta, len(inst.Accounts))
	for i, accountKeysIndex := range inst.Accounts {
		accountKey := msg.AccountKeys[accountKeysIndex]
		isWritable, err := msg.IsWritable(accountKey)
		if err != nil {
			logc.Errorf(ctx, "IsWritable failed, err: %v", err)
			return nil, err
		}
		accountMetas[i] = &solana.AccountMeta{
			PublicKey:  accountKey,
			IsSigner:   msg.IsSigner(accountKey),
			IsWritable: isWritable,
		}
	}
	return accountMetas, nil
}
func (s *SolanaClient) decodeSystemInst(ctx context.Context, msg *solana.Message, inst *solana.CompiledInstruction) (
	*system.Instruction, error) {
	accountMetas, err := s.parseAccountMetas(ctx, msg, inst)
	if err != nil {
		logc.Errorf(ctx, "parseAccountMetas failed, err: %v", err)
		return nil, err
	}
	decodedInst, err := system.DecodeInstruction(accountMetas, inst.Data)
	if err != nil {
		logc.Errorf(ctx, "DecodeInstruction failed, err: %v", err)
		return nil, err
	}
	return decodedInst, nil
}

func (s *SolanaClient) decodeTokenInst(ctx context.Context, msg *solana.Message, inst *solana.CompiledInstruction) (
	*soltoken.Instruction, error) {
	accountMetas, err := s.parseAccountMetas(ctx, msg, inst)
	if err != nil {
		logc.Errorf(ctx, "parseAccountMetas failed, err: %v", err)
		return nil, err
	}
	decodedInst, err := soltoken.DecodeInstruction(accountMetas, inst.Data)
	if err != nil {
		logc.Errorf(ctx, "DecodeInstruction failed, err: %v", err)
		return nil, err
	}
	return decodedInst, nil
}

func (s *SolanaClient) GetTransactionsByBlockNum(ctx context.Context, blockNum *big.Int) ([]*types.Transaction, *types.Block, error) {
	block, err := s.client.GetBlock(ctx, uint64(blockNum.Int64()))
	if err != nil {
		logc.Errorf(ctx, "GetTransactionsByBlockNum GetBlock failed, err: %v", err)
		return nil, nil, err
	}
	logc.Infof(ctx, "GetBlock return %v", block)
	blockHash := block.Blockhash.String()
	if strings.HasPrefix(blockHash, "SURFNET") {
		blockHash = fmt.Sprintf("%s-%d", blockHash, blockNum.Int64())
	}
	parentHash := block.PreviousBlockhash.String()
	if strings.HasPrefix(parentHash, "SURFNET") {
		parentHash = fmt.Sprintf("%s-%d", parentHash, blockNum.Int64()-1)
	}
	retBlock := &types.Block{
		// solana slot, not block height
		BlockNumber: blockNum,
		BlockHash:   blockHash,
		ParentHash:  parentHash,
		Timestamp:   block.BlockTime.Time().Unix(),
	}
	var transactions []*types.Transaction
	for _, tx := range block.Transactions {
		tx, err := tx.GetTransaction()
		if err != nil {
			logc.Errorf(ctx, "GetTransaction err: %v", err)
			continue
		}
		if len(tx.Signatures) == 0 {
			continue
		}
		logc.Infof(ctx, "transaction: %v", tx)
		msg := tx.Message
		for _, inst := range msg.Instructions {
			programID := msg.AccountKeys[inst.ProgramIDIndex]
			if programID != solana.SystemProgramID && programID != solana.TokenProgramID && programID != solana.Token2022ProgramID {
				continue
			}
			logc.Infof(ctx, "inst: %v", inst)
			var (
				from    string
				to      string
				amount  *big.Int = big.NewInt(0)
				isToken          = false
			)
			if programID == solana.SystemProgramID {
				decodedInst, err := s.decodeSystemInst(ctx, &msg, &inst)
				if err != nil {
					continue
				}
				instImpl := decodedInst.Impl
				if decodedInst.TypeID != ag_binary.TypeIDFromUint32(system.Instruction_Transfer, binary.LittleEndian) {
					logc.Errorf(ctx, "TypeID %v, expect Instruction_Transfer %v", decodedInst.TypeID.Uint32(), system.Instruction_Transfer)
					continue
				}
				transferInst, ok := instImpl.(*system.Transfer)
				if !ok {
					logc.Errorf(ctx, "decodedInst is not *system.Transfer")
					continue
				}
				amount = new(big.Int).SetUint64(*transferInst.Lamports)
				accounts := transferInst.GetAccounts()
				from, to, err = s.parseFromAndToFromAccountMetas(accounts, 0, 1)
				if err != nil {
					logc.Errorf(ctx, "parseFromAndToFromAccountMetas failed, err: %v", err)
					continue
				}
			} else {
				isToken = true
				decodedInst, err := s.decodeTokenInst(ctx, &msg, &inst)
				if err != nil {
					continue
				}
				instImpl := decodedInst.Impl
				if decodedInst.TypeID == ag_binary.TypeIDFromUint32(uint32(soltoken.Instruction_Transfer), binary.LittleEndian) {
					tokenTransferInst, ok := instImpl.(*soltoken.Transfer)
					if !ok {
						logc.Errorf(ctx, "decodedInst is not *soltoken.Transfer")
						continue
					}
					amount = new(big.Int).SetUint64(*tokenTransferInst.Amount)
					from, to, err = s.parseFromAndToFromAccountMetas(tokenTransferInst.GetAccounts(), 0, 1)
					if err != nil {
						logc.Errorf(ctx, "parseFromAndToFromAccountMetas failed, err: %v", err)
						continue
					}
				} else if decodedInst.TypeID == ag_binary.TypeIDFromUint32(uint32(soltoken.Instruction_TransferChecked), binary.LittleEndian) {
					tokenTransferCheckedInst, ok := instImpl.(*soltoken.TransferChecked)

					if !ok {
						logc.Errorf(ctx, "decodedInst is not *soltoken.TransferChecked")
						continue
					}
					amount = new(big.Int).SetUint64(*tokenTransferCheckedInst.Amount)
					from, to, err = s.parseFromAndToFromAccountMetas(tokenTransferCheckedInst.GetAccounts(), 0, 2)
					if err != nil {
						logc.Errorf(ctx, "parseFromAndToFromAccountMetas failed, err: %v", err)
						continue
					}
				} else {
					logc.Infof(ctx, "typeID %v not match Instruction_Transfer %v and Instruction_TransferChecked %v",
						decodedInst.TypeID.Uint32(), soltoken.Instruction_Transfer, soltoken.Instruction_TransferChecked)
					continue

				}
			}
			transaction := &types.Transaction{
				BlockNumber: blockNum,
				BlockHash:   blockHash,
					Hash:        tx.Signatures[0].String(),
					From:        from,
				To:          to,
				Amount:      amount,
				// solana spl token instruction 此时不知道mint account的地址
				TokenAddress: "",
				IsToken:      isToken,
			}
			transactions = append(transactions, transaction)
		}
	}
	return transactions, retBlock, nil
}

func (*SolanaClient) parseFromAndToFromAccountMetas(accounts []*solana.AccountMeta, fromIdx, toIdx uint) (from, to string, err error) {
	if len(accounts) < 2 {
		return "", "", fmt.Errorf("transferInst accounts len < 2")
	}
	from = accounts[fromIdx].PublicKey.String()
	to = accounts[toIdx].PublicKey.String()
	return from, to, nil
}

func (s *SolanaClient) GetBalance(ctx context.Context, address, tokenAddress string) (*big.Int, error) {
	if tokenAddress == "" {
		// native token (SOL)
		publicKey, err := solana.PublicKeyFromBase58(address)
		if err != nil {
			logc.Errorf(ctx, "GetBalance PublicKeyFromBase58 failed, err: %v", err)
			return nil, err
		}
		balance, err := s.client.GetBalance(ctx, publicKey, rpc.CommitmentFinalized)
		if err != nil {
			logc.Errorf(ctx, "GetBalance GetBalance failed, err: %v", err)
			return nil, err
		}
		return new(big.Int).SetUint64(balance.Value), nil
	}

	// SPL Token: 通过 ATA 查询余额
	ata, err := s.FindAtaByWalletAndTokenAddress(ctx, address, tokenAddress)
	if err != nil {
		logc.Errorf(ctx, "GetBalance FindAtaByWalletAndTokenAddress failed, err: %v", err)
		return nil, err
	}
	ataPubKey, err := solana.PublicKeyFromBase58(ata)
	if err != nil {
		logc.Errorf(ctx, "GetBalance PublicKeyFromBase58 failed, err: %v", err)
		return nil, err
	}
	resp, err := s.client.GetTokenAccountBalance(ctx, ataPubKey, rpc.CommitmentFinalized)
	if err != nil {
		if errors.Is(err, rpc.ErrNotFound) {
			return big.NewInt(0), nil
		}
		logc.Errorf(ctx, "GetBalance GetTokenAccountBalance failed, err: %v", err)
		return nil, err
	}
	amount, ok := new(big.Int).SetString(resp.Value.Amount, 10)
	if !ok {
		return nil, fmt.Errorf("failed to parse token balance: %s", resp.Value.Amount)
	}
	return amount, nil
}

func (s *SolanaClient) GetFeeInfo(ctx context.Context) (*types.FeeInfo, error) {
	return nil, nil
}

func (s *SolanaClient) BuildRawTx(ctx context.Context, txParam types.TransactionDTO) (string, error) {
	recentBlockHash, err := s.client.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		logc.Errorf(ctx, "BuildRawTx GetLatestBlockhash failed, err: %v", err)
		return "", err
	}
	fromKey, err := solana.PublicKeyFromBase58(txParam.FromAddress)
	if err != nil {
		logc.Errorf(ctx, "BuildRawTx PublicKeyFromBase58 failed, fromAddress: %v, err: %v", txParam.FromAddress, err)
		return "", err
	}
	toKey, err := solana.PublicKeyFromBase58(txParam.ToAddress)
	if err != nil {
		logc.Errorf(ctx, "BuildRawTx PublicKeyFromBase58 failed, toAddress: %v, err: %v", txParam.ToAddress, err)
		return "", err
	}
	var instruction solana.Instruction
	var payer solana.PublicKey = fromKey
	var instructions []solana.Instruction
	if len(txParam.TokenAddress) > 0 {
		// 解析 token mint 地址
		mintKey, err := solana.PublicKeyFromBase58(txParam.TokenAddress)
		if err != nil {
			logc.Errorf(ctx, "BuildRawTx PublicKeyFromBase58 failed, tokenAddress: %v, err: %v", txParam.TokenAddress, err)
			return "", err
		}

		// 计算接收方 ATA 地址
		toATA, _, err := solana.FindAssociatedTokenAddress(toKey, mintKey)
		if err != nil {
			logc.Errorf(ctx, "BuildRawTx FindAssociatedTokenAddress failed, toAddress: %v, tokenAddress: %v, err: %v",
				txParam.ToAddress, txParam.TokenAddress, err)
			return "", err
		}
		// 发送方ata
		fromATA, _, err := solana.FindAssociatedTokenAddress(fromKey, mintKey)
		if err != nil {
			logc.Errorf(ctx, "BuildRawTx FindAssociatedTokenAddress failed, fromAddress: %v, tokenAddress: %v, err: %v",
				txParam.FromAddress, txParam.TokenAddress, err)
			return "", err
		}

		createATAIdempotentInst := associatedtokenaccount.NewCreateIdempotentInstruction(
			payer,
			toKey,
			mintKey,
		).Build()
		instructions = append(instructions, createATAIdempotentInst)

		transferInstr := soltoken.NewTransferInstruction(
			txParam.Amount.Uint64(),
			fromATA,
			toATA,
			payer,
			nil,
		).Build()
		instructions = append(instructions, transferInstr)

	} else {
		// native token transfer
		payer = fromKey
		instruction = system.NewTransferInstruction(
			uint64(txParam.Amount.Int64()),
			fromKey,
			toKey,
		).Build()
		instructions = append(instructions, instruction)
	}

	tx, err := solana.NewTransaction(
		instructions,
		recentBlockHash.Value.Blockhash,
		solana.TransactionPayer(payer),
	)
	if err != nil {
		logc.Errorf(ctx, "BuildRawTx NewTransaction failed, err: %v", err)
		return "", err
	}
	txStr, err := tx.ToBase64()
	if err != nil {
		logc.Errorf(ctx, "BuildRawTx ToBase64 failed, err: %v", err)
		return "", err
	}
	return txStr, nil
}

func (s *SolanaClient) BuildSignedRawTx(ctx context.Context, rawTxEncoded string, sigEncoded []string) (

	txWithSig interface{}, txHash string, err error) {
	tx, err := solana.TransactionFromBase64(rawTxEncoded)
	if err != nil {
		logc.Errorf(ctx, "BuildSignedRawTx TransactionFromBase64 failed, err: %v", err)
		return "", "", err
	}
	signature, err := solana.SignatureFromBase58(sigEncoded[0])
	if err != nil {
		logc.Errorf(ctx, "BuildSignedRawTx SignatureFromBase58 failed, err: %v", err)
		return "", "", err
	}
	tx.Signatures = []solana.Signature{signature}
	txWithSig, err = tx.ToBase64()
	if err != nil {
		logc.Errorf(ctx, "BuildSignedRawTx ToBase64 failed, err: %v", err)
		return "", "", err
	}
	return txWithSig, signature.String(), nil
}

func (s *SolanaClient) SendTransaction(ctx context.Context, rawTxWithSigEncoded string, sigs []string) (string, error) {
	tx, err := solana.TransactionFromBase64(rawTxWithSigEncoded)
	if err != nil {
		logc.Errorf(ctx, "SendTransaction TransactionFromBase64 failed, err: %v", err)
		return "", err
	}
	sig, err := s.client.SendTransaction(ctx, tx)
	if err != nil {
		logc.Errorf(ctx, "SendTransaction SendTransaction failed, err: %v", err)
		return "", err
	}
	logc.Infof(ctx, "SendTransaction finished, sig: %v", sig)
	return sig.String(), nil
}

func (s *SolanaClient) GetTransactionReceipt(ctx context.Context, sig string) (*types.TransactionConfirmed, error) {
	signature, err := solana.SignatureFromBase58(sig)
	if err != nil {
		return nil, fmt.Errorf("failed to parse signature %v: %v", sig, err)
	}
	statuses, err := s.client.GetSignatureStatuses(ctx, false, signature)
	if err != nil {
		return nil, fmt.Errorf("failed to get signature %v statuses: %v", sig, err)
	}

	if statuses == nil || len(statuses.Value) == 0 {
		return nil, fmt.Errorf("signature %v statuses is nil", sig)
	}
	logc.Infof(ctx, "GetSignatureStatuses signature %v statuses: %v", sig, statuses.Value)
	var retStatus uint
	status := statuses.Value[0]
	if status.Err != nil {
		logc.Infof(ctx, "signature %v statuses err: %v", sig, status.Err)
		retStatus = 0
	} else {
		switch status.ConfirmationStatus {
		case rpc.ConfirmationStatusConfirmed, rpc.ConfirmationStatusFinalized:
			retStatus = 1
		default:
			retStatus = 0
		}
	}
	tx, err := s.client.GetTransaction(ctx, signature, &rpc.GetTransactionOpts{
		Commitment: rpc.CommitmentFinalized,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to get transaction %v: %v", sig, err)
	}
	var failedMsg string
	if tx.Meta.Err != nil {
		retStatus = 0
		if metaErr, ok := tx.Meta.Err.(error); ok {
			failedMsg = metaErr.Error()
		} else if metaErr, ok := tx.Meta.Err.(string); ok {
			failedMsg = metaErr
		}

	} else {
		retStatus = 1
	}
	return &types.TransactionConfirmed{
		Status:      retStatus,
		GasFee:      big.NewInt(int64(tx.Meta.Fee)),
		FailedMsg:   failedMsg,
		Hash:        sig,
		BlockNumber: big.NewInt(int64(tx.Slot)),
	}, nil
}

func (s *SolanaClient) EncodePublicKeyToAddress(ctx context.Context, publicKey string) (string, error) {
	// 已经是base58编码，直接返回
	return publicKey, nil
}

// 不支持token2022 metadata
func (s *SolanaClient) GetTokenInfo(ctx context.Context, tokenAddress string) (*types.TokenInfo, error) {
	if len(tokenAddress) == 0 {
		return &types.TokenInfo{
			Decimals: 9,
			Name:     "Solana",
			Symbol:   "SOL",
		}, nil
	}
	mintAccountKey, err := solana.PublicKeyFromBase58(tokenAddress)
	if err != nil {
		logc.Errorf(ctx, "GetTokenInfo PublicKeyFromBase58 failed, err: %v", err)
		return nil, err
	}
	resp, err := s.client.GetAccountInfoWithOpts(
		ctx,
		mintAccountKey,
		&rpc.GetAccountInfoOpts{
			Encoding:   solana.EncodingBase64Zstd,
			Commitment: rpc.CommitmentFinalized,
		},
	)
	if err != nil {
		if errors.Is(err, rpc.ErrNotFound) {
			return nil, nil
		}
		logc.Errorf(ctx, "GetTokenInfo GetAccountInfoWithOpts failed, err: %v", err)
		return nil, err
	}

	var mint soltoken.Mint
	err = ag_binary.NewBorshDecoder(resp.GetBinary()).Decode(&mint)
	if err != nil {
		logc.Errorf(ctx, "GetTokenInfo NewBorshDecoder Decode failed, err: %v", err)
		return nil, err
	}
	tokenInfo := &types.TokenInfo{
		Decimals: mint.Decimals,
	}
	metadata, err := s.GetTokenMintMetadata(ctx, mintAccountKey)
	if err != nil {
		logc.Errorf(ctx, "GetTokenInfo call GetTokenMintMetadata failed, err: %v", err)
		return nil, err
	}
	if metadata != nil {
		tokenInfo.Name = metadata.Data.Name
		tokenInfo.Symbol = metadata.Data.Symbol
	} else {
		tokenInfo.Name = "tokenName_" + tokenAddress
		tokenInfo.Symbol = "tokenSymbol_" + tokenAddress
	}
	return tokenInfo, nil
}

func (s *SolanaClient) GetTokenMintMetadata(ctx context.Context, mintAccountKey solana.PublicKey) (*token_metadata.Metadata, error) {
	metadataPDA, err := s.GetMetadataPDA(mintAccountKey)
	if err != nil {
		logc.Errorf(ctx, "GetTokenMintMetadata call GetMetadataPDA failed, err: %v", err)
		return nil, err
	}
	res, err := s.client.GetAccountInfoWithOpts(ctx, metadataPDA, &rpc.GetAccountInfoOpts{Commitment: rpc.CommitmentFinalized})
	if err != nil {
		if errors.Is(err, rpc.ErrNotFound) {
			logc.Infof(ctx, "GetTokenMintMetadata token metadata is nil, tokenAddress: %v, metadataPDA: %v", mintAccountKey.String(), metadataPDA.String())
			return nil, nil
		}
		logc.Errorf(ctx, "GetTokenMintMetadata call GetAccountInfoWithOpts err:%v", err)
		return nil, err
	}

	var data token_metadata.Metadata
	err = ag_binary.NewBorshDecoder(res.Value.Data.GetBinary()).Decode(&data)
	if err != nil {
		logc.Errorf(ctx, "GetTokenMintMetadata call NewBorshDecoder Decode failed, err: %v", err)
		return nil, err
	}
	return &data, nil

}

func (s *SolanaClient) GetMetadataPDA(mint solana.PublicKey) (solana.PublicKey, error) {
	addr, _, err := solana.FindProgramAddress(
		[][]byte{
			[]byte("metadata"),
			token_metadata.ProgramID.Bytes(),
			mint.Bytes(),
		},
		token_metadata.ProgramID,
	)
	return addr, err
}

func (s *SolanaClient) GetAccountNextNonce(ctx context.Context, address string) (uint64, error) {
	return 0, nil
}

func (s *SolanaClient) FindAtaByWalletAndTokenAddress(ctx context.Context, account, tokenAddress string) (string, error) {
	if tokenAddress == "" {
		return account, nil
	}
	accountKey, err := solana.PublicKeyFromBase58(account)
	if err != nil {
		logc.Errorf(ctx, "ConvertAccountAddressWithToken PublicKeyFromBase58  failed, account: %v, err: %v", account, err)
		return "", err
	}
	mintKey, err := solana.PublicKeyFromBase58(tokenAddress)
	if err != nil {
		logc.Errorf(ctx, "ConvertAccountAddressWithToken PublicKeyFromBase58  failed, tokenAddress: %v, err: %v", tokenAddress, err)
		return "", err
	}
	ataKey, _, err := solana.FindAssociatedTokenAddress(accountKey, mintKey)
	if err != nil {
		logc.Errorf(ctx, "ConvertAccountAddressWithToken FindAssociatedTokenAddress err: %v", err)
		return "", err
	}
	return ataKey.String(), nil

}
