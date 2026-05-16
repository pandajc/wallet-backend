package errs

import (
	"context"
	"errors"

	"wallet-backend/internal/pb/commonpb"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

func NewBizError(code int32, msg string) *commonpb.BizError {
	return &commonpb.BizError{Code: code, Msg: msg}
}

func NewParamErr(msg string) *commonpb.BizError {
	return &commonpb.BizError{Code: ErrCodeInvalidParam, Msg: msg}
}

func NewSystemErr(msg string) *commonpb.BizError {
	return &commonpb.BizError{Code: ErrCodeSystemError, Msg: msg}
}

// UnwrapBizError 从 gRPC error 的 status details 中提取业务错误
// 返回 (bizErr, true) 表示是业务错误
// 返回 (nil, false) 表示不是业务错误（调用方应继续处理原始 err）
func UnwrapBizError(err error) (*commonpb.BizError, bool) {
	st, ok := status.FromError(err)
	if !ok {
		return nil, false
	}
	for _, d := range st.Details() {
		if biz, ok := d.(*commonpb.BizError); ok {
			return biz, true
		}
	}
	return nil, false
}

// GrpcClientInterceptor 客户端拦截器，将 details 中的 BizError 还原为 *commonpb.BizError
// 非 BizError 的 gRPC 错误原样传递，不影响正常错误链
func GrpcClientInterceptor(ctx context.Context, method string, req, resp any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker) error {
	err := invoker(ctx, method, req, resp, cc)
	if err == nil {
		return nil
	}
	if biz, ok := UnwrapBizError(err); ok {
		return biz
	}
	return err
}

const (
	Success             = 0
	ErrCodeSystemError  = 1000
	ErrCodeInvalidParam = 2000

	ErrCodeInsufficientBalance = 3001
	ErrCodeTokenNotSupported   = 3002
	ErrCodeIdempotentOperation = 3003
)

var (
	ErrSystemError         = &commonpb.BizError{Code: ErrCodeSystemError, Msg: "system error"}
	ErrInvalidParam        = &commonpb.BizError{Code: ErrCodeInvalidParam, Msg: "invalid param"}
	ErrInsufficientBalance = &commonpb.BizError{Code: ErrCodeInsufficientBalance, Msg: "insufficient balance"}
	ErrTokenNotSupported   = &commonpb.BizError{Code: ErrCodeTokenNotSupported, Msg: "token not supported"}
	ErrIdempotentOperation = &commonpb.BizError{Code: ErrCodeIdempotentOperation, Msg: "idempotent operation"}
)

// IsBizError 判断 err 是否为业务错误
func IsBizError(err error) (*commonpb.BizError, bool) {
	var biz *commonpb.BizError
	if errors.As(err, &biz) {
		return biz, true
	}
	return nil, false
}
