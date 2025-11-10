package errs

type RespErr struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func (r *RespErr) Error() string {
	return r.Msg
}

func NewRespErr(code int, msg string) *RespErr {
	return &RespErr{
		Code: code,
		Msg:  msg,
	}
}

func NewParamErr(msg string) *RespErr {
	return &RespErr{
		Code: ErrCodeInvalidParam,
		Msg:  msg,
	}
}

func NewSystemErr(msg string) *RespErr {
	return &RespErr{
		Code: ErrCodeSystemError,
		Msg:  msg,
	}
}

func NewBizErr(code int, msg string) *RespErr {
	return &RespErr{
		Code: code,
		Msg:  msg,
	}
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
	ErrSystemError         = &RespErr{Code: ErrCodeSystemError, Msg: "system error"}
	ErrInvalidParam        = &RespErr{Code: ErrCodeInvalidParam, Msg: "invalid param"}
	ErrInsufficientBalance = &RespErr{Code: ErrCodeInsufficientBalance, Msg: "insufficient balance"}
	ErrTokenNotSupported   = &RespErr{Code: ErrCodeTokenNotSupported, Msg: "token not supported"}
	ErrIdempotentOperation = &RespErr{Code: ErrCodeIdempotentOperation, Msg: "idempotent operation"}
)
