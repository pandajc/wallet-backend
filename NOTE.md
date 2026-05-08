
- 在windows上编译go项目时，需要设置`go env -w GOEXPERIMENT=nodwarf5`，windows不支持DWARF v5


# wallet-backend


```
goctl rpc protoc wallet.proto --go_out=./ --go-grpc_out=./ --zrpc_out=./server --client=true -m  
```


protoc --go_out=./sign --go_opt=paths=source_relative --go-grpc_out=./sign --go-grpc_opt=paths=source_relative sign.proto

protoc --go_out=./walletsvr --go_opt=paths=source_relative --go-grpc_out=./walletsvr --go-grpc_opt=paths=source_relative wallet.proto

- 依赖注入
`cd service\wallet-svr\internal\kessokuinject && go generate`

solc-windows-amd64-v0.8.30+commit.73712a01.exe  --abi .\IERC20.sol -o ./
abigen --abi .\IERC20.abi --pkg token --out i_erc20.go



anvil --state ./data/anvil --state-interval 10 -vvvvv


cast send --private-key 0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80  --rpc-url http://127.0.0.1:8545/  --gas-price 2gwei --value 999 0x3c44cdddb6a900fa2b585dd299e03d12fa4293bc



#### 部署合约
cd contracts
使用anvil第一个用户
forge create src/AliceToken.sol:AliceToken --rpc-url "http://127.0.0.1:8545/" \
--private-key 0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80 \
--broadcast \
--constructor-args "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266" "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266" 

forge create src/BobToken.sol:BobToken --rpc-url "http://127.0.0.1:8545/" \
--private-key 0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80 \
--broadcast \
--constructor-args "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266" "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266" 

Deployer: 0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266
Deployed to: 0x9fE46736679d2D9a65F0992F2272dE9f3c7fa6e0
Transaction hash: 0xd36d0133cb66a5894c2b26889b61a07f751a73cb5fabf236934fb3e7217339b4

Deployer: 0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266
Deployed to: 0xCf7Ed3AccA5a467e9e704C703E8D87F634fB0Fc9
Transaction hash: 0x8dafb53ae394bba929af8fdd0b604893d63f0cee01f3742c33ce5aea32be5d48



forge script script/TransferToken.s.sol:TransferTokenScript --broadcast -vvvv --private-key "0xac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80" --rpc-url 'http://127.0.0.1:8545'
