# **LedgerMind (NexusFlow) 开发实施手册**

**文档状态:** v1.0.0 (Initial Draft)

**架构师:** CyrusQian

**最后更新:** 2025-12-02

**目标环境:** Windows 11 (WSL2 Ubuntu 22.04)

**核心领域:** Fintech, AI Ops, Web3

## **1\. 项目愿景与架构概述 (Executive Summary)**

**LedgerMind** 是一个高可用、事件驱动的**分布式智能财务平台**。它旨在解决传统 SaaS 财务系统无法处理 Crypto/Fiat 混合资产的痛点，并引入本地化部署的大模型 (LLM) 进行财务风控与自然语言交互。

### **1.1 核心设计哲学 (Design Philosophy)**

本项目的开发必须严格遵循以下原则，这也是**面试时的核心技术价值观**：

1. **数据强一致性 (Strong Consistency):** \* 在金融核心模块，牺牲可用性换取一致性（CP 模型）。  
   * 严禁使用浮点数 (Float/Double) 存储金额，必须使用 BigInt (最小单位，如分/Satoshi)。  
   * 严格遵循**复式记账法 (Double-Entry Bookkeeping)**，所有交易必须“有借必有贷，借贷必相等”。  
2. **深度防御 (Defense in Depth):**  
   * 不信任前端输入：所有 API 必须有严格的 Schema 校验。  
   * 不信任区块链：Web3 充值必须经过 6-12 个区块确认防止回滚 (Reorg)。  
   * 不信任 AI：AI 生成的 SQL 必须在只读 (Read-Only) 权限下执行。  
3. **可观测性 (Observability):**  
   * 系统日志必须结构化 (Structured Logging)，便于 ELK 分析。

### **1.2 系统拓扑图 (Architecture Topology)**

graph TD  
    Client\[Web / Mobile App\] \--\> Gateway\[Nginx / API Gateway\]  
      
    subgraph "Core Services"  
        Gateway \--\>|HTTP/gRPC| Ledger\[Module A: Ledger Core (Go)\]  
        Gateway \--\>|HTTP| AI\[Module B: AI Engine (Python)\]  
    end  
      
    subgraph "Worker Services"  
        Indexer\[Module E: Chain Indexer (Go)\] \--\>|RPC Polling| Ethereum\[Sepolia Network\]  
        Indexer \--\>|Internal Call| Ledger  
    end  
      
    subgraph "Data Persistence"  
        Ledger \--\>|ACID Tx| DB\[(PostgreSQL Master)\]  
        AI \--\>|Read Only| DB  
        Ledger \--\>|Lock/Cache| Redis\[(Redis Cluster)\]  
    end

## **2\. 技术栈详细规范 (Tech Stack Specifications)**

| 组件 | 技术选型 | 版本要求 | 选型理由 (面试话术) |
| :---- | :---- | :---- | :---- |
| **Backend (Core)** | **Go** | 1.23+ | 高并发协程模型，适合金融计算；Web3 生态原生支持。 |
| **Backend (AI)** | **Python** | 3.10+ | AI 生态垄断地位，Rich 的 PyTorch/vLLM 支持。 |
| **Web Framework** | **Echo (Go)** / **FastAPI (Py)** | v4 / Latest | 轻量级、高性能，符合微服务拆分原则。 |
| **Frontend** | **Next.js** | v14 (App Router) | 服务端渲染 (SSR) 对 SEO 友好，React 生态成熟。 |
| **Database** | **PostgreSQL** | 15-alpine | 优秀的事务支持 (ACID)，JSONB 支持灵活扩展。 |
| **Cache** | **Redis** | 7-alpine | 分布式锁 (Redlock) 的标准实现方案。 |
| **Infra** | **Docker Compose** | v2.x | 本地环境一致性交付。 |
| **IaC** | **Terraform** | v1.5+ | 基础设施即代码，符合 Finatext 运维标准。 |

## **3\. 数据库设计规范 (Database Schema Design)**

**核心原则:** 必须在数据库层面实施约束 (Constraints)，防止代码 Bug 导致脏数据。

### **3.1 核心 E-R 设计**

* **文件路径:** deploy/postgres/init.sql

#### **A. 账户表 (accounts)**

存储资金的“容器”。

