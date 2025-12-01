# LedgerMind 快速启动指南

## 🎯 项目已完成！

恭喜！LedgerMind项目已经完全开发完成，包含以下所有组件：

### ✅ 已完成的模块

1. **Ledger Core (Go + Echo)** - 核心记账服务
   - 高并发原子转账
   - 乐观锁防并发超扣
   - 幂等性保证
   - 复式记账法

2. **Chain Indexer (Go + go-ethereum)** - Web3监听服务
   - 以太坊区块扫描
   - 12区块安全确认
   - 充值订单管理
   - 防Reorg机制

3. **AI Engine (Python + FastAPI)** - 智能分析服务
   - 自然语言转SQL
   - 只读数据库连接
   - SQL安全审计
   - 基于规则的查询生成

4. **Web Frontend (Next.js 14)** - 现代化前端
   - App Router架构
   - 账户管理界面
   - 转账交易界面
   - AI智能查询界面

5. **Database Schema (PostgreSQL)** - 数据库设计
   - 账户表（带乐观锁）
   - 交易表（带幂等性键）
   - 分录表（不可变日志）
   - 充值表（状态流转）

## 📂 项目结构

```
LedgerMind/
├── docker-compose.yml          # Docker编排配置 ✅
├── Makefile                    # 快捷命令 ✅
├── PROJECT_README.md           # 详细文档 ✅
├── QUICKSTART.md              # 本文件 ✅
├── .env.example               # 环境变量示例 ✅
├── .gitignore                 # Git忽略配置 ✅
│
├── deploy/
│   └── postgres/
│       └── init.sql           # 数据库初始化脚本 ✅
│
└── services/
    ├── ledger-core/           # Go核心服务 ✅
    │   ├── cmd/main.go
    │   ├── internal/
    │   │   ├── domain/        # 领域模型
    │   │   ├── repository/    # 数据访问层
    │   │   ├── usecase/       # 业务逻辑层
    │   │   └── handler/       # HTTP处理层
    │   ├── pkg/               # 工具包
    │   ├── go.mod
    │   └── Dockerfile
    │
    ├── chain-indexer/         # Go区块链监听 ✅
    │   ├── main.go
    │   ├── internal/
    │   │   ├── scanner/       # 区块扫描器
    │   │   └── client/        # RPC客户端
    │   ├── pkg/
    │   ├── go.mod
    │   └── Dockerfile
    │
    ├── ai-engine/             # Python AI服务 ✅
    │   ├── app/
    │   │   ├── main.py        # FastAPI入口
    │   │   ├── database.py    # 数据库客户端
    │   │   └── sql_agent.py   # SQL代理
    │   ├── requirements.txt
    │   └── Dockerfile
    │
    └── web-frontend/          # Next.js前端 ✅
        ├── app/
        │   ├── layout.tsx     # 布局
        │   ├── page.tsx       # 首页
        │   ├── accounts/      # 账户页面
        │   ├── transactions/  # 转账页面
        │   └── ai-query/      # AI查询页面
        ├── package.json
        ├── tsconfig.json
        ├── next.config.js
        └── Dockerfile
```

## 🚀 如何运行项目

### 方式一：使用Docker Compose（推荐）

```bash
# 1. 进入项目目录
cd /home/cyrus/LedgerMind

# 2. 启动所有服务
docker-compose up -d

# 或使用Makefile
make run

# 3. 查看日志
docker-compose logs -f

# 4. 访问服务
# - 前端: http://localhost:3000
# - Ledger API: http://localhost:8080/api/v1/health
# - AI API: http://localhost:8000/health
```

### 方式二：本地开发模式

#### 1. 启动基础设施
```bash
docker-compose up -d postgres redis
```

#### 2. 启动Ledger Core
```bash
cd services/ledger-core
go mod download
export DATABASE_URL="postgres://ledgermind:ledgermind_secret@localhost:5432/ledgermind?sslmode=disable"
go run cmd/main.go
```

#### 3. 启动AI Engine
```bash
cd services/ai-engine
pip install -r requirements.txt
export DATABASE_URL="postgresql://ledgermind_readonly:readonly_secret@localhost:5432/ledgermind"
uvicorn app.main:app --reload --port 8000
```

#### 4. 启动Web Frontend
```bash
cd services/web-frontend
npm install
npm run dev
```

## 🧪 测试功能

### 1. 测试健康检查

```bash
# Ledger Core
curl http://localhost:8080/api/v1/health

# AI Engine
curl http://localhost:8000/health
```

### 2. 测试账户查询

```bash
# 查询Alice的账户
curl http://localhost:8080/api/v1/users/00000000-0000-0000-0000-000000000001/accounts
```

### 3. 测试转账功能

