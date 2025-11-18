package chainrpc

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"math/big"

	"wallet-backend/service/wallet-svr/internal/types"

	"github.com/gagliardetto/solana-go"
	"github.com/gagliardetto/solana-go/programs/system"
	"github.com/gagliardetto/solana-go/rpc"
	"github.com/mr-tron/base58"
	"github.com/zeromicro/go-zero/core/logc"
)

// SolanaClient represents a Solana RPC client that implements IChainRpcClient interface
type SolanaClient struct {
	client *rpc.Client
}

// NewSolanaClient creates a new Solana RPC client
func NewSolanaClient(ctx context.Context, rpcUrl string) IChainRpcClient {
	client := rpc.New(rpcUrl)
	return &SolanaClient{client: client}
}

// GetGasLimit implements IChainRpcClient.
func (s *SolanaClient) GetGasLimit(ctx context.Context, token string) (uint64, error) {
	// Solana 不支持获取交易的Gas Limit，返回0
	return 0, nil
}

// GetBlockNum implements IChainRpcClient.
func (s *SolanaClient) GetBlockNum(ctx context.Context) (uint64, error) {
	// 获取最新的区块信息
	slot, err := s.client.GetSlot(ctx, rpc.CommitmentFinalized)
	if err != nil {
		logc.Errorf(ctx, "GetBlockNum GetSlot failed, err: %v", err)
		return 0, err
	}
	return uint64(slot), nil
}

// GetTransactionsByBlockNum implements IChainRpcClient.
func (s *SolanaClient) GetTransactionsByBlockNum(ctx context.Context, blockNum *big.Int) ([]*types.Transaction, *types.Block, error) {

	// 使用区块号获取区块信息
	block, err := s.client.GetBlock(ctx, uint64(blockNum.Int64()))
	if err != nil {
		logc.Errorf(ctx, "GetTransactionsByBlockNum GetBlock failed, err: %v", err)
		return nil, nil, err
	}
	retBlock := &types.Block{
		BlockNumber: big.NewInt(int64(*block.BlockHeight)),
		BlockHash:   block.Blockhash.String(),
		ParentHash:  block.PreviousBlockhash.String(),
		Timestamp:   block.BlockTime.Time().Unix(),
	}

	var transactions []*types.Transaction
	// 遍历区块中的交易
	for _, tx := range block.Transactions {
		// 跳过没有签名的交易
		tx, err := tx.GetTransaction()
		if err != nil {
			logc.Errorf(ctx, "GetTransaction err: %v", err)
			continue
		}
		if len(tx.Signatures) == 0 {
			continue
		}

		// 解析交易中的账户信息
		var from, to string
		var amount *big.Int = big.NewInt(0)
		isToken := false

		// 遍历交易指令，查找转账指令
		for _, inst := range tx.Message.Instructions {
			programID := tx.Message.AccountKeys[inst.ProgramIDIndex]

			// 检查是否为系统程序的转账指令
			if programID == solana.SystemProgramID {
				// 解析转账指令数据
				if len(inst.Data) >= 9 {
					// 提取转账金额 (最后8字节)
					amountBytes := inst.Data[len(inst.Data)-8:]
					amount = new(big.Int).SetUint64(binary.LittleEndian.Uint64(amountBytes))

					// 提取发送方和接收方账户索引
					if len(inst.Accounts) >= 2 {
						fromIndex := inst.Accounts[0]
						toIndex := inst.Accounts[1]

						// 确保索引在有效范围内
						if int(fromIndex) < len(tx.Message.AccountKeys) && int(toIndex) < len(tx.Message.AccountKeys) {
							from = tx.Message.AccountKeys[fromIndex].String()
							to = tx.Message.AccountKeys[toIndex].String()
						}
					}
				}
			} else if programID == solana.TokenProgramID {
				// 处理SPLtoken转账
				isToken = true
				// 解析SPLtoken转账指令数据
				if len(inst.Data) >= 1 {
					// SPLtoken转账指令的第一个字节是instruction index
					instructionIndex := inst.Data[0]

					// 0x3 是Transfer指令的索引
					if instructionIndex == 0x3 && len(inst.Data) >= 9 {
						// 提取转账金额 (第2-9字节)
						amountBytes := inst.Data[1:9]
						amount = new(big.Int).SetUint64(binary.LittleEndian.Uint64(amountBytes))

						// 提取发送方和接收方账户索引
						if len(inst.Accounts) >= 2 {
							fromIndex := inst.Accounts[0]
							toIndex := inst.Accounts[1]

							// 确保索引在有效范围内
							if int(fromIndex) < len(tx.Message.AccountKeys) && int(toIndex) < len(tx.Message.AccountKeys) {
								from = tx.Message.AccountKeys[fromIndex].String()
								to = tx.Message.AccountKeys[toIndex].String()
							}
						}
					}
				}
			}
		}

		// 如果没有找到有效的转账信息，则跳过此交易
		if from == "" || to == "" {
			continue
		}

		// 将Solana交易转换为统一的Transaction类型
		transaction := &types.Transaction{
			BlockNumber:  blockNum,
			BlockHash:    block.Blockhash.String(),
			Hash:         tx.Signatures[0].String(),
			From:         from,
			To:           to,
			Amount:       amount,
			TokenAddress: "",
			IsToken:      isToken,
		}
		transactions = append(transactions, transaction)
	}

	return transactions, retBlock, nil

}