CREATE TABLE accounts (  
    id UUID PRIMARY KEY DEFAULT uuid\_generate\_v4(),  
    name VARCHAR(255) NOT NULL,  
    type VARCHAR(50) NOT NULL CHECK (type IN ('ASSET', 'LIABILITY', 'EQUITY', 'REVENUE', 'EXPENSE')),  
    balance BIGINT DEFAULT 0, \-- 冗余字段，每次分录写入时同步更新，用于高频查询  
    version INT DEFAULT 0,    \-- 【关键】乐观锁版本号，防止并发扣款  
    created\_at TIMESTAMP DEFAULT CURRENT\_TIMESTAMP  
);

#### **B. 交易头表 (transactions)**

记录业务发生的动作（如：购买服务器、用户充值）。

CREATE TABLE transactions (  
    id UUID PRIMARY KEY DEFAULT uuid\_generate\_v4(),  
    reference\_id VARCHAR(255) UNIQUE NOT NULL, \-- 【关键】幂等性键 (Idempotency Key)，防止重复提交  
    description TEXT,  
    status VARCHAR(20) DEFAULT 'COMMITTED',  
    created\_at TIMESTAMP DEFAULT CURRENT\_TIMESTAMP  
);

#### **C. 分录表 (entries)**

记录资金流向。**这是系统的“不可变日志 (Immutable Log)”。**

CREATE TABLE entries (  
    id UUID PRIMARY KEY DEFAULT uuid\_generate\_v4(),  
    transaction\_id UUID REFERENCES transactions(id),  
    account\_id UUID REFERENCES accounts(id),  
    direction VARCHAR(10) NOT NULL CHECK (direction IN ('DEBIT', 'CREDIT')),  
    amount BIGINT NOT NULL CHECK (amount \> 0\) \-- 金额必须为正，方向由 direction 决定  
);  
\-- 索引：加速对账查询  
CREATE INDEX idx\_entries\_account\_id ON entries(account\_id);

## **4\. 模块开发详细指南 (Implementation Guide)**

### **4.1 模块 A: Ledger Core (Go) \- 金融核心**

职责: 记账、算账、查账。  
设计模式: 领域驱动设计 (DDD) \- Clean Architecture。  
**核心逻辑：高并发原子转账 (Atomic Transfer)**

* **挑战:** 100 个请求同时扣减同一个账户余额，如何保证不超扣？  
* **解决方案:** 乐观锁 (Optimistic Locking) \+ 数据库事务。

**代码实现伪代码 (Go):**

func (s \*LedgerService) Transfer(ctx context.Context, req TransferRequest) error {  
    // 1\. 开启数据库事务  
    tx := s.db.Begin()  
    defer tx.Rollback() // 失败自动回滚

    // 2\. 检查幂等性 (reference\_id 是否已存在)  
    if exists(tx, req.ReferenceID) {  
        return nil // 或返回已存在错误  
    }

    // 3\. 扣减发送方余额 (使用 CAS 机制)  
    // SQL: UPDATE accounts SET balance \= balance \- ?, version \= version \+ 1   
    //      WHERE id \= ? AND version \= ? AND balance \>= ?  
    result := tx.Exec(UpdateSenderSQL, req.Amount, req.FromAccountID, oldVersion, req.Amount)  
      
    if result.RowsAffected \== 0 {  
        return Error("余额不足或并发冲突，请重试")  
    }

    // 4\. 增加接收方余额  
    tx.Exec(UpdateReceiverSQL, ...)

    // 5\. 插入 Transaction 和 Entries 记录  
    tx.Create(\&Transaction{...})  
    tx.Create(\&Entry{...}) // Debit Entry  
    tx.Create(\&Entry{...}) // Credit Entry

    // 6\. 提交事务  
    return tx.Commit()  
}

### **4.2 模块 B: Chain Indexer (Go) \- Web3 网关**

职责: 监听以太坊链上数据，同步充值记录。  
库: github.com/ethereum/go-ethereum  
**核心逻辑：安全区块扫描 (Safe Block Scanning)**

* **Reorg 问题:** 链端最新的几个区块是不稳定的，可能会消失。  
* **解决方案:** 延迟 N 个区块处理。

**开发流程:**

