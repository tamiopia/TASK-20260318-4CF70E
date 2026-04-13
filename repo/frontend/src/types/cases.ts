export interface Case {
  id: number
  case_number: string
  title: string
  description: string
  client_id: number
  supplier_id?: number
  status: CaseStatus
  priority: 'low' | 'medium' | 'high'
  assigned_to?: number
  due_date?: string
  created_at: string
  updated_at: string
  created_by: number
  updated_by?: number
  institution_id: number
}

export interface CaseAssignment {
  id: number
  case_id: number
  assigned_to: number
  assigned_by: number
  assigned_at: string
  notes?: string
  institution_id: number
}

export interface CaseProcessingRecord {
  id: number
  case_id: number
  action: string
  description: string
  processed_by: number
  processed_at: string
  metadata?: any
  institution_id: number
}

export interface CaseFee {
  id: number
  case_id: number
  fee_type: string
  amount: number
  currency: string
  description?: string
  created_at: string
  created_by: number
  institution_id: number
}

export interface CaseComment {
  id: number
  case_id: number
  comment: string
  commented_by: number
  commented_at: string
  is_internal: boolean
  institution_id: number
}

export type CaseStatus = 'open' | 'in_progress' | 'review' | 'closed' | 'cancelled'
