# LedgerMind - 分布式智能财务平台

> 高可用、事件驱动的分布式智能财务平台，支持Crypto/Fiat混合资产管理

## 🎯 项目概览

LedgerMind是一个企业级财务管理系统，专为处理传统资产和加密货币混合场景而设计。系统采用微服务架构，使用Go、Python和Next.js技术栈，实现了高并发、强一致性的财务核心能力。

### 核心特性

- ✅ **复式记账法** - 严格遵循Double-Entry Bookkeeping，所有交易有借必有贷
- ✅ **乐观锁机制** - 使用版本号防止高并发场景下的余额超扣
- ✅ **幂等性保证** - Reference ID机制防止重复提交
- ✅ **Web3集成** - 以太坊链监听，支持链上充值（12区块确认）
- ✅ **AI智能查询** - 自然语言转SQL，只读权限保证数据安全
- ✅ **强一致性** - PostgreSQL ACID事务保证数据正确性

## 🏗️ 系统架构

```
┌─────────────┐
│  Next.js    │  前端应用 (Port 3000)
│  Frontend   │
└──────┬──────┘
       │
       ├──────────────────────────────┐
       │                              │
┌──────▼──────┐              ┌───────▼────────┐
│  Ledger     │              │   AI Engine    │
│  Core (Go)  │◄─────────────│   (Python)     │
│  Port 8080  │              │   Port 8000    │
└──────┬──────┘              └───────┬────────┘
       │                             │
       │         ┌──────────┐        │
       └────────►│PostgreSQL│◄───────┘
       │         │  & Redis │        │
       │         └──────────┘        │
┌──────▼──────┐                      │
│   Chain     │                      │
│   Indexer   │──────────────────────┘
│   (Go)      │
└─────────────┘
```

## 📦 技术栈

| 组件 | 技术 | 版本 | 说明 |
|------|------|------|------|
| **后端核心** | Go | 1.23+ | 高并发记账引擎 |
| **AI服务** | Python | 3.10+ | Text-to-SQL智能查询 |
| **前端** | Next.js | 14 | App Router + SSR |
| **数据库** | PostgreSQL | 15 | ACID事务保证 |
| **缓存** | Redis | 7 | 分布式锁 |
| **框架** | Echo + FastAPI | - | 高性能Web框架 |
| **区块链** | go-ethereum | - | 以太坊RPC客户端 |

## 🚀 快速启动

### 前置要求

- Docker & Docker Compose v2.x
- (可选) Go 1.23+, Python 3.10+, Node.js 18+

### 方式一：Docker Compose（推荐）

```bash
# 1. 克隆项目
cd LedgerMind

# 2. 启动所有服务
make run
# 或
docker-compose up -d

# 3. 查看日志
make logs

# 4. 访问服务
# - 前端: http://localhost:3000
# - Ledger API: http://localhost:8080
# - AI API: http://localhost:8000
```

### 方式二：本地开发

```bash
# 启动基础设施
docker-compose up -d postgres redis

# 启动Ledger Core
cd services/ledger-core
go mod download
go run cmd/main.go

# 启动AI Engine
cd services/ai-engine
pip install -r requirements.txt
uvicorn app.main:app --reload --port 8000

# 启动Web Frontend
cd services/web-frontend
npm install
npm run dev
```

## 📖 API文档

### Ledger Core API (Port 8080)

#### 1. 健康检查
```bash
GET /api/v1/health
```

#### 2. 查询账户
```bash
GET /api/v1/accounts/{id}
GET /api/v1/users/{user_id}/accounts
```

#### 3. 执行转账
```bash
POST /api/v1/transfers
Content-Type: application/json

{
  "reference_id": "unique-uuid",
  "from_account": "uuid",
  "to_account": "uuid",
  "amount": 1000000000000000000,
  "description": "Transfer description"
}
```

#### 4. 查询交易
```bash
GET /api/v1/transactions/{id}
```

### AI Engine API (Port 8000)

#### 1. 自然语言查询
```bash
POST /api/v1/query
Content-Type: application/json

{
  "query": "查询余额最高的5个账户"
}
```

#### 2. 获取数据库Schema
```bash
GET /api/v1/schema
```

## 🧪 测试示例

### 1. 测试转账功能

```bash
# 测试Alice转账给Bob
curl -X POST http://localhost:8080/api/v1/transfers \
  -H "Content-Type: application/json" \
  -d '{
    "reference_id": "test-transfer-001",
    "from_account": "20000000-0000-0000-0000-000000000001",
    "to_account": "20000000-0000-0000-0000-000000000002",
    "amount": 1000000000000000000,
    "description": "Test transfer"
  }'
```

### 2. 测试AI查询

```bash
curl -X POST http://localhost:8000/api/v1/query \
  -H "Content-Type: application/json" \
  -d '{
    "query": "查询所有账户"
  }'
```

## 🔐 安全设计

### 1. 金额精度保护
- **问题**: 浮点数精度丢失导致账目不准
- **方案**: 使用BIGINT存储最小单位（分/Wei），禁用Float/Double

### 2. 并发超扣防护
- **问题**: 高并发场景下可能扣成负数
- **方案**: 乐观锁（版本号）+ CAS机制

