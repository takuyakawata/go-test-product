import { Certificate, CertificateCreateRequest, ApiError } from '@/types'

const API_BASE_URL = process.env.NEXT_PUBLIC_BACKEND_URL || 'http://localhost:8080'

export class CertificateService {
  private static getAuthHeaders(): HeadersInit {
    const token = localStorage.getItem('token')
    return {
      'Content-Type': 'application/json',
      'Authorization': `Bearer ${token}`,
    }
  }

  private static async request<T>(
    endpoint: string,
    options: RequestInit = {}
  ): Promise<T> {
    const url = `${API_BASE_URL}${endpoint}`
    
    const response = await fetch(url, {
      headers: {
        ...this.getAuthHeaders(),
        ...options.headers,
      },
      ...options,
    })

    const data = await response.json()

    if (!response.ok) {
      const error = data as ApiError
      throw new Error(error.error || 'An error occurred')
    }

    return data as T
  }

  static async create(request: CertificateCreateRequest): Promise<Certificate> {
    return this.request<Certificate>('/api/certificates', {
      method: 'POST',
      body: JSON.stringify(request),
    })
  }

  static async list(): Promise<Certificate[]> {
    return this.request<Certificate[]>('/api/certificates', {
      method: 'GET',
    })
  }

  static async getById(id: string): Promise<Certificate> {
    return this.request<Certificate>(`/api/certificates/${id}`, {
      method: 'GET',
    })
  }
}