import type { Metadata } from 'next'
import './globals.css'

export const metadata: Metadata = {
  title: 'ShopSphere - Modern E-Commerce',
  description: 'ShopSphere microservices e-commerce platform',
}

export default function RootLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <html lang="en">
      <body>{children}</body>
    </html>
  )
}

