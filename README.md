# wallet-backend


```
goctl rpc protoc wallet.proto --go_out=./ --go-grpc_out=./ --zrpc_out=./server --client=true -m  
```


protoc --go_out=./sign --go_opt=paths=source_relative --go-grpc_out=./sign --go-grpc_opt=paths=source_relative sign.proto

protoc --go_out=./walletsvr --go_opt=paths=source_relative --go-grpc_out=./walletsvr --go-grpc_opt=paths=source_relative wallet.proto
