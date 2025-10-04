package logic

import (
	"context"
	"errors"
	"fmt"

	"github.com/zeromicro/go-zero/core/logc"

	"wallet-backend/service/sign-svr/dao"
	"wallet-backend/service/sign-svr/internal/types"
)

type ISignatureLogic interface {
	CreateSignature(ctx context.Context, req *types.SignatureRequest) (*types.SignatureResponse, error)
	BatchCreateSignatures(ctx context.Context, reqs []*types.SignatureRequest) ([]*types.SignatureResponse, error)
	VerifySignature(ctx context.Context, req *types.VerifyRequest) (bool, error)
	GenerateKeyPairs(ctx context.Context, count int, algorithm string) error
}

type SignatureLogic struct {
	localDao dao.ILocalDao
}

func NewSignatureLogic(localDao dao.ILocalDao) ISignatureLogic {
	return &SignatureLogic{
		localDao: localDao,
	}
}

// getStrategy 根据算法类型获取对应的签名策略
func (l *SignatureLogic) getStrategy(algorithm string) (SignatureStrategy, error) {
	switch algorithm {
	case "eth", "ethereum":
		return &EthSignatureStrategy{}, nil
	case "solana":
		return &SolanaSignatureStrategy{}, nil
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", algorithm)
	}
}

func (l *SignatureLogic) CreateSignature(ctx context.Context, req *types.SignatureRequest) (*types.SignatureResponse, error) {
	logc.Infof(ctx, "CreateSignature request: %v", req)

	if req == nil || req.TransactionID == "" || req.PublicKey == "" {
		return nil, errors.New("invalid signature request parameters")
	}

	// 获取签名策略
	strategy, err := l.getStrategy(req.Algorithm)
	if err != nil {
		return nil, fmt.Errorf("failed to get signature strategy: %w", err)
	}

	// 使用策略进行签名
	// 从数据库查询私钥
	privateKeyBytes, err := l.localDao.Get(ctx, []byte(req.PublicKey))
	if err != nil {
		return nil, fmt.Errorf("failed to get private key from database: %w", err)
	}
	privateKey := string(privateKeyBytes)
	signature, err := strategy.Sign(ctx, privateKey, req.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to sign data: %w", err)
	}

	return &types.SignatureResponse{
		TransactionID: req.TransactionID,
		Signature:     signature,
		PublicKey:     req.PublicKey,
	}, nil
}

func (l *SignatureLogic) BatchCreateSignatures(ctx context.Context, reqs []*types.SignatureRequest) ([]*types.SignatureResponse, error) {
	logc.Infof(ctx, "BatchCreateSignatures request: %v", reqs)

	if len(reqs) == 0 {
		return nil, errors.New("empty signature requests")
	}

	responses := make([]*types.SignatureResponse, 0, len(reqs))
	for _, req := range reqs {
		if req == nil || req.TransactionID == "" || req.PublicKey == "" {
			continue // 跳过无效请求
		}

		// 获取签名策略
		strategy, err := l.getStrategy(req.Algorithm)
		if err != nil {
			logc.Errorf(ctx, "failed to get signature strategy for algorithm %s: %v", req.Algorithm, err)
			continue // 跳过不支持的算法
		}

		// 使用策略进行签名
		// 从数据库查询私钥
		privateKeyBytes, err := l.localDao.Get(ctx, []byte(req.PublicKey))
		if err != nil {
			logc.Errorf(ctx, "failed to get private key from database for public key %s: %v", req.PublicKey, err)
			continue // 跳过无法获取私钥的请求
		}
		privateKey := string(privateKeyBytes)
		signature, err := strategy.Sign(ctx, privateKey, req.Data)
		if err != nil {
			logc.Errorf(ctx, "failed to sign transaction %s: %v", req.TransactionID, err)
			continue // 跳过签名失败的请求
		}

		response := &types.SignatureResponse{
			TransactionID: req.TransactionID,
			Signature:     signature,
			PublicKey:     req.PublicKey,
		}

		responses = append(responses, response)
	}

	return responses, nil
}

func (l *SignatureLogic) VerifySignature(ctx context.Context, req *types.VerifyRequest) (bool, error) {
	logc.Infof(ctx, "VerifySignature request: %v", req)

	if req == nil || req.TransactionID == "" || req.Signature == "" || req.PublicKey == "" {
		return false, errors.New("invalid verification request parameters")
	}

	// 根据验证请求中的数据确定算法类型
	// 这里假设验证请求中包含算法类型字段，如果没有则需要通过其他方式确定
	algorithm := req.Algorithm
	if algorithm == "" {
		algorithm = "eth" // 默认使用以太坊算法，实际应用中应根据具体情况确定
	}

	// 获取签名策略
	strategy, err := l.getStrategy(algorithm)
	if err != nil {
		return false, fmt.Errorf("failed to get signature strategy: %w", err)
	}

	// 使用策略进行签名验证
	return strategy.Verify(ctx, req)
}

func (l *SignatureLogic) GenerateKeyPairs(ctx context.Context, count int, algorithm string) error {
	logc.Infof(ctx, "GenerateKeyPairs request: count=%d, algorithm=%s", count, algorithm)

	if count <= 0 {
		return errors.New("invalid count parameter")
	}

	// 获取签名策略
	strategy, err := l.getStrategy(algorithm)
	if err != nil {
		return fmt.Errorf("failed to get signature strategy: %w", err)
	}

	// 准备批量插入的数据
	batchData := make(map[string][]byte, count*2)

	for i := 0; i < count; i++ {
		keyPair, err := strategy.GenerateKeyPair(ctx)
		if err != nil {
			logc.Errorf(ctx, "Failed to generate key pair: %v", err)
			return fmt.Errorf("failed to generate key pair: %w", err)
		}

		// 将公钥和私钥添加到批量数据中
		batchData[keyPair.PublicKey] = []byte(keyPair.PrivateKey)
	}

	// 批量存储到数据库
	if err := l.localDao.BatchPut(ctx, batchData); err != nil {
		logc.Errorf(ctx, "Failed to batch put key pairs to database: %v", err)
		return fmt.Errorf("failed to batch put key pairs to database: %w", err)
	}

	return nil
}