1. 启动一个 Go Routine 作为后台 Worker。  
2. 每 10 秒轮询一次 RPC 节点，获取 LatestBlockNumber。  
3. 计算 SafeBlock \= LatestBlock \- 6 (6 个确认)。  
4. 从 DB 读取 LastScannedBlock。  
5. 遍历从 LastScannedBlock \+ 1 到 SafeBlock 的所有区块。  
6. 解析 Log，如果发现 Transfer 事件且 To 地址是平台热钱包：  
   * 触发内部 API：给对应的 User Wallet (Liability) 增加余额。  
   * 更新 LastScannedBlock。

### **4.3 模块 C: AI Engine (Python) \- 智能大脑**

职责: 自然语言转 SQL (Text-to-SQL)，财务报表分析。  
框架: FastAPI \+ vLLM  
**核心逻辑：RAG (检索增强生成)**

* **System Prompt 设计:**  
  Role: You are a senior financial data analyst.  
  Context: The database has tables 'accounts' (id, name, balance) and 'entries' (amount, created\_at).  
  Constraint: Only generate SELECT statements. Never generate UPDATE/DELETE.  
  Input: {user\_query}  
  Output: SQL query only.

* **执行安全:** \* AI 生成 SQL 后，代码层必须检查 SQL 是否包含 DROP, DELETE, UPDATE 等关键词。  
  * 连接数据库时，使用仅有 SELECT 权限的数据库账号。

## **5\. 项目结构与目录规划 (Project Structure)**

采用 Monorepo (单体仓库) 结构，便于管理多语言服务。

nexus-flow/  
├── docker-compose.yml          \# 本地编排  
├── Makefile                    \# 快捷指令 (run, build, test)  
├── README.md                   \# 项目文档  
├── deploy/                     \# 部署相关  
│   ├── postgres/init.sql       \# DB 初始化脚本  
│   └── terraform/              \# AWS 基础设施代码  
├── services/  
│   ├── ledger-core/            \# \[Go\] 核心记账  
│   │   ├── cmd/                \# main.go  
│   │   ├── internal/           \# 业务逻辑  
│   │   │   ├── domain/         \# 模型定义  
│   │   │   ├── repository/     \# Gorm 操作  
│   │   │   └── usecase/        \# 事务逻辑  
│   │   └── Dockerfile  
│   ├── ai-engine/              \# \[Python\] AI 服务  
│   │   ├── app/main.py         \# FastAPI 入口  
│   │   ├── requirements.txt  
│   │   └── Dockerfile  
│   ├── chain-indexer/          \# \[Go\] Web3 监听器  
│   │   └── main.go  
│   └── web-frontend/           \# \[Next.js\] 前端  
│       ├── app/                \# 页面  
│       └── components/         \# UI 组件  
└── tools/                      \# 辅助脚本  
    └── check\_env.sh            \# 环境检测脚本

## **6\. 面试防御性设计 (Interview Defense Strategy)**

在开发过程中，需要在代码注释和设计文档中刻意体现以下思考，以应对大厂面试官的深挖：

* **Q: 为什么不用 Float 存金额？**  
  * **A:** 浮点数在计算机中是近似值 (IEEE 754)，多次运算会产生精度丢失（如 0.1 \+ 0.2 \!= 0.3）。金融系统必须保证 1 分钱都不差，所以使用 BigInt 存储最小单位（如分）。  
* **Q: 系统如何抗住双 11 级别的高并发？**  
  * A: 1\. 读写分离: 使用 PostgreSQL 主从架构，读操作走从库。  
    2\. 缓存热点: 使用 Redis 缓存高频访问的账户余额。  
    3\. 消息队列 (可选): 引入 Kafka 对非实时记账请求进行削峰填谷。  
* **Q: 如何防止 Web3 假充值？**  
  * **A:** 我们实现了“6 区块确认”机制。只有当交易被打包进区块，且该区块后面又接了 6 个新区块后，我们才认为它是不可回滚的，才会入账。

## **7\. 快速启动指南 (Quick Start)**

1. **环境检测:** 运行 ./check\_env.sh 确保 Docker 权限正常。  
2. **启动基础设施:** docker-compose up \-d db redis。  
3. **运行核心服务:**  
   cd services/ledger-core  
   go mod tidy  
   go run cmd/main.go  
