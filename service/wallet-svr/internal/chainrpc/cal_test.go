package chainrpc

import (
	"fmt"
	"math/big"
	"reflect"
	"testing"
)

func TestMulFloatAndBigInt(t *testing.T) {
	type args struct {
		floatVal  float64
		bigIntVal *big.Int
	}
	tests := []struct {
		name string
		args args
		want *big.Int
	}{
		{
			name: "test",
			args: args{
				floatVal:  1.5,
				bigIntVal: big.NewInt(1000),
			},
			want: big.NewInt(1500),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := MulFloatAndBigInt(tt.args.floatVal, tt.args.bigIntVal)
			t.Logf("got: %v, param: %v", got, tt.args)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("MulFloatAndBigInt() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMul(t *testing.T) {
	x := big.NewInt(2)
	y := big.NewInt(3)
	z := big.NewInt(1)
	fmt.Println("Before:", z) // prints 1
	z.Mul(x, y)
	fmt.Println("After:", z) // still prints 1, not 6
}
