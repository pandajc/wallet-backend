# Collect, Fee Deposit & Allocate Flowchart

```mermaid
flowchart TD
    subgraph CollectTask
        A[Scan EOA addresses] --> B{Balance above threshold?}
        B -- No --> C[Skip]
        B -- Yes --> D{Native token or SPL token?}

        D -- Native --> E[Collect amount, reserve threshold]
        D -- Token --> F{Gas sufficient?}
        F -- No --> G[Mark as needing fee deposit]
        F -- Yes --> H[Collect full token balance]

        E --> I[Create unsigned tx: EOA → Collect wallet]
        H --> I
    end

    subgraph DepositFeeTask
        J[Query addresses needing fee] --> K[Create unsigned tx: Fee wallet → EOA]
        K --> L[Deposit multiple rounds of gas]
    end

    subgraph AllocateTask
        M[Query Collect wallet balances] --> N{Balance above allocation threshold?}
        N -- No --> O[Skip]
        N -- Yes --> P{Recent pending tx with same route?}
        P -- Yes --> O
        P -- No --> Q[Calculate amount by ratio]
        Q --> R[Create unsigned tx: Collect → Fee / Withdraw / Cold]
    end

    subgraph SendTxTask
        S[Query unsigned transactions] --> T{Gas sufficient?}
        T -- No --> U[Mark as needing fee deposit]
        T -- Yes --> V[Build → Sign → Broadcast]
        V --> W[Update status to broadcasted]
    end

    G -.-> J
    L -.-> B
    I -.-> S
    K -.-> S
    R -.-> S
```
