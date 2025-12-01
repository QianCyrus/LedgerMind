"""
SQL Agent - 自然语言转SQL
核心技术：基于规则的SQL生成 (Rule-Based)
未来扩展：集成LLM (如vLLM、OpenAI)
"""

import logging
import re
from typing import List, Dict, Any, Tuple

from app.database import DatabaseClient

logger = logging.getLogger(__name__)


class SQLAgent:
    """
    SQL代理 - 将自然语言转换为SQL查询

    当前实现：基于规则的简单匹配
    生产环境：应集成大模型 (LLM) 如 vLLM, OpenAI GPT-4
    """

    def __init__(self, db_client: DatabaseClient):
        self.db_client = db_client

        # 数据库Schema信息（简化版）
        self.schema_info = {
            "accounts": {
                "columns": ["id", "user_id", "name", "currency", "type", "balance", "version", "created_at"],
                "description": "账户表，存储用户的资金账户"
            },
            "transactions": {
                "columns": ["id", "reference_id", "description", "status", "created_at"],
                "description": "交易头表，记录业务交易"
            },
            "entries": {
                "columns": ["id", "transaction_id", "account_id", "direction", "amount", "created_at"],
                "description": "分录表，记录资金流向（复式记账）"
            },
            "deposits": {
                "columns": ["id", "tx_hash", "from_address", "amount", "currency", "status", "created_at"],
                "description": "充值订单表，记录链上充值"
            }
        }

    def execute_natural_query(self, query: str) -> Tuple[str, List[Dict[str, Any]]]:
        """
        执行自然语言查询

        Args:
            query: 自然语言查询

        Returns:
            (生成的SQL, 查询结果)
        """
        # 1. 生成SQL
        sql = self.generate_sql(query)

        # 2. 验证SQL安全性
        if not self.validate_sql_safety(sql):
            raise ValueError("Generated SQL is not safe")

        # 3. 执行查询
        results = self.db_client.execute_query(sql)

        return sql, results

    def generate_sql(self, query: str) -> str:
        """
        生成SQL查询

        基于规则的简单实现（生产环境应使用LLM）

        Args:
            query: 自然语言查询

        Returns:
            SQL语句
        """
        query_lower = query.lower()

        # 规则1：查询账户余额
        if "账户" in query and ("余额" in query or "balance" in query_lower):
            if "最高" in query or "最大" in query or "top" in query_lower:
                limit = self._extract_number(query) or 10
                return f"""
                    SELECT id, name, currency, type, balance, created_at
                    FROM accounts
                    ORDER BY balance DESC
                    LIMIT {limit}
                """

        # 规则2：统计交易
        if "交易" in query and ("统计" in query or "总额" in query or "count" in query_lower):
            if "本月" in query or "this month" in query_lower:
                return """
                    SELECT COUNT(*) as transaction_count,
                           DATE_TRUNC('day', created_at) as date
                    FROM transactions
                    WHERE created_at >= DATE_TRUNC('month', CURRENT_DATE)
                    GROUP BY DATE_TRUNC('day', created_at)
                    ORDER BY date DESC
                """

        # 规则3：查询充值记录
        if "充值" in query or "deposit" in query_lower:
            if "上周" in query or "last week" in query_lower:
                return """
                    SELECT id, tx_hash, from_address, amount, currency, status, created_at
                    FROM deposits
                    WHERE created_at >= CURRENT_DATE - INTERVAL '7 days'
                    ORDER BY created_at DESC
                    LIMIT 50
                """

        # 规则4：查询所有账户（默认查询）
        if "所有账户" in query or "all accounts" in query_lower:
            return """
                SELECT id, user_id, name, currency, type, balance, created_at
                FROM accounts
                ORDER BY created_at DESC
                LIMIT 20
            """

        # 规则5：查询最近交易
        if "最近" in query and "交易" in query:
            limit = self._extract_number(query) or 10
            return f"""
                SELECT t.id, t.reference_id, t.description, t.status, t.created_at,
                       COUNT(e.id) as entry_count
                FROM transactions t
                LEFT JOIN entries e ON t.id = e.transaction_id
                GROUP BY t.id
                ORDER BY t.created_at DESC
                LIMIT {limit}
            """

        # 默认：返回账户概览
        return """
            SELECT type, currency, COUNT(*) as account_count, SUM(balance) as total_balance
            FROM accounts
            GROUP BY type, currency
            ORDER BY type, currency
        """

    def validate_sql_safety(self, sql: str) -> bool:
        """
        验证SQL安全性

        Args:
            sql: SQL语句

        Returns:
            是否安全
        """
        sql_upper = sql.upper()

        # 检查危险关键词
        forbidden_keywords = [
            'DELETE', 'UPDATE', 'INSERT', 'DROP', 'ALTER',
            'TRUNCATE', 'CREATE', 'GRANT', 'REVOKE', 'EXEC'
        ]

        for keyword in forbidden_keywords:
            if keyword in sql_upper:
                logger.warning(f"Unsafe SQL detected: contains {keyword}")
                return False

        # 必须是SELECT语句
        if not sql_upper.strip().startswith('SELECT'):
            return False

        return True

    def explain_sql(self, sql: str) -> str:
        """
        解释SQL查询（用于调试）

        Args:
            sql: SQL语句

        Returns:
            解释文本
        """
        # 简单的解释生成
        if "accounts" in sql.lower():
            return "查询账户表，获取账户信息"
        elif "transactions" in sql.lower():
            return "查询交易表，获取交易记录"
        elif "deposits" in sql.lower():
            return "查询充值表，获取充值记录"
        else:
            return "执行自定义查询"

    def get_schema_info(self) -> Dict[str, Any]:
        """
        获取数据库Schema信息

        Returns:
            Schema字典
        """
        return self.schema_info

    def _extract_number(self, text: str) -> int | None:
        """
        从文本中提取数字

        Args:
            text: 文本

        Returns:
            提取的数字，如果没有则返回None
        """
        numbers = re.findall(r'\d+', text)
        return int(numbers[0]) if numbers else None


# ============================================
# 未来扩展：集成OpenAI GPT-4
# ============================================

class LLMSQLAgent(SQLAgent):
    """
    基于大模型的SQL生成（未来实现）

    需要集成：
    - OpenAI GPT-4
    - Anthropic Claude
    - 本地部署的 vLLM

    System Prompt示例：
    ```
    Role: You are a PostgreSQL expert and financial data analyst.

    Context: The database has the following tables:
    - accounts (id, user_id, name, currency, type, balance)
    - transactions (id, reference_id, description, status, created_at)
    - entries (id, transaction_id, account_id, direction, amount)

    Constraints:
    - ONLY generate SELECT statements
    - ALWAYS add LIMIT clause (max 100)
    - NEVER use DELETE, UPDATE, INSERT, DROP

    Task: Convert the user's natural language query to SQL.

    Input: {user_query}
    Output: SQL query only (no explanation)
    ```
    """
    pass
