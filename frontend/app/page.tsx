import Link from 'next/link'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { Container, Section, TypographyH1, TypographyLead, TypographyH3, TypographyP } from '@/components/shared'

export default function HomePage() {
  return (
    <Container>
      <Section spacing="lg">
        <div className="text-center">
          <TypographyH1 className="text-6xl">
            ブロックチェーン成績証明システム
          </TypographyH1>
          <TypographyLead className="mt-6">
            改ざん不可能で信頼性の高いデジタル成績証明・卒業証明システム
          </TypographyLead>
          <div className="mt-10 flex items-center justify-center gap-x-6">
            <Button size="lg" asChild>
              <Link href="/register">
                今すぐ始める
              </Link>
            </Button>
            <Button variant="ghost" asChild>
              <Link href="/verify">
                証明書を検証する →
              </Link>
            </Button>
          </div>
        </div>

        <div className="mt-16 grid grid-cols-1 gap-8 sm:grid-cols-2 lg:grid-cols-3">
          <Card>
            <CardContent className="p-6">
              <TypographyH3>学校向け</TypographyH3>
              <TypographyP className="mt-2">
                証明書の発行と管理を安全に行えます。ブロックチェーンに記録されるため改ざんが不可能です。
              </TypographyP>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-6">
              <TypographyH3>生徒向け</TypographyH3>
              <TypographyP className="mt-2">
                自分の証明書を管理し、第三者と安全に共有することができます。
              </TypographyP>
            </CardContent>
          </Card>
          <Card>
            <CardContent className="p-6">
              <TypographyH3>検証者向け</TypographyH3>
              <TypographyP className="mt-2">
                証明書の正当性を即座に検証できます。信頼性を数学的に保証します。
              </TypographyP>
            </CardContent>
          </Card>
        </div>
      </Section>
    </Container>
  )
}