import { z } from 'zod'

export const registerSchema = z.object({
  name: z.string()
    .min(1, '氏名/学校名を入力してください')
    .max(255, '氏名/学校名は255文字以内で入力してください'),
  email: z.string()
    .min(1, 'メールアドレスを入力してください')
    .email('有効なメールアドレスを入力してください'),
  password: z.string()
    .min(6, 'パスワードは6文字以上で入力してください')
    .max(100, 'パスワードは100文字以内で入力してください'),
  role: z.enum(['school', 'student'], {
    message: '役割を選択してください',
  }),
})

export const loginSchema = z.object({
  email: z.string()
    .min(1, 'メールアドレスを入力してください')
    .email('有効なメールアドレスを入力してください'),
  password: z.string()
    .min(1, 'パスワードを入力してください'),
})

export type RegisterFormData = z.infer<typeof registerSchema>
export type LoginFormData = z.infer<typeof loginSchema>