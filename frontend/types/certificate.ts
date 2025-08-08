export interface Certificate {
  id: string
  issuer_id: string
  owner_id: string
  type: string
  content: Record<string, any>
  issued_at: string
  blockchain_tx_id: string
  block_height: number
  created_at: string
}

export interface CertificateCreateRequest {
  owner_id: string
  type: string
  content: Record<string, any>
  issued_at?: string
}

export interface CertificateListResponse {
  certificates: Certificate[]
}

export type CertificateType = 'diploma' | 'transcript' | 'achievement' | 'attendance'