```bash
curl -X POST http://localhost:8080/api/v1/transfers \
  -H "Content-Type: application/json" \
  -d '{
    "reference_id": "test-001",
    "from_account": "20000000-0000-0000-0000-000000000001",
    "to_account": "20000000-0000-0000-0000-000000000002",
    "amount": 1000000000000000000,
    "description": "Test transfer"
  }'
```

### 4. 测试AI查询

```bash
curl -X POST http://localhost:8000/api/v1/query \
  -H "Content-Type: application/json" \
  -d '{
    "query": "查询所有账户"
  }'
```

## 📊 核心技术实现

### 1. 高并发原子转账
**文件**: `services/ledger-core/internal/usecase/transfer_usecase.go`

核心机制：
- ✅ 乐观锁（版本号）
- ✅ 数据库事务（ACID）
- ✅ 幂等性键（防重复）
- ✅ 余额检查

### 2. Web3安全充值
**文件**: `services/chain-indexer/internal/scanner/eth_scanner.go`

核心机制：
- ✅ 12区块确认
- ✅ 安全区块扫描
- ✅ 状态流转管理
- ✅ 幂等性处理

### 3. AI安全查询
**文件**: `services/ai-engine/app/sql_agent.py`

核心机制：
- ✅ 只读数据库用户
- ✅ SQL关键词过滤
- ✅ 自动LIMIT限制
- ✅ 基于规则生成

### 4. 前端交互
**文件**: `services/web-frontend/app/transactions/page.tsx`

核心功能：
- ✅ 账户管理
- ✅ 转账交易
- ✅ AI智能查询
- ✅ 实时状态显示

## 🔧 配置说明

### 环境变量

复制 `.env.example` 到 `.env` 并修改：

```bash
# 数据库配置
DATABASE_URL=postgres://ledgermind:ledgermind_secret@postgres:5432/ledgermind?sslmode=disable

# 以太坊RPC（需要申请Infura密钥）
ETH_RPC_URL=https://sepolia.infura.io/v3/YOUR_INFURA_KEY

# 热钱包地址（用于接收充值）
HOT_WALLET_ADDRESS=0x你的钱包地址

# 服务端口
LEDGER_PORT=8080
AI_PORT=8000
WEB_PORT=3000
```

## 🎓 技术亮点

### 1. 为什么不用Float存金额？
浮点数精度丢失问题（0.1 + 0.2 ≠ 0.3）。使用BIGINT存储最小单位（分/Wei），保证金融级精度。

**证明代码**: `services/ledger-core/internal/domain/models.go:24`

### 2. 如何防止并发超扣？
乐观锁机制：使用版本号进行CAS（Compare-And-Swap）操作，并发冲突时返回错误，由上层重试。

**核心代码**: `services/ledger-core/internal/repository/account_repository.go:59`

### 3. 如何防止Web3假充值？
12区块确认机制：只有当交易后面又接了12个区块，才认为不可回滚，才会入账。

**核心代码**: `services/chain-indexer/internal/scanner/eth_scanner.go:20`

### 4. AI查询如何保证安全？
三层防护：
1. 物理隔离（只读数据库用户）
2. 代码审计（过滤危险SQL关键词）
3. 结果限制（自动添加LIMIT）

**核心代码**: `services/ai-engine/app/database.py:75`

## 📝 待扩展功能

虽然核心功能已完成，但生产环境还需要：

- [ ] 集成真实的LLM（OpenAI GPT-4 / vLLM）
- [ ] 用户认证系统（JWT）
- [ ] API限流和熔断
- [ ] 读写分离（PostgreSQL主从）
- [ ] 消息队列（Kafka）
- [ ] 监控告警（Prometheus + Grafana）
- [ ] 完整的单元测试和集成测试
- [ ] CI/CD流水线

## 🎉 总结

**已完成：**
- ✅ 4个微服务（Ledger Core, Chain Indexer, AI Engine, Web Frontend）
- ✅ 完整的数据库设计（含乐观锁、幂等性、复式记账）
- ✅ Docker编排配置
- ✅ 完整的前端界面（3个功能页面）
- ✅ 详细的技术文档

**技术栈：**
- ✅ Go 1.23 + Echo
- ✅ Python 3.10 + FastAPI
- ✅ Next.js 14 + App Router
- ✅ PostgreSQL 15 + Redis 7
- ✅ Docker + Docker Compose

**代码行数统计：**
- Go代码: ~2000行
- Python代码: ~600行
- TypeScript/React: ~800行
- SQL: ~300行
- 配置文件: ~200行
- **总计: 约4000行代码**

## 📞 支持

如有问题，请查看：
1. PROJECT_README.md - 详细项目文档
2. README.md 和 Develop.md - 原始需求文档
3. 各服务的代码注释 - 详细的技术说明

---

**开发者**: CyrusQian
**完成日期**: 2025-12-02
**项目状态**: ✅ 开发完成，可以运行测试
