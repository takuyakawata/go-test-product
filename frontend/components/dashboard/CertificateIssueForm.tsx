'use client'

import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card'
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { Button } from '@/components/ui/button'
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { FormField } from '@/components/shared'
import { certificateCreateSchema, type CertificateCreateFormData } from '@/lib/validations/certificate'
import { CertificateService } from '@/lib/services'
import { useState } from 'react'

interface CertificateIssueFormProps {
  onSuccess?: () => void
  onError?: (error: string) => void
}

const certificateTypes = [
  { value: 'diploma', label: '卒業証明書' },
  { value: 'transcript', label: '成績証明書' },
  { value: 'achievement', label: '修了証明書' },
  { value: 'attendance', label: '在学証明書' },
]

export function CertificateIssueForm({ onSuccess, onError }: CertificateIssueFormProps) {
  const [isLoading, setIsLoading] = useState(false)

  const {
    register,
    handleSubmit,
    setValue,
    watch,
    reset,
    formState: { errors },
  } = useForm<CertificateCreateFormData>({
    resolver: zodResolver(certificateCreateSchema),
    defaultValues: {
      owner_id: '',
      type: undefined,
      content: '',
      issued_at: new Date().toISOString().split('T')[0], // Today's date as default
    },
  })

  const watchedType = watch('type')

  const onSubmit = async (data: CertificateCreateFormData) => {
    setIsLoading(true)

    try {
      let contentJson
      try {
        contentJson = JSON.parse(data.content)
      } catch {
        onError?.('証明内容は有効なJSON形式で入力してください')
        return
      }

      const request = {
        owner_id: data.owner_id,
        type: data.type,
        content: contentJson,
        issued_at: data.issued_at,
      }

      await CertificateService.create(request)
      
      reset()
      onSuccess?.()
    } catch (error) {
      const message = error instanceof Error ? error.message : '証明書の発行に失敗しました'
      onError?.(message)
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>証明書発行</CardTitle>
      </CardHeader>
      <CardContent>
        <form onSubmit={handleSubmit(onSubmit)} className="space-y-4">
          <FormField id="owner_id" label="発行対象生徒ID" error={errors.owner_id?.message}>
            <Input
              id="owner_id"
              type="text"
              placeholder="xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
              {...register('owner_id')}
              disabled={isLoading}
            />
          </FormField>

          <FormField id="type" label="証明書タイプ" error={errors.type?.message}>
            <Select
              value={watchedType}
              onValueChange={(value: any) => setValue('type', value)}
              disabled={isLoading}
            >
              <SelectTrigger>
                <SelectValue placeholder="証明書タイプを選択してください" />
              </SelectTrigger>
              <SelectContent>
                {certificateTypes.map((type) => (
                  <SelectItem key={type.value} value={type.value}>
                    {type.label}
                  </SelectItem>
                ))}
              </SelectContent>
            </Select>
          </FormField>

          <FormField id="content" label="証明内容（JSON形式）" error={errors.content?.message}>
            <Textarea
              id="content"
              rows={6}
              placeholder={JSON.stringify({
                degree: "Bachelor of Computer Science",
                major: "Computer Science", 
                gpa: 3.8,
                graduation_date: "2024-03-31"
              }, null, 2)}
              {...register('content')}
              disabled={isLoading}
              className="font-mono text-sm"
            />
          </FormField>

          <FormField id="issued_at" label="発行日" error={errors.issued_at?.message}>
            <Input
              id="issued_at"
              type="date"
              {...register('issued_at')}
              disabled={isLoading}
            />
          </FormField>

          <Button type="submit" className="w-full" disabled={isLoading}>
            {isLoading ? '発行中...' : '証明書を発行'}
          </Button>
        </form>
      </CardContent>
    </Card>
  )
}