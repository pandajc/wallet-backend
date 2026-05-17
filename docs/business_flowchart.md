# Business Flowchart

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
