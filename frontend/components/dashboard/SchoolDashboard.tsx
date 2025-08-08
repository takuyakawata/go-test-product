'use client'

import { useEffect, useState } from 'react'
import { useRouter } from 'next/navigation'
import { toast, Toaster } from 'sonner'
import { CertificateIssueForm } from './CertificateIssueForm'
import { IssuedCertificatesList } from './IssuedCertificatesList'

export function SchoolDashboard() {
  const router = useRouter()
  const [refreshList, setRefreshList] = useState(false)

  // Check authentication and role on component mount
  useEffect(() => {
    const token = localStorage.getItem('token')
    if (!token) {
      toast.error('ログインが必要です')
      router.push('/login')
      return
    }

    // In a real app, you would decode the JWT to check the role
    // For now, we'll assume the user is authenticated and has the correct role
    // TODO: Add proper JWT token validation and role checking
  }, [router])

  const handleIssueSuccess = () => {
    toast.success('証明書を正常に発行しました')
    setRefreshList(true)
  }

  const handleIssueError = (error: string) => {
    toast.error(error)
  }

  const handleListError = (error: string) => {
    toast.error(error)
  }

  const handleRefreshComplete = () => {
    setRefreshList(false)
  }

  return (
    <div className="min-h-screen bg-gray-50 p-6">
      <div className="max-w-7xl mx-auto">
        <div className="mb-8">
          <h1 className="text-3xl font-bold text-gray-900">
            学校管理ダッシュボード
          </h1>
          <p className="text-gray-600 mt-2">
            証明書の発行と管理を行うことができます
          </p>
        </div>

        <div className="grid grid-cols-1 lg:grid-cols-2 gap-6 mb-8">
          <div>
            <CertificateIssueForm 
              onSuccess={handleIssueSuccess}
              onError={handleIssueError}
            />
          </div>
          <div className="lg:col-span-1">
            {/* Placeholder for additional widgets or info */}
            <div className="bg-white rounded-lg border p-6">
              <h3 className="text-lg font-semibold mb-4">クイック統計</h3>
              <div className="space-y-3">
                <div className="flex justify-between">
                  <span className="text-gray-600">今月の発行数</span>
                  <span className="font-semibold">-</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-600">総発行数</span>
                  <span className="font-semibold">-</span>
                </div>
                <div className="flex justify-between">
                  <span className="text-gray-600">登録生徒数</span>
                  <span className="font-semibold">-</span>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div>
          <IssuedCertificatesList 
            refresh={refreshList}
            onRefreshComplete={handleRefreshComplete}
            onError={handleListError}
          />
        </div>
      </div>

      <Toaster 
        position="top-right"
        richColors
        closeButton
      />
    </div>
  )
}