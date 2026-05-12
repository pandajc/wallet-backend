# Withdraw Flow

```mermaid
sequenceDiagram
    participant Client as Client
    participant WalletSvr as Wallet-SVR
    participant SignSvr as Sign-SVR
    participant Chain as Blockchain(RPC)
    participant DB as Database

    Note over Client,Chain: ========== Phase 1: User Initiates Withdrawal ==========

    Client->>WalletSvr: Withdraw request

    WalletSvr->>DB: Look up user address
    WalletSvr->>DB: Query user balance

    alt Insufficient balance
        WalletSvr-->>Client: Error
    end

    WalletSvr->>DB: Begin transaction
    rect rgb(255, 245, 230)
        Note over WalletSvr,DB: Lock balance
        WalletSvr->>DB: Decrease available balance<br/>Increase locked balance
    end
    WalletSvr->>DB: Create unsigned transaction record
    DB-->>WalletSvr: Commit
    WalletSvr-->>Client: Success

    Note over WalletSvr,Chain: ========== Phase 2: Sign & Broadcast ==========

    WalletSvr->>DB: Query unsigned transactions

    loop For each transaction
        WalletSvr->>Chain: Get account nonce
        WalletSvr->>Chain: Build raw transaction
        WalletSvr->>SignSvr: Request signature
        SignSvr-->>WalletSvr: Signed transaction
        WalletSvr->>Chain: Broadcast transaction
        Chain-->>WalletSvr: txHash
        WalletSvr->>DB: Update status to broadcasted
    end

    Note over WalletSvr,Chain: ========== Phase 3: Block Confirmation ==========

    WalletSvr->>Chain: Scan block, detect transaction
    WalletSvr->>DB: Look up from/to address types

    Note right of WalletSvr: Detected as Withdraw

    WalletSvr->>Chain: Get transaction receipt
    Chain-->>WalletSvr: Confirmation result

    WalletSvr->>DB: Begin transaction
    WalletSvr->>DB: Update raw_tx status
    WalletSvr->>DB: Insert transaction record

    alt On-chain success
        rect rgb(230, 255, 230)
            WalletSvr->>DB: Decrease locked balance
        end
    else On-chain failure
        rect rgb(255, 230, 230)
            WalletSvr->>DB: Rollback locked balance to available
        end
    end

    DB-->>WalletSvr: Commit
```

## Key Notes

| Step | Description |
|------|-------------|
| Balance locking | Locks balance on request to prevent over-withdrawal |
| Async signing | Transactions are picked up by SendTxTask, signed via Sign-SVR, then broadcast |
| Withdraw wallet | Actual on-chain transfer is from withdraw wallet, linked to user via addressID |
| Success/Failure | Success → decrease locked balance; Failure → rollback locked to available |
