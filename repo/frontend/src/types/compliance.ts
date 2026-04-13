export interface Client {
  id: number
  name: string
  code: string
  contact_person?: string
  contact_phone?: string
  contact_email?: string
  address?: string
  status: 'active' | 'inactive'
  created_at: string
  updated_at: string
  institution_id: number
}

export interface Supplier {
  id: number
  name: string
  code: string
  license_number?: string
  contact_person?: string
  contact_phone?: string
  contact_email?: string
  address?: string
  status: 'active' | 'inactive'
  created_at: string
  updated_at: string
  institution_id: number
}

export interface QualificationProfile {
  id: number
  entity_type: 'client' | 'supplier'
  entity_id: number
  qualification_type: string
  qualification_number: string
  issue_date: string
  expiry_date?: string
  status: 'active' | 'expired' | 'suspended'
  document_path?: string
  created_at: string
  updated_at: string
  institution_id: number
}

export interface MedicationRestriction {
  id: number
  medication_name: string
  restriction_type: 'controlled' | 'prescription_only' | 'prohibited'
  restriction_reason: string
  effective_date: string
  expiry_date?: string
  status: 'active' | 'inactive'
  created_at: string
  updated_at: string
  institution_id: number
}

export interface PrescriptionRecord {
  id: number
  client_id: number
  medication_name: string
  prescription_required: boolean
  prescription_date: string
  prescribing_doctor?: string
  notes?: string
  status: 'active' | 'expired' | 'cancelled'
  created_at: string
  updated_at: string
  institution_id: number
}

export interface PurchaseLedger {
  id: number
  client_id: number
  supplier_id: number
  medication_name: string
  quantity: number
  unit_price: number
  total_amount: number
  purchase_date: string
  prescription_required: boolean
  prescription_reference?: string
  validation_status: 'pending' | 'validated' | 'rejected'
  validated_at?: string
  validated_by?: number
  notes?: string
  created_at: string
  updated_at: string
  institution_id: number
}