### 3. 重复提交防护
- **问题**: 网络重试导致重复扣款
- **方案**: Reference ID幂等性键 + 数据库唯一索引

### 4. Web3安全确认
- **问题**: 区块链分叉导致假充值
- **方案**: 12区块确认机制，只处理安全区块

### 5. AI查询安全
- **问题**: AI生成恶意SQL
- **方案**: 只读数据库用户 + SQL关键词过滤 + LIMIT限制

## 📊 数据库设计

### 核心表结构

#### accounts - 账户表
```sql
- id: UUID (主键)
- user_id: UUID (用户ID)
- name: VARCHAR (账户名称)
- currency: VARCHAR (币种)
- type: VARCHAR (账户类型: ASSET/LIABILITY/EQUITY)
- balance: BIGINT (余额，单位：分/Wei)
- version: BIGINT (乐观锁版本号)
```

#### transactions - 交易表
```sql
- id: UUID (主键)
- reference_id: VARCHAR (幂等性键，唯一索引)
- description: TEXT (描述)
- status: VARCHAR (状态)
- created_at: TIMESTAMP
```

#### entries - 分录表
```sql
- id: UUID (主键)
- transaction_id: UUID (交易ID)
- account_id: UUID (账户ID)
- direction: VARCHAR (方向: DEBIT/CREDIT)
- amount: BIGINT (金额，必须为正数)
- created_at: TIMESTAMP
```

## 🎓 技术亮点（面试要点）

### 1. 为什么不用Float存金额？
浮点数在计算机中是近似值（IEEE 754），多次运算会产生精度丢失。例如 0.1 + 0.2 ≠ 0.3。金融系统必须保证1分钱都不差，所以使用BIGINT存储最小单位。

### 2. 如何抗住高并发？
- **读写分离**: PostgreSQL主从架构，读操作走从库
- **乐观锁**: 版本号机制，无需加锁即可防止并发冲突
- **缓存热点**: Redis缓存高频访问的账户余额
- **消息队列**: (可选) Kafka对非实时记账请求进行削峰填谷

### 3. 如何防止Web3假充值？
实现"12区块确认"机制。只有当交易被打包进区块，且该区块后面又接了12个新区块后，我们才认为它是不可回滚的，才会入账。

### 4. AI生成SQL怎么保证安全？
三层防护：
1. **物理隔离**: 使用只读数据库用户，无法执行UPDATE/DELETE
2. **代码审计**: 检查SQL是否包含危险关键词
3. **结果限制**: 自动添加LIMIT，防止数据泄露

## 📁 项目结构

```
LedgerMind/
├── docker-compose.yml          # Docker编排
├── Makefile                    # 快捷命令
├── deploy/
│   └── postgres/init.sql       # 数据库初始化
├── services/
│   ├── ledger-core/           # Go核心记账服务
│   │   ├── cmd/               # 入口
│   │   ├── internal/          # 业务逻辑
│   │   │   ├── domain/        # 领域模型
│   │   │   ├── repository/    # 数据访问
│   │   │   ├── usecase/       # 业务用例
│   │   │   └── handler/       # HTTP处理
│   │   └── pkg/               # 工具包
│   ├── chain-indexer/         # Go区块链监听服务
│   ├── ai-engine/             # Python AI服务
│   │   └── app/
│   │       ├── main.py        # FastAPI入口
│   │       ├── database.py    # 数据库客户端
│   │       └── sql_agent.py   # SQL代理
│   └── web-frontend/          # Next.js前端
│       ├── app/               # 页面路由
│       └── components/        # UI组件
└── README.md
```

## 🛠️ 常用命令

```bash
# 启动所有服务
make run

# 停止所有服务
make stop

# 查看日志
make logs

# 清理所有数据（危险！）
make clean

# 重新构建
make build

# 单独开发某个服务
make dev-ledger   # Ledger Core
make dev-ai       # AI Engine
make dev-web      # Web Frontend
```

## 🐛 故障排查

### 问题1: 数据库连接失败
```bash
# 检查PostgreSQL是否运行
docker ps | grep postgres

# 查看数据库日志
docker logs ledgermind-db
```

### 问题2: AI服务无法连接数据库
确保使用只读用户连接：
```
DATABASE_URL=postgresql://ledgermind_readonly:readonly_secret@postgres:5432/ledgermind
```

### 问题3: 前端无法访问API
检查环境变量：
```bash
NEXT_PUBLIC_LEDGER_API=http://localhost:8080
NEXT_PUBLIC_AI_API=http://localhost:8000
```

## 📝 待办事项

- [ ] 集成真实的LLM（OpenAI GPT-4 / vLLM）
- [ ] 实现用户认证（JWT）
- [ ] 添加API限流
- [ ] 实现读写分离
- [ ] 集成Kafka消息队列
- [ ] 添加监控告警（Prometheus + Grafana）
- [ ] 完善单元测试和集成测试

## 📄 许可证

MIT License

## 👨‍💻 作者

CyrusQian - 2025

---

**注意**: 本项目为演示项目，生产环境使用需要进一步完善安全机制、监控告警等功能。
