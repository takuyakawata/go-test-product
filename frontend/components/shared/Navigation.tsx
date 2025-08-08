import Link from 'next/link'
import { Button } from '@/components/ui/button'
import { TypographyH2 } from './Typography'

export function Navigation() {
  return (
    <nav className="flex justify-between items-center space-x-4">
      <Link href="/login" className="text-muted-foreground hover:text-foreground transition-colors">
        ログイン
      </Link>
      <Button asChild>
        <Link href="/register">
          新規登録
        </Link>
      </Button>
    </nav>
  )
}

export function Header() {
  return (
    <header className="bg-background shadow-sm border-b">
      <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div className="flex justify-between items-center py-6">
          <TypographyH2 className="border-0 pb-0">
            Academic Blockchain
          </TypographyH2>
          <Navigation />
        </div>
      </div>
    </header>
  )
}