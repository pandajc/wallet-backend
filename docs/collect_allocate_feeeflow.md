# Collect → Deposit Fee → Allocate Flow

```mermaid
sequenceDiagram
    participant WalletSvr as Wallet-SVR
    participant Chain as Blockchain(RPC)
    participant DB as Database

    Note over WalletSvr,DB: ==================== 1. CollectTask ====================

    WalletSvr->>DB: Query EOA balances<br/>(only addresses with fee deposited or not needed)

    loop For each EOA address
        WalletSvr->>Chain: Query on-chain native token balance

        alt Native Token
            alt Balance below threshold
                Note right of WalletSvr: Skip, insufficient balance
            else Balance above threshold
                WalletSvr->>WalletSvr: Calculate collect amount<br/>(reserve threshold amount)
            end
        else SPL Token
            WalletSvr->>Chain: Query on-chain token balance
            alt Token balance below threshold
                Note right of WalletSvr: Skip, below collect threshold
            else Native token insufficient for gas
                rect rgb(255, 230, 230)
                    Note right of WalletSvr: Cannot pay gas fee
                    WalletSvr->>DB: Mark address as needing fee deposit
                end
            else Balance meets threshold and gas sufficient
                WalletSvr->>WalletSvr: Collect full token balance
            end
        end

        opt Has collect amount
            WalletSvr->>DB: Create unsigned tx<br/>(EOA → Collect wallet)
        end
    end

    Note over WalletSvr,DB: ==================== 2. DepositFeeTask ====================

    WalletSvr->>DB: Query addresses needing fee deposit

    loop For each address
        WalletSvr->>DB: Create unsigned tx<br/>(Fee wallet → EOA, deposit multiple rounds of gas)
    end

    WalletSvr->>DB: Batch update fee deposit status to pending

    Note over WalletSvr,DB: ==================== 3. AllocateTask ====================

    WalletSvr->>WalletSvr: Configure allocation ratios<br/>Fee wallet, Withdraw wallet, Cold wallet

    WalletSvr->>DB: Query Collect wallet balances

    loop For each target wallet
        loop For each token
            WalletSvr->>DB: Check for recent pending tx with same route
            alt Pending tx exists
                Note right of WalletSvr: Skip, avoid duplicate allocation
            else No pending tx
                WalletSvr->>Chain: Query Collect wallet on-chain balance
                alt Balance below allocation threshold
                    Note right of WalletSvr: Skip, insufficient balance
                else Balance sufficient
                    WalletSvr->>WalletSvr: Calculate amount by ratio
                    WalletSvr->>DB: Create unsigned tx<br/>(Collect wallet → Target wallet)
                end
            end
        end
    end

    Note over WalletSvr,DB: ==================== Shared: SendTxTask ====================

    WalletSvr->>DB: Query unsigned transactions

    loop For each transaction
        WalletSvr->>Chain: Check from address native balance
        alt Insufficient gas
            WalletSvr->>DB: Mark as needing fee deposit
            Note right of WalletSvr: Wait for next DepositFeeTask
        else Gas sufficient
            WalletSvr->>Chain: Build → Sign → Broadcast
            WalletSvr->>DB: Update status to broadcasted
        end
    end

    Note over WalletSvr,DB: ==================== Dependency Chain ====================

    rect rgb(245, 245, 255)
        Note over WalletSvr,DB: CollectTask: EOA → Collect wallet<br/>If gas insufficient → mark as todo<br/>↓<br/>DepositFeeTask: Fee wallet → EOA (deposit gas)<br/>After block confirmed → mark as done<br/>↓<br/>Next CollectTask: only collects when fee status is done<br/>↓<br/>AllocateTask: Collect wallet → Fee/Withdraw/Cold<br/>↓<br/>SendTxTask: unified sign & broadcast
    end
```

## Dependency Chain

```
EOA balance meets threshold → CollectTask detects gas shortage → Mark as todo
                                                                       ↓
                                                          DepositFeeTask sends gas from Fee wallet
                                                                       ↓
                                                          Block confirmed → Mark as done
                                                                       ↓
                                                          Next CollectTask retries collect → Collect wallet receives funds
                                                                                                         ↓
                                                                               AllocateTask distributes from Collect to each wallet
```

## Key Notes

| Step | Description |
|------|-------------|
| Collect prerequisite | Only EOA addresses with fee deposited (or not needed) participate in collection |
| Gas check | Before collecting SPL token, checks if native token is enough for gas |
| Fee deposit multiplier | Deposits multiple rounds of gas to reduce frequency |
| Allocate dedup | Checks for recent pending tx with same route to avoid duplicates |
| SendTxTask pre-check | Re-checks gas before signing, marks as todo if insufficient |
