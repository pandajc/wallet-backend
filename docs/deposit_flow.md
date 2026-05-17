# Deposit Flow

```mermaid
sequenceDiagram
    participant User as User Wallet
    participant CEX as CEX Frontend
    participant WalletSvr as Wallet-SVR
    participant Chain as Blockchain(RPC)
    participant MQ as Message Queue
    participant DB as Database
    participant DLQ as Dead Letter Queue

    Note over User,DLQ: ========== Phase 0: Pre-deposit Setup ==========

    User->>CEX: Open deposit page
    CEX->>WalletSvr: Get deposit address
    WalletSvr->>DB: Query user EOA address
    DB-->>WalletSvr: EOA address

    alt Chain is Solana
        WalletSvr->>DB: Query ATA for this owner + token
        alt ATA not exists
            Note right of WalletSvr: Derive ATA locally (no RPC)
            WalletSvr->>WalletSvr: FindAssociatedTokenAddress(owner, mint)
            WalletSvr->>DB: Insert ATA record
        end
        WalletSvr-->>CEX: Return deposit address (ATA)
    else Other chains
        WalletSvr-->>CEX: Return deposit address (EOA)
    end
    CEX-->>User: Show deposit address

    Note over User,DLQ: ========== Phase 0.5: User Transfer ==========

    User->>Chain: Transfer token to deposit address

    Note over User,DLQ: ========== Phase 1: Block Scanning ==========

    WalletSvr->>DB: Query last scanned block height
    DB-->>WalletSvr: lastBlockNum
    WalletSvr->>Chain: Get latest block height
    Chain-->>WalletSvr: latestBlockNum
    WalletSvr->>WalletSvr: Calculate confirmed block range

    loop For each block in range
        WalletSvr->>Chain: Get all transactions in block

        loop For each transaction
            WalletSvr->>WalletSvr: Bloom filter check<br/>match from/to against system addresses
            alt Neither from nor to in system
                Note right of WalletSvr: Skip
            else Matched system address
                WalletSvr->>MQ: Enqueue transaction
            end
        end

        WalletSvr->>DB: Save block record
    end

    Note over User,DLQ: ========== Phase 2: Transaction Processing ==========

    MQ->>WalletSvr: Consume transaction
    WalletSvr->>DB: Look up from/to addresses

    alt from not in system, to in system
        Note right of WalletSvr: Type = Deposit
    else from is withdraw wallet
        Note right of WalletSvr: Type = Withdraw
    else Other internal wallet combinations
        Note right of WalletSvr: Collect / Allocate / Hot-to-Cold etc.
    else Neither in system / Abnormal
        Note right of WalletSvr: Skip
    end

    WalletSvr->>Chain: Get transaction receipt
    Chain-->>WalletSvr: Confirmation status
    WalletSvr->>MQ: Enqueue for persistence

    Note over User,DLQ: ========== Phase 3: Persist (Deposit Branch) ==========

    MQ->>WalletSvr: Consume persistence task
    WalletSvr->>DB: Begin transaction

    WalletSvr->>DB: Insert transaction record

    rect rgb(30, 55, 35)
        Note over WalletSvr,DB: Upsert balance<br/>Insert or add amount on conflict
        WalletSvr->>DB: Update balance_tab
    end

    DB-->>WalletSvr: Commit

    WalletSvr->>CEX: Notify deposit success (optional)

    alt Transaction failed
        WalletSvr->>WalletSvr: Retry with exponential backoff
        alt All retries exhausted
            WalletSvr->>DLQ: Send to dead letter queue
        end
    end
```

## Key Notes

| Step | Description |
|------|-------------|
| InitATA | Solana only — locally derives ATA address via algorithm, no blockchain interaction required |
| Bloom filter | Quickly filters out irrelevant transactions during block scanning |
| Confirmation depth | Only processes blocks beyond the confirmation threshold |
| Deposit detection | from is external, to is a system address |
| Balance update | Atomic upsert — inserts new record or increments existing balance |
| Retry | Retries with exponential backoff on failure, then dead letter queue |
