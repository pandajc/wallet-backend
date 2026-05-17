# Deposit Flowchart

```mermaid
flowchart TD
    A[User opens deposit page] --> B{Chain is Solana?}
    B -- Yes --> C[InitATA — derive deposit address locally]
    B -- No --> D[Return EOA as deposit address]
    C --> E[Return ATA as deposit address]
    D --> F[User transfers token to deposit address]
    E --> F

    F --> G[System scans new blocks]
    G --> H{Transaction matches system address?}
    H -- No --> G
    H -- Yes --> I{Identify transaction type}

    I -- from external, to system --> J[Deposit]
    I -- from withdraw wallet --> K[Withdraw confirmation]
    I -- other internal --> L[Collect / Allocate]

    J --> M{Transaction confirmed?}
    M -- Yes --> N[Credit user balance]
    N --> O[Notify deposit success]
    M -- No --> P[Wait for confirmation]
    P --> G
```
