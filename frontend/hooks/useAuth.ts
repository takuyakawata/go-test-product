import { useState, useEffect } from 'react'
import { useRouter } from 'next/navigation'
import { AuthService } from '@/lib/services'
import { AuthResponse, User } from '@/types'
import { RegisterFormData, LoginFormData } from '@/lib/validations/auth'

export function useAuth() {
  const router = useRouter()
  const [isLoading, setIsLoading] = useState(false)
  const [error, setError] = useState<string>('')
  const [user, setUser] = useState<User | null>(null)
  const [isAuthenticated, setIsAuthenticated] = useState(false)

  // Check authentication status on mount
  useEffect(() => {
    const token = localStorage.getItem('token')
    if (token) {
      // In a real app, validate the token and get user info
      setIsAuthenticated(true)
      // TODO: Decode JWT and set user info
    }
  }, [])

  const register = async (formData: RegisterFormData): Promise<void> => {
    setIsLoading(true)
    setError('')

    try {
      await AuthService.register(formData)
      router.push('/login?registered=true')
    } catch (err) {
      setError(err instanceof Error ? err.message : 'ネットワークエラーが発生しました。もう一度お試しください。')
    } finally {
      setIsLoading(false)
    }
  }

  const login = async (formData: LoginFormData): Promise<void> => {
    setIsLoading(true)
    setError('')

    try {
      const response = await AuthService.login(formData)
      localStorage.setItem('token', response.token)
      setUser(response.user)
      setIsAuthenticated(true)
      
      // Redirect based on user role
      if (response.user.role === 'school') {
        router.push('/dashboard/school')
      } else {
        router.push('/dashboard/student')
      }
    } catch (err) {
      setError(err instanceof Error ? err.message : 'ネットワークエラーが発生しました。もう一度お試しください。')
    } finally {
      setIsLoading(false)
    }
  }

  const logout = () => {
    localStorage.removeItem('token')
    setUser(null)
    setIsAuthenticated(false)
    router.push('/login')
  }

  const clearError = () => setError('')

  const requireAuth = (requiredRole?: 'school' | 'student') => {
    if (!isAuthenticated) {
      router.push('/login')
      return false
    }
    
    if (requiredRole && user?.role !== requiredRole) {
      router.push('/unauthorized')
      return false
    }
    
    return true
  }

  return {
    isLoading,
    error,
    user,
    isAuthenticated,
    register,
    login,
    logout,
    clearError,
    requireAuth,
  }
}