export interface User {
  id: string
  name: string
  email: string
  role: 'school' | 'student'
  created_at: string
  updated_at: string
}

export interface ApiError {
  error: string
}

export interface AuthResponse {
  token: string
  user: User
}