import { z } from 'zod'

export const certificateCreateSchema = z.object({
  owner_id: z.string()
    .min(1, '発行対象生徒IDを入力してください')
    .uuid('有効なUUID形式で入力してください'),
  type: z.enum(['diploma', 'transcript', 'achievement', 'attendance'], {
    message: '証明書タイプを選択してください',
  }),
  content: z.string()
    .min(1, '証明内容を入力してください')
    .refine((val) => {
      try {
        JSON.parse(val)
        return true
      } catch {
        return false
      }
    }, '有効なJSON形式で入力してください'),
  issued_at: z.string().optional(),
})

export type CertificateCreateFormData = z.infer<typeof certificateCreateSchema>