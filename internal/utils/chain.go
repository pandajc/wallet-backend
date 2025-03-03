package utils

func IsNativeToken(tokenAddress string) bool {
	return tokenAddress == "" || tokenAddress == "0x0000000000000000000000000000000000000000"
}
