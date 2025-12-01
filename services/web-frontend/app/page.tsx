'use client'

import { useEffect, useState } from 'react'
import axios from 'axios'

const LEDGER_API = process.env.NEXT_PUBLIC_LEDGER_API || 'http://localhost:8080'

export default function Home() {
  const [health, setHealth] = useState<any>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    checkHealth()
  }, [])

  const checkHealth = async () => {
    try {
      const response = await axios.get(`${LEDGER_API}/api/v1/health`)
      setHealth(response.data)
    } catch (error) {
      console.error('Health check failed:', error)
      setHealth({ status: 'error' })
    } finally {
      setLoading(false)
    }
  }

  return (
    <>
      <div className="hero">
        <h1>LedgerMind</h1>
        <p>高可用、事件驱动的分布式智能财务平台</p>
      </div>

      <div className="card">
        <h2>系统状态</h2>
        {loading ? (
          <p>检查中...</p>
        ) : (
          <div>
            <p>
              Ledger Core:
              <span style={{
                color: health?.status === 'ok' ? 'green' : 'red',
                marginLeft: '10px',
                fontWeight: 'bold'
              }}>
                {health?.status === 'ok' ? '✓ 运行中' : '✗ 离线'}
              </span>
            </p>
          </div>
        )}
      </div>

      <div className="grid">
        <div className="stat-card">
          <h3>高并发</h3>
          <p>乐观锁机制保证并发安全</p>
        </div>
        <div className="stat-card">
          <h3>强一致性</h3>
          <p>PostgreSQL ACID事务保证</p>
        </div>
        <div className="stat-card">
          <h3>Web3支持</h3>
          <p>以太坊链上充值监听</p>
        </div>
        <div className="stat-card">
          <h3>AI分析</h3>
          <p>自然语言转SQL查询</p>
        </div>
      </div>

      <div className="card" style={{ marginTop: '2rem' }}>
        <h2>核心特性</h2>
        <ul style={{ lineHeight: '2', marginTop: '1rem' }}>
          <li>✓ 复式记账法 (Double-Entry Bookkeeping)</li>
          <li>✓ 幂等性保证 (Idempotency)</li>
          <li>✓ 乐观锁防并发 (Optimistic Locking)</li>
          <li>✓ 安全区块确认 (6-12 Block Confirmation)</li>
          <li>✓ 只读AI查询 (Read-Only SQL Agent)</li>
        </ul>
      </div>
    </>
  )
}
