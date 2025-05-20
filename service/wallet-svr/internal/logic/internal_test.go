package logic

import (
	"math/big"
	"testing"
)

func TestMultiplyBigIntWithFloat(t *testing.T) {
	// 测试正常情况
	intValue := big.NewInt(10)
	floatValue := 2.5
	expectedResult := big.NewInt(25)
	result := MultiplyBigIntWithFloat(intValue, floatValue)
	if result.Cmp(expectedResult) != 0 {
		t.Errorf("Expected %v, got %v", expectedResult, result)
	}

	// 测试边界情况：intValue 为 0
	intValue = big.NewInt(0)
	floatValue = 2.5
	expectedResult = big.NewInt(0)
	result = MultiplyBigIntWithFloat(intValue, floatValue)
	if result.Cmp(expectedResult) != 0 {
		t.Errorf("Expected %v, got %v", expectedResult, result)
	}

	// 测试边界情况：floatValue 为 0
	intValue = big.NewInt(10)
	floatValue = 0
	expectedResult = big.NewInt(0)
	result = MultiplyBigIntWithFloat(intValue, floatValue)
	if result.Cmp(expectedResult) != 0 {
		t.Errorf("Expected %v, got %v", expectedResult, result)
	}
}
