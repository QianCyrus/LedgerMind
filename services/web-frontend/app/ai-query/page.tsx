'use client'

import { useState } from 'react'
import axios from 'axios'

const AI_API = process.env.NEXT_PUBLIC_AI_API || 'http://localhost:8000'

export default function AIQueryPage() {
  const [query, setQuery] = useState('')
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<any>(null)

  const exampleQueries = [
    '查询余额最高的5个账户',
    '统计本月的交易总额',
    '列出上周的所有充值记录',
    '查询所有账户',
    '查询最近10笔交易',
  ]

  const handleQuery = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)
    setResult(null)

    try {
      const response = await axios.post(`${AI_API}/api/v1/query`, {
        query: query,
      })

      setResult({
        success: true,
        data: response.data,
      })
    } catch (error: any) {
      setResult({
        success: false,
        error: error.response?.data?.detail || error.message,
      })
    } finally {
      setLoading(false)
    }
  }

  return (
    <div>
      <div className="card">
        <h2>AI智能查询</h2>
        <p style={{ color: '#666', marginBottom: '1rem' }}>
          使用自然语言查询财务数据，AI自动转换为SQL并执行
        </p>

        <form onSubmit={handleQuery}>
          <div className="form-group">
            <label>输入查询:</label>
            <textarea
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder="例如：查询余额最高的5个账户"
              rows={3}
              required
            />
          </div>

          <button type="submit" className="btn" disabled={loading}>
            {loading ? '查询中...' : '执行查询'}
          </button>
        </form>

        <div style={{ marginTop: '1rem' }}>
          <p style={{ fontWeight: 'bold', marginBottom: '0.5rem' }}>示例查询:</p>
          <div style={{ display: 'flex', flexWrap: 'wrap', gap: '0.5rem' }}>
            {exampleQueries.map((q, idx) => (
              <button
                key={idx}
                onClick={() => setQuery(q)}
                style={{
                  padding: '0.5rem 1rem',
                  border: '1px solid #667eea',
                  borderRadius: '8px',
                  background: 'white',
                  color: '#667eea',
                  cursor: 'pointer',
                  fontSize: '0.9rem',
                }}
              >
                {q}
              </button>
            ))}
          </div>
        </div>
      </div>

      {result && (
        <div className="card">
          <h2>查询结果</h2>
          {result.success ? (
            <div>
              <div style={{ marginBottom: '1rem' }}>
                <strong>生成的SQL:</strong>
                <pre style={{
                  background: '#f5f5f5',
                  padding: '1rem',
                  borderRadius: '8px',
                  overflow: 'auto',
                  marginTop: '0.5rem',
                }}>
                  {result.data.sql}
                </pre>
              </div>

              <div>
                <strong>结果 ({result.data.row_count} 行):</strong>
                {result.data.results.length === 0 ? (
                  <p>无结果</p>
                ) : (
                  <div style={{ overflow: 'auto', marginTop: '1rem' }}>
                    <table className="table">
                      <thead>
                        <tr>
                          {Object.keys(result.data.results[0]).map((key) => (
                            <th key={key}>{key}</th>
                          ))}
                        </tr>
                      </thead>
                      <tbody>
                        {result.data.results.map((row: any, idx: number) => (
                          <tr key={idx}>
                            {Object.values(row).map((val: any, i) => (
                              <td key={i}>{String(val)}</td>
                            ))}
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </div>
            </div>
          ) : (
            <div className="alert alert-error">
              <strong>查询失败</strong>
              <p>{result.error}</p>
            </div>
          )}
        </div>
      )}

      <div className="card">
        <h2>安全机制</h2>
        <ul style={{ lineHeight: '2' }}>
          <li><strong>只读连接:</strong> AI服务使用只读数据库用户，无法修改数据</li>
          <li><strong>SQL审计:</strong> 自动过滤DELETE、UPDATE等危险关键词</li>
          <li><strong>结果限制:</strong> 自动添加LIMIT，防止数据泄露</li>
          <li><strong>权限隔离:</strong> 数据库层面强制只读权限</li>
        </ul>
      </div>
    </div>
  )
}
