/** @type {import('next').NextConfig} */
const nextConfig = {
  reactStrictMode: true,
  env: {
    NEXT_PUBLIC_LEDGER_API: process.env.NEXT_PUBLIC_LEDGER_API || 'http://localhost:8080',
    NEXT_PUBLIC_AI_API: process.env.NEXT_PUBLIC_AI_API || 'http://localhost:8000',
  },
}

module.exports = nextConfig
