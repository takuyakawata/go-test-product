'use client'

import Link from 'next/link'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Card, CardHeader, CardTitle, CardDescription, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
import { Label } from '@/components/ui/label'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { FormField, TypographySmall } from '@/components/shared'
import { useAuth } from '@/hooks'
import { registerSchema, type RegisterFormData } from '@/lib/validations/auth'

export function RegisterForm() {
  const { register: registerUser, isLoading, error, clearError } = useAuth()
  
  const {
    register,
    handleSubmit,
    setValue,
    watch,
    formState: { errors },
  } = useForm<RegisterFormData>({
    resolver: zodResolver(registerSchema),
    defaultValues: {
      name: '',
      email: '',
      password: '',
      role: undefined,
    },
  })

  const watchedRole = watch('role')

  const onSubmit = async (data: RegisterFormData) => {
    await registerUser(data)
  }

  const handleInputChange = () => {
    if (error) clearError()
  }

  return (
    <Card className="w-full max-w-md mx-auto">
      <CardHeader>
        <CardTitle>新規登録</CardTitle>
        <CardDescription>
          アカウントを作成して始めましょう
        </CardDescription>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <FormField id="name" label="氏名/学校名" error={errors.name?.message}>
            <Input
              id="name"
              type="text"
              placeholder="山田太郎 or 東京大学"
              {...register('name')}
              onChange={(e) => {
                register('name').onChange(e)
                handleInputChange()
              }}
              disabled={isLoading}
            />
          </FormField>

          <FormField id="email" label="メールアドレス" error={errors.email?.message}>
            <Input
              id="email"
              type="email"
              placeholder="example@email.com"
              {...register('email')}
              onChange={(e) => {
                register('email').onChange(e)
                handleInputChange()
              }}
              disabled={isLoading}
            />
          </FormField>

          <FormField id="password" label="パスワード" error={errors.password?.message}>
            <Input
              id="password"
              type="password"
              placeholder="6文字以上で入力"
              {...register('password')}
              onChange={(e) => {
                register('password').onChange(e)
                handleInputChange()
              }}
              disabled={isLoading}
            />
          </FormField>

          <FormField id="role" label="役割" error={errors.role?.message}>
            <Select
              value={watchedRole}
              onValueChange={(value: 'school' | 'student') => {
                setValue('role', value)
                handleInputChange()
              }}
              disabled={isLoading}
            >
              <SelectTrigger>
                <SelectValue placeholder="役割を選択してください" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="school">学校</SelectItem>
                <SelectItem value="student">生徒</SelectItem>
              </SelectContent>
            </Select>
          </FormField>

          {/* Error Display */}
          {error && (
            <Alert variant="destructive">
              <AlertDescription>{error}</AlertDescription>
            </Alert>
          )}

          {/* Submit Button */}
          <Button
            type="submit"
            className="w-full"
            disabled={isLoading}
          >
            {isLoading ? '登録中...' : '登録'}
          </Button>
        </form>

        <div className="mt-4 text-center">
          <TypographySmall className="text-muted-foreground">
            すでにアカウントをお持ちですか？{' '}
            <Link
              href="/login"
              className="font-medium text-primary hover:underline transition-colors"
            >
              ログイン
            </Link>
          </TypographySmall>
        </div>
      </CardContent>
    </Card>
  )
}