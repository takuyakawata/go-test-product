import Link from 'next/link'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from '@/components/ui/card'
import { Button } from '@/components/ui/button'
import { Container, Section, TypographyH2, TypographyMuted } from '@/components/shared'

export default function LoginPage({
  searchParams
}: {
  searchParams: { registered?: string }
}) {
  const showRegistrationSuccess = searchParams.registered === 'true'

  return (
    <div className="min-h-screen flex items-center justify-center bg-background">
      <Container size="sm">
        <Section>
          <div className="w-full max-w-md mx-auto space-y-8">
            <div className="text-center">
              <TypographyH2 className="border-0 pb-0">
                ログイン
              </TypographyH2>
              <TypographyMuted className="mt-2">
                または{' '}
                <Link
                  href="/register"
                  className="font-medium text-primary hover:underline"
                >
                  新しいアカウントを作成
                </Link>
              </TypographyMuted>
            </div>

            {showRegistrationSuccess && (
              <Alert className="border-green-200 bg-green-50">
                <AlertDescription className="text-green-800">
                  アカウントの登録が完了しました！ログインしてください。
                </AlertDescription>
              </Alert>
            )}

            <Card>
              <CardHeader>
                <CardTitle>ログイン</CardTitle>
                <CardDescription>
                  アカウントにログインしてください
                </CardDescription>
              </CardHeader>
              <CardContent>
                <div className="text-center py-8">
                  <TypographyMuted className="mb-4">
                    ログインフォームはまだ実装されていません
                  </TypographyMuted>
                  <Button asChild>
                    <Link href="/register">登録ページに戻る</Link>
                  </Button>
                </div>
              </CardContent>
            </Card>
          </div>
        </Section>
      </Container>
    </div>
  )
}