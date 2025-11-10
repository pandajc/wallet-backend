package logic

import (
	"context"
	"fmt"
	"strings"

	"github.com/zeromicro/go-zero/core/logc"

	"wallet-backend/internal/errs"
	"wallet-backend/service/sign-svr/dao"
	"wallet-backend/service/sign-svr/internal/types"
	"wallet-backend/service/sign-svr/pb/sign"
)

type ISignLogic interface {
	CreateSignature(ctx context.Context, req *sign.SignatureRequest) (*sign.SignatureResponse, error)
	BatchCreateSignatures(ctx context.Context, reqs []*sign.SignatureRequest) ([]*sign.SignatureResponse, error)
	VerifySignature(ctx context.Context, req *sign.VerifyRequest) (*sign.VerifyResponse, error)
	GenerateKeyPairs(ctx context.Context, req *sign.GenerateKeyPairsRequest) (*sign.GenerateKeyPairsResponse, error)
}

type SignLogic struct {
	localDao dao.ILocalDao
}

func NewSignLogic(localDao dao.ILocalDao) ISignLogic {
	return &SignLogic{
		localDao: localDao,
	}
}

// getStrategy 根据算法类型获取对应的签名策略
func (s *SignLogic) getStrategy(algorithm string) (SignStrategy, error) {
	// 将算法名称转换为大写，确保大小写不敏感匹配
	algorithm = strings.ToUpper(algorithm)

	switch algorithm {
	case "ECDSA":
		return &ECDSAStrategy{}, nil
	case "ED25519":
		return &Ed25519Strategy{}, nil
	default:
		return nil, fmt.Errorf("unsupported algorithm: %s", algorithm)
	}
}

func (s *SignLogic) CreateSignature(ctx context.Context, req *sign.SignatureRequest) (*sign.SignatureResponse, error) {
	logc.Infof(ctx, "CreateSignature request: %v", req)

	if req == nil || req.RequestId == "" || req.PublicKey == "" {
		return nil, errs.NewParamErr("invalid signature request parameters")
	}

	// 获取签名策略
	strategy, err := s.getStrategy(req.Algorithm)
	if err != nil {
		return nil, fmt.Errorf("failed to get signature strategy: %w", err)
	}

	// 使用策略进行签名
	// 从数据库查询私钥
	privateKeyBytes, err := s.localDao.Get(ctx, []byte(req.PublicKey))
	if err != nil {
		return nil, fmt.Errorf("failed to get private key from database: %w", err)
	}
	privateKey := string(privateKeyBytes)
	signature, err := strategy.Sign(ctx, privateKey, req.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to sign data: %w", err)
	}

	return &sign.SignatureResponse{
		RequestId: req.RequestId,
		Signature: signature,
		PublicKey: req.PublicKey,
	}, nil
}

func (s *SignLogic) BatchCreateSignatures(ctx context.Context, reqs []*sign.SignatureRequest) ([]*sign.SignatureResponse, error) {
	logc.Infof(ctx, "BatchCreateSignatures request: %v", reqs)

	if len(reqs) == 0 {
		return nil, errs.NewParamErr("empty signature requests")
	}

	responses := make([]*sign.SignatureResponse, 0, len(reqs))
	for _, req := range reqs {
		if req == nil || req.RequestId == "" || req.PublicKey == "" {
			continue // 跳过无效请求
		}

		// 获取签名策略
		strategy, err := s.getStrategy(req.Algorithm)
		if err != nil {
			logc.Errorf(ctx, "failed to get signature strategy for algorithm %s: %v", req.Algorithm, err)
			return nil, fmt.Errorf("failed to get signature strategy for algorithm %s: %w", req.Algorithm, err)
		}

		// 使用策略进行签名
		// 从数据库查询私钥
		privateKeyBytes, err := s.localDao.Get(ctx, []byte(req.PublicKey))
		if err != nil {
			logc.Errorf(ctx, "failed to get private key from database for public key %s: %v", req.PublicKey, err)
			continue // 跳过无法获取私钥的请求
		}
		privateKey := string(privateKeyBytes)
		signature, err := strategy.Sign(ctx, privateKey, req.Data)
		if err != nil {
			logc.Errorf(ctx, "failed to sign transaction %s: %v", req.RequestId, err)
			continue // 跳过签名失败的请求
		}

		response := &sign.SignatureResponse{
			RequestId: req.RequestId,
			Signature: signature,
			PublicKey: req.PublicKey,
		}

		responses = append(responses, response)
	}

	return responses, nil
}

func (s *SignLogic) VerifySignature(ctx context.Context, req *sign.VerifyRequest) (*sign.VerifyResponse, error) {
	logc.Infof(ctx, "VerifySignature request: %v", req)

	if req == nil || req.RequestId == "" || req.Signature == "" || req.PublicKey == "" {
		return nil, errs.NewParamErr("invalid verification request parameters")
	}

	// 获取签名策略
	strategy, err := s.getStrategy(req.Algorithm)
	if err != nil {
		return nil, fmt.Errorf("failed to get signature strategy: %w", err)
	}

	// 使用策略进行签名验证
	valid, err := strategy.Verify(ctx, &types.VerifyRequest{
		Data:      req.Data,
		Signature: req.Signature,
		PublicKey: req.PublicKey,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to verify signature: %w", err)
	}

	return &sign.VerifyResponse{
		Valid: valid,
	}, nil
}

func (s *SignLogic) GenerateKeyPairs(ctx context.Context, req *sign.GenerateKeyPairsRequest) (*sign.GenerateKeyPairsResponse, error) {
	count := req.Count
	algorithm := req.Algorithm

	logc.Infof(ctx, "GenerateKeyPairs request: count=%d, algorithm=%s", count, algorithm)

	if count <= 0 || count > 100 {
		return nil, errs.NewParamErr("invalid count parameter")
	}

	// 获取签名策略
	strategy, err := s.getStrategy(algorithm)
	if err != nil {
		return nil, fmt.Errorf("failed to get signature strategy: %w", err)
	}

	// 准备批量插入的数据
	batchData := make(map[string][]byte, count*2)
	var resData []string
	for i := 0; i < int(count); i++ {
		keyPair, err := strategy.GenerateKeyPair(ctx)
		if err != nil {
			logc.Errorf(ctx, "Failed to generate key pair: %v", err)
			return nil, fmt.Errorf("failed to generate key pair: %w", err)
		}

		// 将公钥和私钥添加到批量数据中
		batchData[keyPair.PublicKey] = []byte(keyPair.PrivateKey)
		resData = append(resData, keyPair.PublicKey)
	}

	// 批量存储到数据库
	if err := s.localDao.BatchPut(ctx, batchData); err != nil {
		logc.Errorf(ctx, "Failed to batch put key pairs to database: %v", err)
		return nil, fmt.Errorf("failed to batch put key pairs to database: %w", err)
	}

	return &sign.GenerateKeyPairsResponse{
		RequestId:  req.RequestId,
		PublicKeys: resData,
	}, nil
}
