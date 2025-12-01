"""
数据库客户端 - 只读连接
核心安全机制：只读权限 (Read-Only)
"""

import logging
from typing import List, Dict, Any
from sqlalchemy import create_engine, text
from sqlalchemy.orm import sessionmaker
from sqlalchemy.exc import SQLAlchemyError

logger = logging.getLogger(__name__)


class DatabaseClient:
    """
    只读数据库客户端
    核心防护：使用 ledgermind_readonly 用户连接，该用户只有SELECT权限
    """

    def __init__(self, database_url: str):
        """
        初始化数据库连接

        Args:
            database_url: 数据库连接字符串（必须是只读用户）
        """
        if not database_url:
            raise ValueError("DATABASE_URL is required")

        # 确保使用只读用户
        if "readonly" not in database_url:
            logger.warning("Database URL does not contain 'readonly' - this may not be a read-only connection")

        try:
            self.engine = create_engine(
                database_url,
                pool_size=5,
                max_overflow=10,
                pool_pre_ping=True,  # 检测连接是否有效
                echo=False  # 不输出SQL日志（生产环境）
            )
            self.SessionLocal = sessionmaker(bind=self.engine)
            logger.info("Database client initialized successfully")

        except Exception as e:
            logger.error(f"Failed to initialize database client: {e}")
            raise

    def is_connected(self) -> bool:
        """检查数据库连接是否正常"""
        try:
            with self.engine.connect() as conn:
                conn.execute(text("SELECT 1"))
            return True
        except Exception:
            return False

    def execute_query(self, sql: str, limit: int = 100) -> List[Dict[str, Any]]:
        """
        执行只读SQL查询

        Args:
            sql: SQL查询语句
            limit: 结果集最大行数（防止数据泄露）

        Returns:
            查询结果列表

        Raises:
            ValueError: SQL不安全
            SQLAlchemyError: 数据库错误
        """
        # 【防御1】SQL安全检查
        self._validate_sql_safety(sql)

        # 【防御2】自动添加LIMIT（如果没有的话）
        sql_upper = sql.upper().strip()
        if "LIMIT" not in sql_upper:
            sql = f"{sql.rstrip(';')} LIMIT {limit}"

        try:
            with self.engine.connect() as conn:
                result = conn.execute(text(sql))
                rows = result.fetchall()

                # 转换为字典列表
                columns = result.keys()
                return [dict(zip(columns, row)) for row in rows]

        except SQLAlchemyError as e:
            logger.error(f"Query execution failed: {e}")
            raise

    def _validate_sql_safety(self, sql: str) -> None:
        """
        验证SQL安全性

        Args:
            sql: SQL语句

        Raises:
            ValueError: SQL包含危险关键词
        """
        sql_upper = sql.upper()

        # 危险关键词列表
        forbidden_keywords = [
            'DELETE', 'UPDATE', 'INSERT', 'DROP', 'ALTER',
            'TRUNCATE', 'CREATE', 'GRANT', 'REVOKE',
            'EXEC', 'EXECUTE', 'CALL', 'DECLARE',
            'INTO OUTFILE', 'LOAD_FILE', 'COPY'
        ]

        for keyword in forbidden_keywords:
            if keyword in sql_upper:
                logger.warning(f"SQL contains forbidden keyword: {keyword}")
                raise ValueError(f"SQL contains forbidden keyword: {keyword}")

        # 检查是否只是SELECT语句
        if not sql_upper.strip().startswith('SELECT'):
            raise ValueError("Only SELECT statements are allowed")

    def get_table_columns(self, table_name: str) -> List[str]:
        """
        获取表的列名

        Args:
            table_name: 表名

        Returns:
            列名列表
        """
        sql = """
            SELECT column_name
            FROM information_schema.columns
            WHERE table_schema = 'public' AND table_name = :table_name
            ORDER BY ordinal_position
        """

        try:
            with self.engine.connect() as conn:
                result = conn.execute(text(sql), {"table_name": table_name})
                return [row[0] for row in result.fetchall()]

        except SQLAlchemyError as e:
            logger.error(f"Failed to get table columns: {e}")
            return []

    def get_all_tables(self) -> List[str]:
        """
        获取所有表名

        Returns:
            表名列表
        """
        sql = """
            SELECT table_name
            FROM information_schema.tables
            WHERE table_schema = 'public'
            ORDER BY table_name
        """

        try:
            with self.engine.connect() as conn:
                result = conn.execute(text(sql))
                return [row[0] for row in result.fetchall()]

        except SQLAlchemyError as e:
            logger.error(f"Failed to get tables: {e}")
            return []

    def close(self):
        """关闭数据库连接"""
        self.engine.dispose()
        logger.info("Database client closed")