// GetBalance implements IChainRpcClient.
func (s *SolanaClient) GetBalance(ctx context.Context, address, tokenAddress string) (*big.Int, error) {
	// 解析地址
	publicKey, err := solana.PublicKeyFromBase58(address)
	if err != nil {
		logc.Errorf(ctx, "GetBalance PublicKeyFromBase58 failed, err: %v", err)
		return nil, err
	}

	// 获取账户余额
	balance, err := s.client.GetBalance(ctx, publicKey, rpc.CommitmentFinalized)
	if err != nil {
		logc.Errorf(ctx, "GetBalance GetBalance failed, err: %v", err)
		return nil, err
	}

	// 1 SOL = 10^9 lamports
	return new(big.Int).SetUint64(balance.Value), nil
}

// GetFeeInfo implements IChainRpcClient.
func (s *SolanaClient) GetFeeInfo(ctx context.Context) (*types.FeeInfo, error) {
	// Solana不使用gas price概念
	return nil, nil
}

// BuildRawTx implements IChainRpcClient.
func (s *SolanaClient) BuildRawTx(ctx context.Context, txParam types.TransactionDTO) (string, error) {
	// 获取最新的区块哈希
	recentBlockHash, err := s.client.GetLatestBlockhash(ctx, rpc.CommitmentFinalized)
	if err != nil {
		return "", err
	}

	// 解析发送方和接收方地址
	fromKey, err := solana.PublicKeyFromBase58(txParam.FromAddress)
	if err != nil {
		return "", err
	}

	toKey, err := solana.PublicKeyFromBase58(txParam.ToAddress)
	if err != nil {
		return "", err
	}

	// 创建转账指令
	instruction := system.NewTransferInstruction(
		uint64(txParam.Amount.Int64()),
		fromKey,
		toKey,
	).Build()

	// 构建交易
	tx, err := solana.NewTransaction(
		[]solana.Instruction{instruction},
		recentBlockHash.Value.Blockhash,
		solana.TransactionPayer(fromKey),
		// 注意：这里没有签名者，因为我们只是构建原始交易
		// 实际签名将在BuildSignedRawTx中完成
	)
	if err != nil {
		logc.Errorf(ctx, "BuildRawTx NewTransaction failed, err: %v", err)
		return "", err
	}
	// 将交易序列化为十六进制字符串
	txBytes, err := tx.MarshalBinary()
	if err != nil {
		logc.Errorf(ctx, "BuildRawTx MarshalBinary failed, err: %v", err)
		return "", err
	}
	return base64.StdEncoding.EncodeToString(txBytes), nil
}

