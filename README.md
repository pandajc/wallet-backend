# wallet-backend


```
goctl rpc protoc wallet.proto --go_out=./ --go-grpc_out=./ --zrpc_out=./server --client=true -m  
```


protoc --go_out=./sign --go_opt=paths=source_relative --go-grpc_out=./sign --go-grpc_opt=paths=source_relative sign.proto

protoc --go_out=./walletsvr --go_opt=paths=source_relative --go-grpc_out=./walletsvr --go-grpc_opt=paths=source_relative wallet.proto



solc-windows-amd64-v0.8.30+commit.73712a01.exe  --abi .\IERC20.sol -o ./
abigen --abi .\IERC20.abi --pkg token --out i_erc20.go
