'use client'

import { useEffect, useState } from 'react'
import { Card, CardHeader, CardTitle, CardContent } from '@/components/ui/card'
import {
  Table,
  TableHeader,
  TableBody,
  TableHead,
  TableRow,
  TableCell,
} from '@/components/ui/table'
import { Button } from '@/components/ui/button'
import { Certificate } from '@/types'
import { CertificateService } from '@/lib/services'

interface IssuedCertificatesListProps {
  refresh?: boolean
  onRefreshComplete?: () => void
  onError?: (error: string) => void
}

const certificateTypeLabels = {
  diploma: '卒業証明書',
  transcript: '成績証明書',
  achievement: '修了証明書',
  attendance: '在学証明書',
}

const TableSkeleton = () => (
  <div className="space-y-3">
    {[...Array(5)].map((_, i) => (
      <div key={i} className="flex space-x-4">
        <div className="h-4 bg-gray-200 rounded w-1/4 animate-pulse"></div>
        <div className="h-4 bg-gray-200 rounded w-1/4 animate-pulse"></div>
        <div className="h-4 bg-gray-200 rounded w-1/4 animate-pulse"></div>
        <div className="h-4 bg-gray-200 rounded w-1/4 animate-pulse"></div>
      </div>
    ))}
  </div>
)

export function IssuedCertificatesList({ 
  refresh = false, 
  onRefreshComplete,
  onError 
}: IssuedCertificatesListProps) {
  const [certificates, setCertificates] = useState<Certificate[]>([])
  const [isLoading, setIsLoading] = useState(true)

  const loadCertificates = async () => {
    try {
      setIsLoading(true)
      const data = await CertificateService.list()
      setCertificates(data)
    } catch (error) {
      const message = error instanceof Error ? error.message : '証明書の取得に失敗しました'
      onError?.(message)
    } finally {
      setIsLoading(false)
      onRefreshComplete?.()
    }
  }

  useEffect(() => {
    loadCertificates()
  }, [])

  useEffect(() => {
    if (refresh) {
      loadCertificates()
    }
  }, [refresh])

  const formatDate = (dateString: string) => {
    return new Date(dateString).toLocaleDateString('ja-JP')
  }

  const formatContent = (content: Record<string, any>) => {
    // Show a preview of the content
    const keys = Object.keys(content)
    if (keys.length === 0) return 'データなし'
    
    const preview = keys.slice(0, 2).map(key => 
      `${key}: ${String(content[key]).slice(0, 20)}${String(content[key]).length > 20 ? '...' : ''}`
    ).join(', ')
    
    return preview
  }

  return (
    <Card>
      <CardHeader className="flex flex-row items-center justify-between">
        <CardTitle>発行済み証明書一覧</CardTitle>
        <Button 
          variant="outline" 
          size="sm"
          onClick={loadCertificates}
          disabled={isLoading}
        >
          {isLoading ? '更新中...' : '更新'}
        </Button>
      </CardHeader>
      <CardContent>
        {isLoading ? (
          <TableSkeleton />
        ) : certificates.length === 0 ? (
          <div className="text-center py-8 text-muted-foreground">
            まだ証明書が発行されていません
          </div>
        ) : (
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>証明書ID</TableHead>
                  <TableHead>発行対象生徒ID</TableHead>
                  <TableHead>証明書タイプ</TableHead>
                  <TableHead>発行日</TableHead>
                  <TableHead>証明内容（抜粋）</TableHead>
                  <TableHead>ブロックチェーンTX</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {certificates.map((certificate) => (
                  <TableRow key={certificate.id}>
                    <TableCell className="font-mono text-xs">
                      {certificate.id.slice(0, 8)}...
                    </TableCell>
                    <TableCell className="font-mono text-xs">
                      {certificate.owner_id.slice(0, 8)}...
                    </TableCell>
                    <TableCell>
                      {certificateTypeLabels[certificate.type as keyof typeof certificateTypeLabels] || certificate.type}
                    </TableCell>
                    <TableCell>
                      {formatDate(certificate.issued_at)}
                    </TableCell>
                    <TableCell className="max-w-xs truncate">
                      {formatContent(certificate.content)}
                    </TableCell>
                    <TableCell className="font-mono text-xs">
                      {certificate.blockchain_tx_id}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        )}
      </CardContent>
    </Card>
  )
}