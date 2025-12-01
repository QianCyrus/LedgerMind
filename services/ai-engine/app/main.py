"""
AI Engine - 智能财务分析服务
核心功能：Text-to-SQL (自然语言转SQL查询)
安全机制：深度防御 (Defense in Depth)
"""

from fastapi import FastAPI, HTTPException
from fastapi.middleware.cors import CORSMiddleware
from pydantic import BaseModel
from typing import List, Dict, Any
import os
import logging

from app.sql_agent import SQLAgent
from app.database import DatabaseClient

# 配置日志
logging.basicConfig(
    level=logging.INFO,
    format='{"timestamp": "%(asctime)s", "level": "%(levelname)s", "message": "%(message)s"}'
)
logger = logging.getLogger(__name__)

app = FastAPI(
    title="LedgerMind AI Engine",
    description="智能财务分析服务 - Text-to-SQL",
    version="1.0.0"
)

# CORS配置
app.add_middleware(
    CORSMiddleware,
    allow_origins=["*"],
    allow_credentials=True,
    allow_methods=["*"],
    allow_headers=["*"],
)

# 数据库客户端（只读连接）
db_client = DatabaseClient(os.getenv("DATABASE_URL", ""))

# SQL代理
sql_agent = SQLAgent(db_client)


class QueryRequest(BaseModel):
    """查询请求模型"""
    query: str
    user_id: str | None = None


class QueryResponse(BaseModel):
    """查询响应模型"""
    sql: str
    results: List[Dict[str, Any]]
    row_count: int


@app.get("/")
def root():
    """根路径"""
    return {"service": "AI Engine", "status": "running"}


@app.get("/health")
def health_check():
    """健康检查"""
    return {
        "status": "ok",
        "service": "ai-engine",
        "database": "connected" if db_client.is_connected() else "disconnected"
    }


@app.post("/api/v1/query", response_model=QueryResponse)
async def natural_language_query(req: QueryRequest):
    """
    自然语言查询接口

    核心安全机制：
    1. 只读数据库连接（物理隔离）
    2. SQL关键词过滤（代码审计）
    3. AI Prompt约束（System Prompt）
    4. 结果集限制（防止数据泄露）

    示例查询：
    - "查询余额最高的5个账户"
    - "统计本月的交易总额"
    - "列出上周的所有充值记录"
    """
    logger.info(f"Received query: {req.query}")

    try:
        # 执行Text-to-SQL
        sql, results = sql_agent.execute_natural_query(req.query)

        logger.info(f"Generated SQL: {sql}")
        logger.info(f"Result count: {len(results)}")

        return QueryResponse(
            sql=sql,
            results=results,
            row_count=len(results)
        )

    except ValueError as e:
        # 安全违规（如检测到危险SQL）
        logger.warning(f"Security violation: {str(e)}")
        raise HTTPException(status_code=400, detail=str(e))

    except Exception as e:
        logger.error(f"Query execution failed: {str(e)}")
        raise HTTPException(status_code=500, detail="Query execution failed")


@app.post("/api/v1/explain")
async def explain_query(req: QueryRequest):
    """
    解释SQL查询
    用于调试和审计
    """
    try:
        sql = sql_agent.generate_sql(req.query)
        explanation = sql_agent.explain_sql(sql)

        return {
            "query": req.query,
            "sql": sql,
            "explanation": explanation,
            "is_safe": sql_agent.validate_sql_safety(sql)
        }

    except Exception as e:
        logger.error(f"Explain failed: {str(e)}")
        raise HTTPException(status_code=500, detail=str(e))


@app.get("/api/v1/schema")
def get_schema():
    """
    获取数据库Schema信息
    用于前端提示和AI训练
    """
    return {
        "tables": sql_agent.get_schema_info()
    }


if __name__ == "__main__":
    import uvicorn
    port = int(os.getenv("SERVER_PORT", "8000"))
    uvicorn.run(app, host="0.0.0.0", port=port)
