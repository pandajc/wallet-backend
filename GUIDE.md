


#### 执行数据库脚本
wallet-backend/scripts/sql/ddl.sql



solana创建一个测试用的账户

启动surfpool，调整出块方式为transaction，像anvil那样，方便调试，避免数据库插入很多slot

```bash
surfpool start --offline --db ~/.surfpool/wallet.sqlite --block-production-mode transaction
```

空投


创建几个token，执行几次以下命令，记录token地址
```bash
spl-token create-token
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

创建几个eoa地址
ApplyAccounts


创建token
AddToken
刚才执行`spl-token create-token`命令，会返回一个token地址，将这个地址作为参数传递给AddToken接口


充值

原生token充值
转账命令

其他token充值
eth ERC20转账

solana注意 充值 spl token 前必须调用InitATA 初始化ata账户
