package types

// SignatureRequest 签名请求结构体
type SignatureRequest struct {
	TransactionID string `json:"transactionId"`
	PublicKey     string `json:"publicKey"`
	Data          string `json:"data,omitempty"`
	Algorithm     string `json:"algorithm,omitempty"` // 签名算法类型，如 eth, solana
}

// SignatureResponse 签名响应结构体
type SignatureResponse struct {
	TransactionID string `json:"transactionId"`
	Signature     string `json:"signature"`
	PublicKey     string `json:"publicKey,omitempty"`
}

// VerifyRequest 验证请求结构体
type VerifyRequest struct {
	TransactionID string `json:"transactionId"`
	Signature     string `json:"signature"`
	Data          string `json:"data,omitempty"`
	PublicKey     string `json:"publicKey,omitempty"`
	Algorithm     string `json:"algorithm,omitempty"`
}
