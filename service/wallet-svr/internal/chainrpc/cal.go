package chainrpc

import "math/big"

func MulFloatAndBigInt(floatVal float64, bigIntVal *big.Int) *big.Int {
	bigIntFloatVal := big.NewFloat(0).SetInt(bigIntVal)
	bigFloatVal := big.NewFloat(floatVal)
	val, _ := bigFloatVal.Mul(bigFloatVal, bigIntFloatVal).Int(nil)
	return val
}
