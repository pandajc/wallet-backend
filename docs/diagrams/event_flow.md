# Event Flow

```mermaid
flowchart LR
    subgraph Logic["Business Logic Layer"]
        SC[ChainScannerLogic]
        TL[TransactionLogic]
        IL[InternalLogic]
    end

    subgraph Bus["Event Bus (svcCtx.EventBus)"]
        EB[EventBus.Publish]
    end

    subgraph Bridge["SSE Bridge"]
        BR[SSE Bridge goroutine]
    end

    subgraph SSE["SSE Handler"]
        SH[SseHandler]
        C1[Client 1]
        C2[Client 2]
        C3[Client N]
    end

    subgraph Browser["Browser"]
        B1[Tab 1]
        B2[Tab 2]
        B3[Tab N]
    end

    SC -->|publishEvent| EB
    TL -->|publishEvent| EB
    IL -->|publishEvent| EB
    SC -->|publishScanProgress| EB

    EB -->|Subscribe channel| BR
    BR -->|Publish| SH

    SH -->|fan-out channel| C1
    SH -->|fan-out channel| C2
    SH -->|fan-out channel| C3

    C1 -->|EventSource| B1
    C2 -->|EventSource| B2
    C3 -->|EventSource| B3

    style Logic fill:#1c2128,color:#e0e0e0
    style Bus fill:#1f6feb22,color:#58a6ff
    style Bridge fill:#1c2128,color:#e0e0e0
    style SSE fill:#3fb95022,color:#3fb950
    style Browser fill:#1c2128,color:#e0e0e0
```

# Dashboard Data Flow

```mermaid
flowchart TB
    subgraph Initial["Initial Page Load"]
        REQ1[GET /] --> TMPL[Go Template]
        TMPL --> PAGE[Full HTML Page]
    end

    subgraph Polling["HTTP Polling (htmx)"]
        REQ2["GET /api/status (every 10s)"]
        REQ3["GET /api/wallets (every 15s)"]
        REQ4["GET /api/transactions (every 10s)"]
    end

    subgraph Push["SSE Push"]
        SSE["GET /api/events (long connection)"]
        EVT["EventSource JS"]
    end

    PAGE --> REQ2
    PAGE --> REQ3
    PAGE --> REQ4
    PAGE --> SSE
    SSE --> EVT
    EVT -->|update scan panel| SP[Block Scanning]
    EVT -->|append event line| EL[Events Log]

    REQ2 -->|replace status grid| SG[Service Health]
    REQ3 -->|replace table| WT[Wallets Table]
    REQ4 -->|replace table| TT[Transactions Table]

    style Initial fill:#1c2128,color:#e0e0e0
    style Polling fill:#d2992233,color:#d29922
    style Push fill:#3fb95033,color:#3fb950
```

# Component Dependency

```mermaid
flowchart TB
    subgraph svc["svc.ServiceContext"]
        Config[Config]
        DB[(Database)]
        EB[EventBus]
    end

    subgraph rpc["chainrpc"]
        CR[ChainRpcClient]
        SR[SigRPCClient]
    end

    subgraph logicLayer["logic"]
        BL[BlockLogic]
        BAL[BalanceLogic]
        TL[TransactionLogic]
        CSL[ChainScannerLogic]
        IL[InternalLogic]
    end

    subgraph dash["dashboard"]
        DH[DashboardHandler]
        DS[DashboardServer]
        SSEH[SseHandler]
    end

    svc --> logicLayer
    svc --> dash
    rpc --> logicLayer
    rpc --> dash

    BL --> DH
    BAL --> DH
    TL --> DH
    CR --> DH
    SR --> DH

    EB -->|bridge| SSEH
    SSEH --> DS

    CSL -->|publishEvent| EB
    TL -->|publishEvent| EB
    IL -->|publishEvent| EB

    style svc fill:#1f6feb22,color:#58a6ff
    style rpc fill:#3fb95033,color:#3fb950
    style logicLayer fill:#ffa65733,color:#ffa657
    style dash fill:#bc8cff33,color:#bc8cff
```
