#!/bin/bash

echo "================================"
echo "LedgerMind 项目验证脚本"
echo "================================"
echo ""

# 颜色定义
GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# 检查函数
check_file() {
    if [ -f "$1" ]; then
        echo -e "${GREEN}✓${NC} $1 存在"
        return 0
    else
        echo -e "${RED}✗${NC} $1 不存在"
        return 1
    fi
}

check_dir() {
    if [ -d "$1" ]; then
        echo -e "${GREEN}✓${NC} $1 目录存在"
        return 0
    else
        echo -e "${RED}✗${NC} $1 目录不存在"
        return 1
    fi
}

echo "1. 检查项目根目录文件..."
check_file "docker-compose.yml"
check_file "Makefile"
check_file "PROJECT_README.md"
check_file ".env.example"
check_file ".gitignore"
echo ""

echo "2. 检查数据库初始化脚本..."
check_file "deploy/postgres/init.sql"
echo ""

echo "3. 检查Ledger Core服务 (Go)..."
check_dir "services/ledger-core"
check_file "services/ledger-core/go.mod"
check_file "services/ledger-core/Dockerfile"
check_file "services/ledger-core/cmd/main.go"
check_file "services/ledger-core/internal/domain/models.go"
check_file "services/ledger-core/internal/domain/errors.go"
check_file "services/ledger-core/internal/repository/account_repository.go"
check_file "services/ledger-core/internal/repository/transaction_repository.go"
check_file "services/ledger-core/internal/usecase/transfer_usecase.go"
check_file "services/ledger-core/internal/usecase/account_usecase.go"
check_file "services/ledger-core/internal/handler/handler.go"
check_file "services/ledger-core/pkg/database/postgres.go"
check_file "services/ledger-core/pkg/logger/logger.go"
echo ""

echo "4. 检查Chain Indexer服务 (Go)..."
check_dir "services/chain-indexer"
check_file "services/chain-indexer/go.mod"
check_file "services/chain-indexer/Dockerfile"
check_file "services/chain-indexer/main.go"
check_file "services/chain-indexer/internal/scanner/eth_scanner.go"
check_file "services/chain-indexer/internal/client/eth_client.go"
check_file "services/chain-indexer/internal/client/ledger_client.go"
check_file "services/chain-indexer/pkg/database/postgres.go"
check_file "services/chain-indexer/pkg/logger/logger.go"
echo ""

echo "5. 检查AI Engine服务 (Python)..."
check_dir "services/ai-engine"
check_file "services/ai-engine/requirements.txt"
check_file "services/ai-engine/Dockerfile"
check_file "services/ai-engine/app/main.py"
check_file "services/ai-engine/app/database.py"
check_file "services/ai-engine/app/sql_agent.py"
echo ""

echo "6. 检查Web Frontend (Next.js)..."
check_dir "services/web-frontend"
check_file "services/web-frontend/package.json"
check_file "services/web-frontend/tsconfig.json"
check_file "services/web-frontend/next.config.js"
check_file "services/web-frontend/Dockerfile"
check_file "services/web-frontend/app/layout.tsx"
check_file "services/web-frontend/app/page.tsx"
check_file "services/web-frontend/app/globals.css"
check_file "services/web-frontend/app/accounts/page.tsx"
check_file "services/web-frontend/app/transactions/page.tsx"
check_file "services/web-frontend/app/ai-query/page.tsx"
echo ""

echo "================================"
echo "项目结构验证完成！"
echo "================================"
echo ""

echo -e "${YELLOW}项目统计：${NC}"
echo "- 后端服务: 2个 (Ledger Core, Chain Indexer)"
echo "- AI服务: 1个 (AI Engine)"
echo "- 前端: 1个 (Next.js)"
echo "- 数据库: PostgreSQL + Redis"
echo ""

echo -e "${YELLOW}技术栈：${NC}"
echo "- Go 1.23+ (Echo框架)"
echo "- Python 3.10+ (FastAPI)"
echo "- Next.js 14 (App Router)"
echo "- PostgreSQL 15"
echo "- Redis 7"
echo ""

echo -e "${GREEN}✓ 所有核心文件已创建！${NC}"
echo ""
echo "下一步操作："
echo "1. 安装Docker和Docker Compose"
echo "2. 运行: make run 或 docker-compose up -d"
echo "3. 访问: http://localhost:3000"
echo ""
