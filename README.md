# LedgerMind

> A high-availability, event-driven distributed intelligent financial platform supporting Crypto/Fiat hybrid asset management with double-entry bookkeeping, optimistic locking, and AI-powered query capabilities.

[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8?logo=go)](https://golang.org/)
[![Python Version](https://img.shields.io/badge/Python-3.10+-3776AB?logo=python)](https://www.python.org/)
[![Next.js](https://img.shields.io/badge/Next.js-14-000000?logo=next.js)](https://nextjs.org/)
[![PostgreSQL](https://img.shields.io/badge/PostgreSQL-15-336791?logo=postgresql)](https://www.postgresql.org/)

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Core Features](#core-features)
- [Technology Stack](#technology-stack)
- [Project Structure](#project-structure)
- [Quick Start](#quick-start)
- [API Documentation](#api-documentation)
- [Security Design](#security-design)
- [Development](#development)
- [Testing](#testing)
- [Contributing](#contributing)

## Overview

**LedgerMind** is a modern financial platform designed to solve the challenges of managing mixed Crypto/Fiat assets in traditional SaaS financial systems. Built with microservices architecture, it provides:

- **Financial Accuracy**: Double-entry bookkeeping system using BIGINT for precision (avoiding floating-point errors)
- **High Concurrency**: Optimistic locking with version control to prevent overselling
- **Blockchain Integration**: Safe deposit detection with 12-block confirmation mechanism
- **AI-Powered Analytics**: Natural language to SQL conversion with security constraints
- **Strong Consistency**: PostgreSQL ACID transactions ensuring financial data integrity

### Business Use Cases

1. **Multi-Currency Asset Management**: Manage both cryptocurrency (ETH, USDT) and fiat currencies in a unified ledger
2. **Atomic Transfers**: High-concurrency transfer operations with idempotency guarantees
3. **Web3 Deposit Monitoring**: Automated Ethereum deposit detection with reorg protection
4. **Intelligent Reporting**: Query financial data using natural language (e.g., "Show all transactions this month")

## Architecture

```
┌─────────────────────────────────────────────────────────────────┐
│                          Client Layer                            │
│                     (Web Frontend / Mobile)                      │
└────────────────────────────┬────────────────────────────────────┘
                             │ HTTP/REST
┌────────────────────────────┴────────────────────────────────────┐
│                       API Gateway Layer                          │
│                   (Nginx / Load Balancer)                        │
└───┬─────────────────────┬───────────────────┬────────────────────┘
    │                     │                   │
    │ HTTP                │ HTTP              │ Internal Call
    ▼                     ▼                   ▼
┌─────────────────┐  ┌─────────────────┐  ┌──────────────────────┐
│  Ledger Core    │  │   AI Engine     │  │   Chain Indexer      │
│  (Go + Echo)    │  │ (Python+FastAPI)│  │  (Go + go-ethereum)  │
│                 │  │                 │  │                      │
│ • Transfers     │  │ • Text-to-SQL   │  │ • Block Scanning     │
│ • Accounting    │  │ • Query Gen     │  │ • Deposit Detection  │
│ • Idempotency   │  │ • Safety Check  │  │ • 12-Block Confirm   │
└────────┬────────┘  └────────┬────────┘  └──────────┬───────────┘
         │                    │ (Read-Only)           │
         │ Read/Write         │                       │ Read/Write
         ▼                    ▼                       ▼
┌─────────────────────────────────────────────────────────────────┐
│                    Data Persistence Layer                        │
│  ┌──────────────────────┐          ┌────────────────────────┐   │
│  │  PostgreSQL 15       │          │     Redis 7            │   │
│  │  • Accounts (Lock)   │          │  • Distributed Lock    │   │
│  │  • Transactions      │          │  • Cache Layer         │   │
│  │  • Entries (Immutable)│         │  • Session Store       │   │
│  │  • Deposits          │          └────────────────────────┘   │
│  └──────────────────────┘                                       │
└─────────────────────────────────────────────────────────────────┘
                             ▲
                             │ JSON-RPC
                             │
                    ┌────────┴─────────┐
                    │  Ethereum Network │
                    │   (Sepolia/Mainnet)│
                    └───────────────────┘
```

### Design Philosophy

1. **Strong Consistency**: Prioritize consistency over availability (CP model) for financial operations
2. **Defense in Depth**: Multi-layer security validation (input validation, blockchain confirmation, SQL audit)
3. **Immutable Ledger**: All financial entries are append-only logs that cannot be modified
4. **Observability**: Structured logging for comprehensive monitoring and debugging

## Core Features

### 1. High-Concurrency Atomic Transfers

**Problem**: When 100 concurrent requests attempt to deduct from the same account, how do we prevent overdrafts?

**Solution**: Optimistic locking with version control using CAS (Compare-And-Swap) mechanism.

```go
// Example from internal/repository/account_repository.go:59
func (r *accountRepository) UpdateBalanceWithVersion(
    ctx context.Context,
    id uuid.UUID,
    amount int64,
    oldVersion int64,
) error {
    result := r.db.WithContext(ctx).
        Model(&domain.Account{}).
        Where("id = ? AND version = ? AND (balance + ?) >= 0",
              id, oldVersion, amount).
        Updates(map[string]interface{}{
            "balance": gorm.Expr("balance + ?", amount),
            "version": gorm.Expr("version + 1"),
        })

    if result.RowsAffected == 0 {
        return domain.ErrConcurrentConflict // Retry required
    }
    return nil
}
```

**Key Points**:
- Uses database-level version checking
- Prevents concurrent balance overdrafts
- Returns conflict error for client-side retry logic

### 2. Idempotency Guarantee

**Problem**: Network timeout causes client to retry - how to prevent duplicate transactions?

**Solution**: Unique `reference_id` constraint with transaction-level checks.

```go
// Example from internal/usecase/transfer_usecase.go
func (u *transferUseCase) Transfer(ctx context.Context, req TransferRequest) error {
    // Check if reference_id already exists (idempotency)
    existing, _ := u.txRepo.GetByReferenceID(ctx, req.ReferenceID)
    if existing != nil {
        return nil // Already processed, return success
    }

    // Proceed with transfer logic...
}
```

### 3. Web3 Safe Deposit Detection

**Problem**: Blockchain reorganization (reorg) can invalidate recent transactions.

**Solution**: 12-block confirmation mechanism before crediting accounts.

```go
// Example from internal/scanner/eth_scanner.go:20
const SafeBlockDepth = 12

func (s *EthScanner) Scan(ctx context.Context) error {
    latestBlock := s.client.GetLatestBlockNumber()
    safeBlock := latestBlock - SafeBlockDepth

    // Only process transactions with 12+ confirmations
    for block := lastScanned + 1; block <= safeBlock; block++ {
        s.processBlock(ctx, block)
    }
}
```

**Workflow**:
1. Monitor Ethereum network for deposit transactions
2. Wait for 12 block confirmations (~3 minutes)
3. Verify transaction is to platform hot wallet
4. Call Ledger Core API to credit user account
5. Update scanner state with processed block number

### 4. AI-Powered Query with Security

**Problem**: Allowing AI to generate SQL queries poses security risks (SQL injection, data deletion).

**Solution**: Three-layer defense mechanism.

```python
# Example from app/database.py:75
def _validate_sql_safety(self, sql: str) -> None:
    """Layer 2: Code-level SQL validation"""
    sql_upper = sql.upper()
    forbidden_keywords = [
        'DELETE', 'UPDATE', 'INSERT', 'DROP', 'ALTER',
        'TRUNCATE', 'CREATE', 'GRANT', 'REVOKE', 'EXEC'
    ]
    for keyword in forbidden_keywords:
        if keyword in sql_upper:
            raise ValueError(f"SQL contains forbidden keyword: {keyword}")

    # Layer 3: Enforce result limit
    if 'LIMIT' not in sql_upper:
        sql += ' LIMIT 1000'
```

**Three Layers**:
1. **Physical Isolation**: AI service uses read-only database user
2. **Code Audit**: Filter dangerous SQL keywords before execution
3. **Result Limit**: Automatically append LIMIT clause to prevent large data dumps

### 5. Double-Entry Bookkeeping

Every transaction creates balanced debit/credit entries:

```sql
-- Example: Transfer $100 from Alice to Bob
INSERT INTO entries (transaction_id, account_id, direction, amount) VALUES
  ('tx-001', 'alice-account', 'DEBIT',  10000000000000000000), -- Debit Alice
  ('tx-001', 'bob-account',   'CREDIT', 10000000000000000000); -- Credit Bob
```

**Invariant**: `SUM(DEBIT) = SUM(CREDIT)` for every transaction

## Technology Stack

| Component | Technology | Version | Purpose |
|-----------|-----------|---------|---------|
| **Backend Core** | Go + Echo | 1.23+ / v4 | High-performance concurrent operations |
| **AI Service** | Python + FastAPI | 3.10+ | Text-to-SQL with security validation |
| **Blockchain Indexer** | Go + go-ethereum | 1.23+ / v1.13 | Ethereum block scanning |
| **Frontend** | Next.js (App Router) | 14 | Server-side rendering with React |
| **Database** | PostgreSQL | 15-alpine | ACID transactions, JSONB support |
| **Cache** | Redis | 7-alpine | Distributed locking, session store |
| **Infrastructure** | Docker Compose | v2 | Local development orchestration |

## Project Structure

```
LedgerMind/
├── docker-compose.yml              # Service orchestration
├── Makefile                        # Quick commands (build, run, test)
├── README.md                       # This file
├── .env.example                    # Environment variables template
├── .gitignore                      # Git ignore rules
│
├── deploy/
│   └── postgres/
│       └── init.sql                # Database schema initialization
│
└── services/
    ├── ledger-core/                # Go backend service
    │   ├── cmd/
    │   │   └── main.go             # Application entry point
    │   ├── internal/
    │   │   ├── domain/             # Domain models and errors
    │   │   │   ├── models.go       # Account, Transaction, Entry models
    │   │   │   └── errors.go       # Custom error types
    │   │   ├── repository/         # Data access layer
    │   │   │   ├── account_repository.go
    │   │   │   ├── transaction_repository.go
    │   │   │   └── entry_repository.go
    │   │   ├── usecase/            # Business logic layer
    │   │   │   └── transfer_usecase.go  # Transfer orchestration
    │   │   └── handler/            # HTTP handlers
    │   │       └── handler.go      # Echo route handlers
    │   ├── pkg/
    │   │   ├── database/           # Database connection
    │   │   └── logger/             # Structured logging
    │   ├── go.mod
    │   ├── go.sum
    │   └── Dockerfile
    │
    ├── chain-indexer/              # Blockchain monitoring service
    │   ├── main.go                 # Scanner entry point
    │   ├── internal/
    │   │   ├── scanner/
    │   │   │   └── eth_scanner.go  # Block scanner logic
    │   │   └── client/
    │   │       ├── eth_client.go   # Ethereum RPC client
    │   │       └── ledger_client.go # Ledger API client
    │   ├── pkg/
    │   │   └── database/           # Scanner state persistence
    │   ├── go.mod
    │   ├── go.sum
    │   └── Dockerfile
    │
    ├── ai-engine/                  # AI query service
    │   ├── app/
    │   │   ├── main.py             # FastAPI application
    │   │   ├── database.py         # Read-only DB client
    │   │   └── sql_agent.py        # Rule-based SQL generator
    │   ├── requirements.txt
    │   └── Dockerfile
    │
    └── web-frontend/               # Next.js frontend
        ├── app/
        │   ├── layout.tsx          # Root layout with navigation
        │   ├── page.tsx            # Homepage
        │   ├── accounts/           # Account management page
        │   │   └── page.tsx
        │   ├── transactions/       # Transfer page
        │   │   └── page.tsx
        │   └── ai-query/           # AI query interface
        │       └── page.tsx
        ├── package.json
        ├── tsconfig.json
        ├── next.config.js
        └── Dockerfile
```

## Quick Start

### Prerequisites

- Docker Engine 20.10+
- Docker Compose v2.0+
- (Optional) Go 1.23+, Python 3.10+, Node.js 18+ for local development

### Option 1: Docker Compose (Recommended)

```bash
# 1. Clone the repository
git clone https://github.com/QianCyrus/LedgerMind.git
cd LedgerMind

# 2. Copy environment variables
cp .env.example .env
# Edit .env to configure your Ethereum RPC URL and wallet address

# 3. Start all services
docker-compose up -d

# 4. Check service status
docker-compose ps

# 5. View logs
docker-compose logs -f

# 6. Access services
# - Frontend: http://localhost:3000
# - Ledger API: http://localhost:8080/api/v1/health
# - AI API: http://localhost:8000/health
```

### Option 2: Local Development

#### 1. Start Infrastructure

```bash
docker-compose up -d postgres redis
```

#### 2. Run Ledger Core

```bash
cd services/ledger-core
go mod download
export DATABASE_URL="postgres://ledgermind:ledgermind_secret@localhost:5432/ledgermind?sslmode=disable"
export REDIS_ADDR="localhost:6379"
go run cmd/main.go
# Server starts on http://localhost:8080
```

#### 3. Run AI Engine

```bash
cd services/ai-engine
pip install -r requirements.txt
export DATABASE_URL="postgresql://ledgermind_readonly:readonly_secret@localhost:5432/ledgermind"
uvicorn app.main:app --reload --port 8000
# Server starts on http://localhost:8000
```

#### 4. Run Chain Indexer (Optional)

```bash
cd services/chain-indexer
go mod download
export DATABASE_URL="postgres://ledgermind:ledgermind_secret@localhost:5432/ledgermind?sslmode=disable"
export ETH_RPC_URL="https://sepolia.infura.io/v3/YOUR_INFURA_KEY"
export HOT_WALLET_ADDRESS="0xYourWalletAddress"
go run main.go
```

#### 5. Run Web Frontend

```bash
cd services/web-frontend
npm install
npm run dev
# Server starts on http://localhost:3000
```

## API Documentation

### Ledger Core API (Port 8080)

#### Health Check

```bash
GET /api/v1/health
```

#### List User Accounts

```bash
GET /api/v1/users/{userId}/accounts

# Example
curl http://localhost:8080/api/v1/users/00000000-0000-0000-0000-000000000001/accounts
```

**Response**:
```json
[
  {
    "id": "20000000-0000-0000-0000-000000000001",
    "user_id": "00000000-0000-0000-0000-000000000001",
    "name": "Alice's USD Account",
    "currency": "USD",
    "balance": "100000000000000000000",
    "version": 1
  }
]
```

#### Create Transfer

```bash
POST /api/v1/transfers
Content-Type: application/json

{
  "reference_id": "unique-transfer-id",
  "from_account": "20000000-0000-0000-0000-000000000001",
  "to_account": "20000000-0000-0000-0000-000000000002",
  "amount": "1000000000000000000",
  "description": "Payment for service"
}
```

**Response**:
```json
{
  "transaction_id": "30000000-0000-0000-0000-000000000001",
  "status": "COMMITTED",
  "message": "Transfer successful"
}
```

#### List Transaction Entries

```bash
GET /api/v1/transactions/{transactionId}/entries

# Example
curl http://localhost:8080/api/v1/transactions/30000000-0000-0000-0000-000000000001/entries
```

### AI Engine API (Port 8000)

#### Natural Language Query

```bash
POST /api/v1/query
Content-Type: application/json

{
  "query": "Show all accounts with balance greater than 1000 USD"
}
```

**Response**:
```json
{
  "sql": "SELECT id, name, balance FROM accounts WHERE currency = 'USD' AND balance > 1000000000000000000000 LIMIT 1000;",
  "results": [
    {
      "id": "20000000-0000-0000-0000-000000000001",
      "name": "Alice's USD Account",
      "balance": "100000000000000000000"
    }
  ]
}
```

#### Supported Query Examples

- "Show all accounts"
- "List transactions from yesterday"
- "What is the total balance of all USD accounts?"
- "Show recent deposits"

## Security Design

### 1. Financial Data Integrity

- **BIGINT Storage**: All amounts stored as smallest unit (Wei for crypto, cents for fiat)
- **No Floating Point**: Eliminates precision loss errors (e.g., 0.1 + 0.2 ≠ 0.3)
- **Immutable Entries**: Once written, ledger entries cannot be modified or deleted

### 2. Concurrency Control

- **Optimistic Locking**: Version-based conflict detection prevents race conditions
- **Database Transactions**: ACID properties ensure atomicity of complex operations
- **Idempotency Keys**: Prevents duplicate processing of network-retried requests

### 3. Web3 Security

- **Block Confirmation**: 12-block wait period prevents reorg-based fake deposits
- **Address Validation**: Checksummed address verification before processing
- **Safe Block Scanning**: Only process blocks beyond reorganization depth

### 4. AI Query Safety

- **Read-Only User**: Database permissions restricted to SELECT operations
- **Keyword Filtering**: Blocks dangerous SQL operations (DELETE, UPDATE, DROP)
- **Result Limiting**: Automatic LIMIT clause prevents large data extraction
- **Query Auditing**: All AI-generated queries logged for security review

### 5. Input Validation

- **Schema Validation**: All API requests validated against JSON schemas
- **Amount Validation**: Prevents negative amounts and overflow attacks
- **UUID Validation**: Ensures proper format for all identifiers

## Development

### Code Organization

The project follows **Clean Architecture** principles:

1. **Domain Layer**: Business entities and rules (models, errors)
2. **Repository Layer**: Data access abstraction (GORM wrappers)
3. **Use Case Layer**: Application business logic (transactions, transfers)
4. **Handler Layer**: HTTP/API interface (Echo/FastAPI routes)

### Database Migrations

Database schema is initialized via [deploy/postgres/init.sql](deploy/postgres/init.sql:1). For production, use migration tools like:

- [golang-migrate](https://github.com/golang-migrate/migrate)
- [Alembic](https://alembic.sqlalchemy.org/) (Python)

### Logging

Structured logging using:
- **Go**: Zap logger with JSON output
- **Python**: Uvicorn structured logs

Example:
```go
logger.Info("Transfer created",
    zap.String("transaction_id", tx.ID.String()),
    zap.String("from", req.FromAccount),
    zap.String("to", req.ToAccount),
    zap.Int64("amount", req.Amount),
)
```

## Testing

### Manual API Testing

```bash
# Test account creation
curl -X POST http://localhost:8080/api/v1/accounts \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "00000000-0000-0000-0000-000000000003",
    "name": "Test Account",
    "currency": "USD"
  }'

# Test transfer with idempotency
curl -X POST http://localhost:8080/api/v1/transfers \
  -H "Content-Type: application/json" \
  -d '{
    "reference_id": "test-'$(date +%s)'",
    "from_account": "20000000-0000-0000-0000-000000000001",
    "to_account": "20000000-0000-0000-0000-000000000002",
    "amount": "5000000000000000000",
    "description": "Test transfer"
  }'

# Test AI query
curl -X POST http://localhost:8000/api/v1/query \
  -H "Content-Type: application/json" \
  -d '{
    "query": "查询所有账户余额"
  }'
```

### Pre-seeded Test Data

The database is initialized with test accounts ([deploy/postgres/init.sql](deploy/postgres/init.sql:60)):

- **Alice** (User ID: `00000000-0000-0000-0000-000000000001`)
  - USD Account: 1000 USD
  - ETH Account: 10 ETH
- **Bob** (User ID: `00000000-0000-0000-0000-000000000002`)
  - USD Account: 500 USD
  - ETH Account: 5 ETH

## Contributing

### Development Workflow

1. Fork the repository
2. Create a feature branch: `git checkout -b feature/your-feature`
3. Make changes and add tests
4. Run linters: `go fmt`, `golangci-lint run`, `black .`
5. Commit with conventional commits: `git commit -m "feat: add new feature"`
6. Push and create a pull request

### Code Style

- **Go**: Follow [Effective Go](https://go.dev/doc/effective_go)
- **Python**: PEP 8 compliance (enforced by Black)
- **TypeScript**: ESLint + Prettier configuration

## Roadmap

### Phase 1 (Completed)
- ✅ Core ledger service with double-entry bookkeeping
- ✅ Optimistic locking for concurrent transfers
- ✅ Web3 deposit detection with 12-block confirmation
- ✅ AI query engine with security validation
- ✅ Next.js frontend with account/transfer/query interfaces

### Phase 2 (Future)
- [ ] Integration with OpenAI GPT-4 / local LLM (vLLM)
- [ ] JWT-based authentication system
- [ ] API rate limiting and circuit breaker
- [ ] PostgreSQL read replica setup
- [ ] Kafka message queue for async operations
- [ ] Prometheus + Grafana monitoring
- [ ] Comprehensive unit and integration tests
- [ ] CI/CD pipeline with GitHub Actions

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Acknowledgments

- [Echo Framework](https://echo.labstack.com/) - High performance Go web framework
- [go-ethereum](https://github.com/ethereum/go-ethereum) - Official Go implementation of Ethereum
- [FastAPI](https://fastapi.tiangolo.com/) - Modern Python web framework
- [Next.js](https://nextjs.org/) - React framework for production

## Support

For questions or issues:
- 📧 Email: qian.cyrus@example.com
- 🐛 Issues: [GitHub Issues](https://github.com/QianCyrus/LedgerMind/issues)
- 📖 Documentation: See [QUICKSTART.md](QUICKSTART.md) for detailed guides

---

**Built with ❤️ by CyrusQian**

**Last Updated**: 2025-12-02
