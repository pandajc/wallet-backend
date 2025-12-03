# wallet-backend


```
goctl rpc protoc wallet.proto --go_out=./ --go-grpc_out=./ --zrpc_out=./server --client=true -m  
```


protoc --go_out=./sign --go_opt=paths=source_relative --go-grpc_out=./sign --go-grpc_opt=paths=source_relative sign.proto

protoc --go_out=./walletsvr --go_opt=paths=source_relative --go-grpc_out=./walletsvr --go-grpc_opt=paths=source_relative wallet.proto



solc-windows-amd64-v0.8.30+commit.73712a01.exe  --abi .\IERC20.sol -o ./
abigen --abi .\IERC20.abi --pkg token --out i_erc20.go



anvil --state ./data/anvil --state-interval 10 -vvvvv


cast send --private-key 0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80  --rpc-url http://127.0.0.1:8545/  --gas-price 2gwei --value 999 0x3c44cdddb6a900fa2b585dd299e03d12fa4293bc


