'use client'

import { useEffect, useState } from 'react'
import axios from 'axios'

const LEDGER_API = process.env.NEXT_PUBLIC_LEDGER_API || 'http://localhost:8080'

interface Account {
  id: string
  user_id: string
  name: string
  currency: string
  type: string
  balance: number
  created_at: string
}

export default function AccountsPage() {
  const [accounts, setAccounts] = useState<Account[]>([])
  const [loading, setLoading] = useState(false)
  const [userId, setUserId] = useState('00000000-0000-0000-0000-000000000001') // Alice

  const loadAccounts = async () => {
    setLoading(true)
    try {
      const response = await axios.get(`${LEDGER_API}/api/v1/users/${userId}/accounts`)
      setAccounts(response.data || [])
    } catch (error) {
      console.error('Failed to load accounts:', error)
      alert('加载账户失败')
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    loadAccounts()
  }, [userId])

  const formatBalance = (balance: number, currency: string) => {
    // 将Wei/分转换为显示单位
    if (currency === 'ETH') {
      return (balance / 1e18).toFixed(6) + ' ETH'
    }
    return (balance / 100).toFixed(2) + ' ' + currency
  }

  return (
    <div>
      <div className="card">
        <h2>账户管理</h2>

        <div className="form-group">
          <label>选择用户:</label>
          <select value={userId} onChange={(e) => setUserId(e.target.value)}>
            <option value="00000000-0000-0000-0000-000000000001">Alice</option>
            <option value="00000000-0000-0000-0000-000000000002">Bob</option>
          </select>
        </div>

        <button className="btn" onClick={loadAccounts} disabled={loading}>
          {loading ? '加载中...' : '刷新'}
        </button>
      </div>

      <div className="card">
        <h2>账户列表</h2>
        {accounts.length === 0 ? (
          <p>暂无账户</p>
        ) : (
          <table className="table">
            <thead>
              <tr>
                <th>账户名称</th>
                <th>币种</th>
                <th>类型</th>
                <th>余额</th>
                <th>创建时间</th>
              </tr>
            </thead>
            <tbody>
              {accounts.map((account) => (
                <tr key={account.id}>
                  <td>{account.name}</td>
                  <td>{account.currency}</td>
                  <td>{account.type}</td>
                  <td style={{ fontWeight: 'bold' }}>
                    {formatBalance(account.balance, account.currency)}
                  </td>
                  <td>{new Date(account.created_at).toLocaleString('zh-CN')}</td>
                </tr>
              ))}
            </tbody>
          </table>
        )}
      </div>
    </div>
  )
}
