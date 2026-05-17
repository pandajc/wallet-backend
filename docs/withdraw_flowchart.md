# Withdraw Flowchart

```mermaid
flowchart TD
    A[User requests withdrawal] --> B{Balance sufficient?}
    B -- No --> C[Return insufficient balance error]
    B -- Yes --> D[Lock balance]
    D --> E[Create pending transaction]

    E --> F[SendTxTask picks up transaction]
    F --> G{Gas sufficient?}
    G -- No --> H[Mark as needing fee deposit]
    H --> I[Wait for DepositFeeTask]
    I --> F
    G -- Yes --> J[Build → Sign → Broadcast transaction]

    J --> K[System scans block, detects transaction]
    K --> L{On-chain result}

    L -- Success --> M[Decrease locked balance]
    M --> N[Transaction complete]

    L -- Failed --> O[Rollback locked → available balance]
    O --> P[Transaction failed, balance restored]
```
