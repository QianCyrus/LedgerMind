import type { Metadata } from 'next'
import './globals.css'

export const metadata: Metadata = {
  title: 'LedgerMind - 智能财务平台',
  description: '高可用、事件驱动的分布式智能财务平台',
}

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="zh-CN">
      <body>
        <nav className="navbar">
          <div className="container">
            <h1 className="logo">LedgerMind</h1>
            <div className="nav-links">
              <a href="/">首页</a>
              <a href="/accounts">账户</a>
              <a href="/transactions">交易</a>
              <a href="/ai-query">AI查询</a>
            </div>
          </div>
        </nav>
        <main className="main-content">
          {children}
        </main>
        <footer className="footer">
          <p>&copy; 2025 LedgerMind - Powered by Go, Python & Next.js</p>
        </footer>
      </body>
    </html>
  )
}
