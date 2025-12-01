'use client'

import { useState } from 'react'
import axios from 'axios'
import { v4 as uuidv4 } from 'uuid'

const LEDGER_API = process.env.NEXT_PUBLIC_LEDGER_API || 'http://localhost:8080'

export default function TransactionsPage() {
  const [fromAccount, setFromAccount] = useState('20000000-0000-0000-0000-000000000001') // Alice
  const [toAccount, setToAccount] = useState('20000000-0000-0000-0000-000000000002') // Bob
  const [amount, setAmount] = useState('1000000000000000000') // 1 ETH in Wei
  const [description, setDescription] = useState('测试转账')
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<any>(null)

  const handleTransfer = async (e: React.FormEvent) => {
    e.preventDefault()
    setLoading(true)
    setResult(null)

    try {
      const response = await axios.post(`${LEDGER_API}/api/v1/transfers`, {
        reference_id: uuidv4(), // 幂等性键
        from_account: fromAccount,
        to_account: toAccount,
        amount: parseInt(amount),
        description: description,
      })

      setResult({
        success: true,
        data: response.data,
      })
    } catch (error: any) {
      setResult({
        success: false,
        error: error.response?.data?.error || error.message,
      })
    } finally {
      setLoading(false)
    }
  }

  return (
    <div>
      <div className="card">
        <h2>转账交易</h2>
        <p style={{ color: '#666', marginBottom: '1rem' }}>
          使用乐观锁机制，保证高并发场景下的余额安全
        </p>

        <form onSubmit={handleTransfer}>
          <div className="form-group">
            <label>发送方账户:</label>
            <select value={fromAccount} onChange={(e) => setFromAccount(e.target.value)}>
              <option value="20000000-0000-0000-0000-000000000001">Alice ETH Balance</option>
              <option value="20000000-0000-0000-0000-000000000002">Bob ETH Balance</option>
            </select>
          </div>

          <div className="form-group">
            <label>接收方账户:</label>
            <select value={toAccount} onChange={(e) => setToAccount(e.target.value)}>
              <option value="20000000-0000-0000-0000-000000000001">Alice ETH Balance</option>
              <option value="20000000-0000-0000-0000-000000000002">Bob ETH Balance</option>
            </select>
          </div>

          <div className="form-group">
            <label>金额 (Wei):</label>
            <input
              type="text"
              value={amount}
              onChange={(e) => setAmount(e.target.value)}
              placeholder="1000000000000000000"
              required
            />
            <small style={{ color: '#666', display: 'block', marginTop: '0.5rem' }}>
              1 ETH = 10^18 Wei，当前金额 = {(parseInt(amount) / 1e18).toFixed(6)} ETH
            </small>
          </div>

          <div className="form-group">
            <label>描述:</label>
            <input
              type="text"
              value={description}
              onChange={(e) => setDescription(e.target.value)}
              placeholder="转账描述"
            />
          </div>

          <button type="submit" className="btn" disabled={loading}>
            {loading ? '处理中...' : '执行转账'}
          </button>
        </form>

        {result && (
          <div className={result.success ? 'alert alert-success' : 'alert alert-error'} style={{ marginTop: '1rem' }}>
            {result.success ? (
              <div>
                <strong>转账成功!</strong>
                <p>交易ID: {result.data.transaction_id}</p>
                <p>状态: {result.data.status}</p>
              </div>
            ) : (
              <div>
                <strong>转账失败</strong>
                <p>{result.error}</p>
              </div>
            )}
          </div>
        )}
      </div>

      <div className="card">
        <h2>技术说明</h2>
        <ul style={{ lineHeight: '2' }}>
          <li><strong>幂等性保证:</strong> 使用UUID作为reference_id，防止重复提交</li>
          <li><strong>乐观锁:</strong> 使用版本号机制，防止并发超扣</li>
          <li><strong>复式记账:</strong> 自动生成借贷分录，保证账目平衡</li>
          <li><strong>事务原子性:</strong> 使用PostgreSQL事务，全部成功或全部失败</li>
        </ul>
      </div>
    </div>
  )
}
