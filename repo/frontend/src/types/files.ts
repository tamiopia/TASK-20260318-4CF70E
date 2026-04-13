export interface File {
  id: number
  original_name: string
  stored_name: string
  mime_type: string
  size: number
  checksum: string
  path: string
  blob_id: string
  status: 'uploading' | 'completed' | 'quarantined' | 'deleted'
  upload_session_id?: number
  created_at: string
  updated_at: string
  created_by: number
  institution_id: number
}

export interface FileReference {
  id: number
  file_id: number
  entity_type: string
  entity_id: number
  reference_type: string
  reference_data?: any
  created_at: string
  created_by: number
  institution_id: number
}

export interface AttachmentIndex {
  id: number
  file_id: number
  entity_type: string
  entity_id: number
  attachment_type: string
  metadata?: any
  created_at: string
  created_by: number
  institution_id: number
}

export interface UploadSession {
  id: number
  session_token: string
  original_name: string
  total_size: number
  uploaded_size: number
  chunk_size: number
  total_chunks: number
  uploaded_chunks: number
  status: 'initiated' | 'uploading' | 'completed' | 'failed' | 'expired'
  expires_at?: string
  created_at: string
  created_by: number
  institution_id: number
}

export interface FileStatistics {
  total_files: number
  total_size: number
  total_chunks: number
  active_sessions: number
  files_by_status: {
    uploading: number
    completed: number
    quarantined: number
    deleted: number
  }
  files_by_type: {
    document: number
    image: number
    video: number
    audio: number
    other: number
  }
  storage_usage: {
    used: number
    available: number
    percentage: number
  }
}
