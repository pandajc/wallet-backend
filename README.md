# Wallet Backend

A multi-chain wallet backend service built with [go-zero](https://github.com/zeromicro/go-zero), supporting automated deposit detection, fund collection, allocation, and withdrawal across Ethereum, Solana, and Sui.

## Dashboard Preview

![Dashboard](docs/dashboard_video.gif)

## Architecture

```
┌──────────────┐     gRPC      ┌──────────────┐           ┌──────────────┐
│  wallet-svr  │ ────────────► │   sign-svr   │ ──────────► │   Key Store  │
│  (gRPC+REST) │               │  (gRPC+LDB)  │              │  (LevelDB)   │
└──────┬───────┘               └──────────────┘              └──────────────┘
       │
       │ RPC
       ▼
┌──────────────┐
│  Blockchain   │
│    Nodes      │
└──────────────┘
```

- **wallet-svr** — Core wallet service: chain scanning, balance management, transaction processing, deposit/withdraw/collection tasks. Exposes gRPC API and a real-time monitoring dashboard.
- **sign-svr** — Signature service: key generation, transaction signing. Isolated for security.

## Core Flows

- **Deposit**: Chain scan detects incoming tx → credit user balance → publish event
- **Collect**: Aggregate funds from EOA addresses to collection wallet
- **Withdraw**: Create unsigned tx → sign → broadcast → monitor confirmation
- **Allocate**: Distribute collected funds to withdraw/fee wallets based on thresholds

### Business Flowchart

```mermaid
%%{init: {'themeVariables': { 'fontSize': '28px' }}}%%
flowchart TB
    subgraph Deposit["Deposit"]
        direction TB
        D1[User opens deposit page] --> D2{Solana?}
        D2 -- Yes --> D3[InitATA — derive address locally]
        D2 -- No --> D4[Return EOA address]
        D3 --> D5[Return ATA address]
        D4 --> D6[User transfers token to deposit address]
        D5 --> D6
    end

    subgraph Scan["Block Scan"]
        direction TB
        SC1[Scan new blocks from last height] --> SC2[Get transactions in block]
        SC2 --> SC3{From or to Address in system?}
        SC3 -- No --> SC4[Skip]
        SC3 -- Yes --> SC5[Enqueue transaction]
        SC5 --> SC6{Classify transaction type}
        SC6 -- Deposit --> SC7[Increase user balance]
        SC6 -- Withdraw --> SC8[Decrease locked balance]
        SC6 -- Collect / Allocate --> SC9[Update tx status]
    end

    subgraph Withdraw["Withdraw"]
        W1[User requests withdrawal] --> W2{Balance sufficient?}
        W2 -- No --> W3[Error: insufficient balance]
        W2 -- Yes --> W4[Lock balance]
        W4 --> W5[Create unsigned tx]
    end

    subgraph Collect["Collect"]
        C1[Scan EOA balances] --> C2{Above threshold?}
        C2 -- Yes --> C4{Token type?}
        C4 -- Native --> C5[Collect, keep minimum balance]
        C4 -- Token --> C6{Gas sufficient?}
        C6 -- Yes --> C8[Collect full balance]
        C6 -- No --> C7[Mark as needing fee]
        C5 --> C9[Create unsigned tx: EOA → Collect wallet]
        C8 --> C9
    end

    subgraph Allocate["Allocate"]
        A1[Query Collect wallet balances] --> A2{Above threshold?}
        A2 -- Yes --> A4[Calculate amount by ratio]
        A4 --> A5[Create unsigned tx: Collect → Fee / Withdraw / Cold Wallets]
    end

    subgraph DepositFee["DepositFee"]
        F1[Query addresses needing fee] --> F2[Create unsigned tx: Fee wallet → EOA]
    end

    subgraph SendTx["SendTx — shared"]
        S1[Query all unsigned transactions] --> S2{Gas sufficient?}
        S2 -- No --> S3[Mark as needing fee deposit]
        S2 -- Yes --> S4[Build → Sign → Broadcast]
        S4 --> S5{On-chain result}
        S5 -- Success --> S6[Update tx status]
        S5 -- Failed --> S7[Rollback locked balance if withdraw]
    end

    D6 -->|User transfers on-chain| SC1
    W5 --> S1
    C9 --> S1
    A5 --> S1
    F2 --> S1

    C7 -.-> F1
    S3 -.-> F1

    style Deposit fill:#1f6feb22,color:#58a6ff
    style Scan fill:#3fb95022,color:#3fb950
    style Withdraw fill:#d2992233,color:#d29922
    style Collect fill:#ffa65733,color:#ffa657
    style Allocate fill:#bc8cff33,color:#bc8cff
    style DepositFee fill:#f9758333,color:#f97583
    style SendTx fill:#1c2128,color:#e0e0e0
```

### Sequence Diagrams

- [Deposit Flow](docs/deposit_flow.md)
- [Withdraw Flow](docs/withdraw_flow.md)
- [Collect, Fee Deposit & Allocate Flow](docs/collect_allocate_feeeflow.md)

### Supported Chains

| Chain | Config | Database |
|-------|--------|----------|
| Ethereum | `wallet-eth.toml` | `wallet_eth` |
| Solana | `wallet-sol.toml` | `wallet_sol` |
| Sui | `wallet-sui.toml` | `wallet_sui` |

### Tech Stack

- **Go 1.25+**
- **go-zero** — microservice framework (zrpc, rest)
- **GORM** — ORM with code generation (gorm/gen)
- **PostgreSQL** — primary database (one per chain)
- **LevelDB** — sign-svr key storage
- **gRPC** + **protobuf** — inter-service communication
- **SSE** (Server-Sent Events) — real-time dashboard updates
- [go-ethereum](https://github.com/ethereum/go-ethereum) — Ethereum RPC client
- [solana-go](https://github.com/gagliardetto/solana-go) — Solana RPC client
- [sui-go-sdk](https://github.com/block-vision/sui-go-sdk) — Sui RPC client


## Dashboard

A built-in web dashboard at `http://localhost:8090` provides:

- **Service Health** — real-time status of wallet-svr, sign-svr, and blockchain node
- **Block Scanning** — progress bar with SSE push updates
- **Wallets** — balances and locked amounts, sorted by type and token
- **Recent Transactions** — color-coded by type (deposit, withdraw, collect, etc.)
- **Events** — real-time event log with SSE
- **API Testing** — modal to test Withdraw, ApplyAccounts, AddToken, InitATA directly from the UI

## Wallet Types

| Type | Purpose |
|------|---------|
| `eoa` | User deposit addresses |
| `collect` | Collection/aggregation wallet |
| `withdraw` | Withdrawal hot wallet |
| `fee` | Gas fee wallet, funds EOA addresses for collection gas |
| `cold` | Cold storage wallet |

## Getting Started

### Prerequisites

- Go 1.25+
- PostgreSQL
- Blockchain node (anvil, surfpool, etc.)
- Protoc

### 1. Initialize Database

Create a database for each chain (`wallet_eth`, `wallet_sol`, `wallet_sui`), then execute [scripts/sql/ddl.sql](scripts/sql/ddl.sql) against each database to create the tables.

### 2. Start Sign Service

```bash
cd service/sign-svr && go build && ./sign-svr
```

### 3. Start Wallet Service

```bash
cd service/wallet-svr && go build && ./wallet-svr --chain eth
```

The `--chain` flag accepts `eth` (default), `sol`, or `sui`.

### 4. Setup System Wallets

Create internal system addresses before deposits can be processed:

```bash
# Create system wallets (withdraw, collect, fee, cold)
grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto \
  -d '{"count":1,"address_type":"withdraw"}' \
  127.0.0.1:8080 walletsvr.WalletService/ApplyAccounts

grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto \
  -d '{"count":1,"address_type":"collect"}' \
  127.0.0.1:8080 walletsvr.WalletService/ApplyAccounts

grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto \
  -d '{"count":1,"address_type":"fee"}' \
  127.0.0.1:8080 walletsvr.WalletService/ApplyAccounts

grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto \
  -d '{"count":1,"address_type":"cold"}' \
  127.0.0.1:8080 walletsvr.WalletService/ApplyAccounts

# Create user EOA addresses
grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto \
  -d '{"count":5,"address_type":"eoa"}' \
  127.0.0.1:8080 walletsvr.WalletService/ApplyAccounts
```

> **Important:** Restart wallet-svr after creating all system wallets. Background tasks (scanning, collection, allocation) require these wallets to exist and will skip execution if they are missing.

#### Ethereum

##### Start Local Node

```bash
anvil --state ./data/anvil --state-interval 10
```

Anvil provides pre-funded accounts. Use the first account as the deployer/sender.

##### Deploy ERC20 Tokens

The project includes test tokens under `contracts/`. Deploy with Forge:

```bash
cd contracts

forge create src/AliceToken.sol:AliceToken \
  --rpc-url "http://127.0.0.1:8545/" \
  --private-key <DEPLOYER_PRIVATE_KEY> \
  --broadcast \
  --constructor-args <RECIPIENT_ADDRESS> <INITIAL_OWNER_ADDRESS>

forge create src/BobToken.sol:BobToken \
  --rpc-url "http://127.0.0.1:8545/" \
  --private-key <DEPLOYER_PRIVATE_KEY> \
  --broadcast \
  --constructor-args <RECIPIENT_ADDRESS> <INITIAL_OWNER_ADDRESS>
```

Record the deployed contract addresses from the output.

##### Add Token

```bash
grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto \
  -d '{"token_address":"<ERC20_CONTRACT_ADDRESS>"}' \
  127.0.0.1:8080 walletsvr.WalletService/AddToken
```

##### Deposit - Native Token

```bash
cast send --private-key <SENDER_PRIVATE_KEY> \
  --rpc-url http://127.0.0.1:8545/ \
  --gas-price 2gwei \
  --value <AMOUNT> \
  <RECIPIENT_ADDRESS>
```

##### Deposit - ERC20 Token

For single transfers:

```bash
cast send <ERC20_CONTRACT_ADDRESS> \
  --private-key <SENDER_PRIVATE_KEY> \
  --rpc-url http://127.0.0.1:8545/ \
  "transfer(address,uint256)" <RECIPIENT_ADDRESS> <AMOUNT>
```

For batch transfers, use the TransferToken script. Edit `contracts/script/TransferToken.s.sol` to set `receivers` (EOA addresses) and `tokens` (ERC20 contract addresses), then:

```bash
cd contracts
forge script script/TransferToken.s.sol:TransferTokenScript \
  --broadcast \
  --private-key <SENDER_PRIVATE_KEY> \
  --rpc-url http://127.0.0.1:8545
```

##### Withdraw

Fund the withdraw wallet with native token (for gas) and ERC20 tokens:

```bash
# Transfer native token to withdraw wallet
cast send --private-key <SENDER_PRIVATE_KEY> \
  --rpc-url http://127.0.0.1:8545/ \
  --gas-price 2gwei \
  --value <AMOUNT> \
  <WITHDRAW_ADDRESS>

# Transfer ERC20 token to withdraw wallet
cast send <ERC20_CONTRACT_ADDRESS> \
  --private-key <SENDER_PRIVATE_KEY> \
  --rpc-url http://127.0.0.1:8545/ \
  "transfer(address,uint256)" <WITHDRAW_ADDRESS> <AMOUNT>
```

Then call the Withdraw API via the dashboard or grpcurl.

#### Solana

##### Start Local Node

```bash
# Create a test keypair
solana-keygen new -o ~/.config/solana/key_for_wallet_backend_1.json

# Set as default
solana config set -k ~/.config/solana/key_for_wallet_backend_1.json

# Start surfpool (transaction mode for easier debugging)
surfpool start --offline --db ~/.surfpool/wallet.sqlite --block-production-mode transaction

# Airdrop SOL
solana airdrop 999999999
```

Alternatively, use the surfpool studio at `http://127.0.0.1:18488/` to airdrop.

##### Create Test Tokens

```bash
# Create tokens (run multiple times for multiple tokens)
spl-token create-token

# Create token account for your wallet
spl-token create-account <TOKEN_MINT_ADDRESS> ~/.config/solana/key_for_wallet_backend_1.json

# Mint tokens to your wallet
spl-token mint <TOKEN_MINT_ADDRESS> <TOKEN_AMOUNT> <RECIPIENT_TOKEN_ACCOUNT_ADDRESS>

# Check balance
spl-token balance <TOKEN_MINT_ADDRESS>
```

##### Add Token

```bash
grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto \
  -d '{"token_address":"<TOKEN_MINT_ADDRESS>"}' \
  127.0.0.1:8080 walletsvr.WalletService/AddToken
```

##### Deposit - Native Token

```bash
solana transfer --allow-unfunded-recipient <RECIPIENT_ADDRESS> <AMOUNT>
```

##### Deposit - SPL Token

Initialize ATA before depositing SPL tokens:

```bash
grpcurl -plaintext -import-path ./service/wallet-svr/pb -proto wallet.proto \
  -d '{"owners":["<OWNER_ADDRESS>"],"token_address":"<TOKEN_MINT_ADDRESS>"}' \
  127.0.0.1:8080 walletsvr.WalletService/InitATA
```

Then transfer the token:

```bash
spl-token transfer --fund-recipient <TOKEN_MINT_ADDRESS> <TOKEN_AMOUNT> <RECIPIENT_WALLET_ADDRESS>
```

##### Withdraw

Fund the withdraw wallet with both native token (for gas) and SPL tokens:

```bash
solana transfer --allow-unfunded-recipient <WITHDRAW_ADDRESS> <AMOUNT>
spl-token transfer --fund-recipient <TOKEN_MINT_ADDRESS> <TOKEN_AMOUNT> <WITHDRAW_ADDRESS>
```

Then call the Withdraw API via the dashboard or grpcurl.

#### Sui

> **TODO** — To be completed.

## Project Structure

```
wallet-backend/
├── internal/
│   ├── errs/           # Error types and gRPC interceptors
│   ├── pb/commonpb/    # Shared protobuf (BizError)
│   └── constants/      # Shared constants
├── service/
│   ├── wallet-svr/
│   │   ├── etc/           # Config files (wallet-{chain}.toml)
│   │   ├── internal/
│   │   │   ├── chainrpc/  # Blockchain RPC clients
│   │   │   ├── config/    # Configuration structs
│   │   │   ├── dashboard/ # Web dashboard (handlers, SSE, templates)
│   │   │   ├── event/     # Event bus
│   │   │   ├── logic/     # Business logic
│   │   │   └── svc/       # Service context
│   │   └── pb/            # Protobuf definitions
│   └── sign-svr/
│       ├── internal/logic/ # Signing logic
│       └── pb/             # Sign service protobuf
├── docs/                  # Flow diagrams & sequence diagrams
└── scripts/sql/          # Database schemas
```

## Development

### Proto Code Generation

```bash
# Sign service
cd service/sign-svr/pb
protoc --go_out=./sign --go_opt=paths=source_relative \
  --go-grpc_out=./sign --go-grpc_opt=paths=source_relative sign.proto

# Wallet service
cd service/wallet-svr/pb
protoc --go_out=./walletsvr --go_opt=paths=source_relative \
  --go-grpc_out=./walletsvr --go-grpc_opt=paths=source_relative wallet.proto
```

### Dependency Injection

```bash
cd service/wallet-svr/internal/kessokuinject && go generate
```

### ERC20 ABI Generation

```bash
solc --abi IERC20.sol -o ./
abigen --abi IERC20.abi --pkg token --out i_erc20.go
```

## License

All rights reserved. This source code is provided for reference only. You may not copy, modify, merge, publish, distribute, sublicense, or sell any part of this software without explicit written permission from the author.