// BuildSignedRawTx implements IChainRpcClient.
func (s *SolanaClient) BuildSignedRawTx(ctx context.Context, rawTxEncoded string, sigEncoded string) (txWithSig string, txHash string, err error) {

	tx, err := solana.TransactionFromBase64(rawTxEncoded)
	if err != nil {
		logc.Errorf(ctx, "BuildSignedRawTx TransactionFromBase64 failed, err: %v", err)
		return "", "", err
	}
	signature, err := solana.SignatureFromBase58(sigEncoded)
	if err != nil {
		logc.Errorf(ctx, "BuildSignedRawTx SignatureFromBase58 failed, err: %v", err)
		return "", "", err
	}
	// 将签名添加到交易中
	tx.Signatures = []solana.Signature{signature}
	// 重新序列化已签名的交易
	signedTxBytes, err := tx.MarshalBinary()
	if err != nil {
		logc.Errorf(ctx, "BuildSignedRawTx MarshalBinary failed, err: %v", err)
		return "", "", err
	}
	txWithSigB64 := base64.StdEncoding.EncodeToString(signedTxBytes)
	base58Hash := base58.Encode(signature[:])
	return txWithSigB64, base58Hash, nil
}

// SendTransaction implements IChainRpcClient.
func (s *SolanaClient) SendTransaction(ctx context.Context, rawTxWithSigEncoded string) (string, error) {
	// 解码已签名的交易
	tx, err := solana.TransactionFromBase64(rawTxWithSigEncoded)
	if err != nil {
		logc.Errorf(ctx, "SendTransaction TransactionFromBase64 failed, err: %v", err)
		return "", err
	}
	// 发送交易
	sig, err := s.client.SendTransaction(ctx, tx)
	if err != nil {
		logc.Errorf(ctx, "SendTransaction SendTransaction failed, err: %v", err)
		return "", err
	}
	return sig.String(), nil
}

// GetTransactionReceipt implements IChainRpcClient.
func (s *SolanaClient) GetTransactionReceipt(ctx context.Context, hash string) (*types.TransactionConfirmed, error) {
	// 在Solana中，交易确认信息可以通过GetSignatureStatuses获取
	// 解析交易签名
	signature, err := solana.SignatureFromBase58(hash)
	if err != nil {
		return nil, fmt.Errorf("failed to parse signature: %w", err)
	}

	// 获取交易状态
	statuses, err := s.client.GetSignatureStatuses(ctx, false, signature)
	if err != nil {
		return nil, fmt.Errorf("failed to get signature statuses: %w", err)

	}

	// 检查返回结果是否有效
	if statuses == nil || statuses.Value == nil {
		return nil, fmt.Errorf("invalid signature status response")
	}
	var txStatus uint
	// 更新交易状态
	if len(statuses.Value) > 0 && statuses.Value[0] != nil {
		status := statuses.Value[0]
		if status.ConfirmationStatus != "" {
			// 根据确认状态设置交易状态
			switch status.ConfirmationStatus {
			// todo ? 确认状态是否包含已确认和已最终确定
			case rpc.ConfirmationStatusConfirmed, rpc.ConfirmationStatusFinalized:
				// 交易已确认或已最终确定
				txStatus = 1
			default:
				// 交易未确认
				txStatus = 0
			}
		} else if status.Err == nil {
			// 兼容旧版本，如果没有确认状态但没有错误，则认为交易成功
			txStatus = 1
		} else {
			// 交易失败
			txStatus = 0
			// 记录具体的错误信息用于调试
			fmt.Printf("Transaction failed: %v\n", status.Err)
		}
	} else {
		// 交易状态未知
		return nil, fmt.Errorf("transaction status not found")
	}

	return &types.TransactionConfirmed{
		Status: txStatus,
	}, nil
}

// EncodePublicKeyToAddress implements IChainRpcClient.
func (s *SolanaClient) EncodePublicKeyToAddress(ctx context.Context, publicKey string) (string, error) {
	return base58.Encode([]byte(publicKey)), nil
}

