


#### 执行数据库脚本
wallet-backend/scripts/sql/ddl.sql



- solana创建一个测试用的账户

```bash
solana-keygen new -o ~/.config/solana/key_for_wallet_backend_1.json
```
- 设置默认钱包账户
```bash
solana config set -k ~/.config/solana/key_for_wallet_backend_1.json
```

- 启动surfpool，调整出块方式为transaction，像anvil那样，方便调试，避免数据库插入很多slot

```bash
surfpool start --offline --db ~/.surfpool/wallet.sqlite --block-production-mode transaction
```

- 空投
```bash
solana airdrop 999999999
solana balance
```
可以访问surfpool studio网页来空投
`http://127.0.0.1:18488/`

- 创建几个token，执行几次以下命令，记录token地址
```bash
spl-token create-token
```
- 给钱包账户创建刚才那些token的ata账户
```bash
spl-token create-account <TOKEN_MINT_ADDRESS> ~/.config/solana/key_for_wallet_backend_1.json
```
- mint spl token 到钱包账户的ata账户
```bash
 spl-token mint [OPTIONS] <TOKEN_MINT_ADDRESS> <TOKEN_AMOUNT> [--] [RECIPIENT_TOKEN_ACCOUNT_ADDRESS]
```
- 查询token余额
```bash
spl-token balance <TOKEN_MINT_ADDRESS> 
```


#### 编译并运行服务端

```bash
cd service/sign-svr && go build
cd service/wallet-svr && go build
```

```bash
cd service/sign-svr && ./sign-svr
# --chain 可选参数eth sol sui，默认值为eth
cd service/wallet-svr && ./wallet-svr --chain sol
```

Bruno 或者 postman 测试grpc接口

创建系统内部必要的地址，
ApplyAccounts
```bash
grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto -d '{  "count": 1,  "address_type": "withdraw"}' 127.0.0.1:8080 walletsvr.WalletService/ApplyAccounts
```
```bash
grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto -d '{  "count": 1,  "address_type": "collect"}' 127.0.0.1:8080 walletsvr.WalletService/ApplyAccounts
```
```bash
grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto -d '{  "count": 1,  "address_type": "fee"}' 127.0.0.1:8080 walletsvr.WalletService/ApplyAccounts
```
```bash
grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto -d '{  "count": 1,  "address_type": "cold"}' 127.0.0.1:8080 walletsvr.WalletService/ApplyAccounts
```
创建几个eoa地址
ApplyAccounts
```bash
grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto -d '{  "count": 5,  "address_type": "eoa"}' 127.0.0.1:8080 walletsvr.WalletService/ApplyAccounts
```

创建token
AddToken
刚才执行`spl-token create-token`命令，会返回一个token地址，将这个地址作为参数传递给AddToken接口
```bash
grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto -d '{  "token_address": ""}' 127.0.0.1:8080 walletsvr.WalletService/AddToken
```

- 重启服务
由于之前的流程一些必要的地址没有创建，系统内任务不会执行，重启服务才能正常充值。

充值

- 原生token充值，给系统内某个钱包地址转账

```bash
solana transfer  --allow-unfunded-recipient <RECIPIENT_ADDRESS> <AMOUNT>
```

- 其他token充值
eth ERC20转账

solana注意 充值 spl token 前必须调用InitATA 初始化ata账户

```bash
grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto -d '{  "owner": "",  "token_address": ""}' 127.0.0.1:8080 walletsvr.WalletService/InitATA
```

- 转账 spl token 到某个钱包账户，自动推导ata账户，如果不存在则创建，代付gas
```bash
spl-token transfer  --fund-recipient <TOKEN_MINT_ADDRESS> <TOKEN_AMOUNT> <RECIPIENT_WALLET_ADDRESS>
```


- 提现，调用提现接口

保证专用的提现钱包的各种token余额充足，保证手续费native token 余额充足，向他们转账
```bash
solana transfer  --allow-unfunded-recipient <RECIPIENT_ADDRESS> <AMOUNT>
spl-token transfer  --fund-recipient <TOKEN_MINT_ADDRESS> <TOKEN_AMOUNT> <RECIPIENT_WALLET_ADDRESS>
```


solana transfer  --allow-unfunded-recipient gDjd6sQeQYjpUv843rGN6yME6EQoqenaNtyF2Mns7ri 999999
spl-token transfer  --fund-recipient Cb5buLyLF3xhVEYrFXp5Zyq6Vkaver45ndkuVtbyNgJq 999999 gDjd6sQeQYjpUv843rGN6yME6EQoqenaNtyF2Mns7ri
spl-token transfer  --fund-recipient HNh694i6yoD29gTxBHWfFdwBfJv5PJNPQxKJsnuPM62o 999999 gDjd6sQeQYjpUv843rGN6yME6EQoqenaNtyF2Mns7ri
