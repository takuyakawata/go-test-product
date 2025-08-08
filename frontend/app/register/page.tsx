import Link from 'next/link'
import { RegisterForm } from '@/components/auth/RegisterForm'
import { Container, Section, TypographyH2, TypographyMuted } from '@/components/shared'

export default function RegisterPage() {
  return (
    <div className="min-h-screen flex items-center justify-center bg-background">
      <Container size="sm">
        <Section>
          <div className="w-full max-w-md mx-auto space-y-8">
            <div className="text-center">
              <TypographyH2 className="border-0 pb-0">
                アカウントを作成
              </TypographyH2>
              <TypographyMuted className="mt-2">
                または{' '}
                <Link
                  href="/login"
                  className="font-medium text-primary hover:underline"
                >
                  既存のアカウントでログイン
                </Link>
              </TypographyMuted>
            </div>
            <RegisterForm />
          </div>
        </Section>
      </Container>
    </div>
  )
}