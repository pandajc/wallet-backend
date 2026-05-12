# Deposit Flow

```mermaid
sequenceDiagram
    participant WalletSvr as Wallet-SVR
    participant Chain as Blockchain(RPC)
    participant MQ as Local Queue
    participant DB as Database
    participant DLQ as Dead Letter Queue

    Note over WalletSvr,DLQ: ========== Phase 1: Block Scanning ==========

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

    Note over WalletSvr,DLQ: ========== Phase 2: Transaction Processing ==========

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

    Note over WalletSvr,DLQ: ========== Phase 3: Persist (Deposit Branch) ==========

    MQ->>WalletSvr: Consume persistence task
    WalletSvr->>DB: Begin transaction

    WalletSvr->>DB: Insert transaction record

    rect rgb(230, 255, 230)
        Note over WalletSvr,DB: Upsert balance<br/>Insert or add amount on conflict
        WalletSvr->>DB: Update balance_tab
    end

    DB-->>WalletSvr: Commit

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
| Bloom filter | Quickly filters out irrelevant transactions during block scanning |
| Confirmation depth | Only processes blocks beyond the confirmation threshold |
| Deposit detection | from is external, to is a system address |
| Balance update | Atomic upsert — inserts new record or increments existing balance |
| Retry | Retries with exponential backoff on failure, then dead letter queue |