// GetTokenName implements IChainRpcClient.
func (s *SolanaClient) GetTokenName(ctx context.Context, tokenAddress string) (string, error) {
	// if tokenAddress == "" {
	// 	return "SOL", nil
	// }

	// // 解析token元数据账户地址
	// mintKey, err := solana.PublicKeyFromBase58(tokenAddress)
	// if err != nil {
	// 	logc.Errorf(ctx, "GetTokenName PublicKeyFromBase58 failed, err: %v", err)
	// 	return "", err
	// }

	// // 查询token元数据账户
	// metadataAccount, err := solana.FindTokenMetadataAddress(mintKey)
	// if err != nil {
	// 	logc.Errorf(ctx, "FindTokenMetadataAddress failed, err: %v", err)
	// 	return "", err
	// }

	// // 获取账户数据
	// accountInfo, err := s.client.GetAccountInfo(ctx, metadataAccount)
	// if err != nil {
	// 	logc.Errorf(ctx, "GetAccountInfo failed, err: %v", err)
	// 	return "", err
	// }

	// // 解析元数据中的token名称（偏移量=44，长度=32）
	// if len(accountInfo.Value.Data.GetBinary()) >= 76 {
	// 	nameBytes := accountInfo.Value.Data.GetBinary()[44:76]
	// 	return string(bytes.TrimRight(nameBytes, "\x00")), nil
	// }
	// return "", fmt.Errorf("invalid metadata format")
	return "UNKNOWN", nil
}

// GetTokenSymbol implements IChainRpcClient.
func (s *SolanaClient) GetTokenSymbol(ctx context.Context, tokenAddress string) (string, error) {
	// if tokenAddress == "" {
	// 	return "SOL", nil
	// }

	// // 解析token元数据账户地址
	// mintKey, err := solana.PublicKeyFromBase58(tokenAddress)
	// if err != nil {
	// 	logc.Errorf(ctx, "GetTokenSymbol PublicKeyFromBase58 failed, err: %v", err)
	// 	return "", err
	// }

	// // 查询token元数据账户
	// metadataAccount, err := solana.FindTokenMetadataAddress(mintKey)
	// if err != nil {
	// 	logc.Errorf(ctx, "FindTokenMetadataAddress failed, err: %v", err)
	// 	return "", err
	// }

	// // 获取账户数据
	// accountInfo, err := s.client.GetAccountInfo(ctx, metadataAccount)
	// if err != nil {
	// 	logc.Errorf(ctx, "GetAccountInfo failed, err: %v", err)
	// 	return "", err
	// }

	// // 解析元数据中的token符号（偏移量=12，长度=8）
	// if len(accountInfo.Value.Data.GetBinary()) >= 20 {
	// 	symbolBytes := accountInfo.Value.Data.GetBinary()[12:20]
	// 	return string(bytes.TrimRight(symbolBytes, "\x00")), nil
	// }
	// return "", fmt.Errorf("invalid metadata format")
	return "UNKNOWN", nil
}

// GetTokenDecimals implements IChainRpcClient.
func (s *SolanaClient) GetTokenDecimals(ctx context.Context, tokenAddress string) (uint8, error) {
	// if tokenAddress == "" {
	// 	// 原生SOLtoken，精度固定为9
	// 	return 9, nil
	// }

	// // 解析token元数据账户地址
	// mintKey, err := solana.PublicKeyFromBase58(tokenAddress)
	// if err != nil {
	// 	logc.Errorf(ctx, "GetTokenDecimals PublicKeyFromBase58 failed, err: %v", err)
	// 	return 0, err
	// }

	// // 查询token元数据账户
	// metadataAccount, err := solana.FindTokenMetadataAddress(mintKey)
	// if err != nil {
	// 	logc.Errorf(ctx, "FindTokenMetadataAddress failed, err: %v", err)
	// 	return 0, err
	// }

	// // 获取账户数据
	// accountInfo, err := s.client.GetAccountInfo(ctx, metadataAccount)
	// if err != nil {
	// 	logc.Errorf(ctx, "GetAccountInfo failed, err: %v", err)
	// 	return 0, err
	// }

	// // 解析元数据中的token精度（偏移量=44，长度=1）
	// if len(accountInfo.Value.Data.GetBinary()) >= 45 {
	// 	return accountInfo.Value.Data.GetBinary()[44], nil
	// }
	return 0, fmt.Errorf("invalid metadata format")
}

// GetAccountNextNonce implements IChainRpcClient.
func (s *SolanaClient) GetAccountNextNonce(ctx context.Context, address string) (uint64, error) {
	// todo
	return 0, nil
}
