<template>
  <div class="modal-overlay" @click="handleOverlayClick">
    <div class="modal-content large" @click.stop>
      <div class="modal-header">
        <h2>Upload File</h2>
        <button @click="$emit('close')" class="close-button">
          <i class="fas fa-times"></i>
        </button>
      </div>

      <div class="modal-body">
        <!-- File Selection -->
        <div class="upload-section">
          <div 
            class="drop-zone"
            :class="{ 'drag-over': isDragOver, 'uploading': isUploading }"
            @drop="handleDrop"
            @dragover="handleDragOver"
            @dragleave="handleDragLeave"
            @click="triggerFileInput"
          >
            <div class="drop-zone-content">
              <i class="fas fa-cloud-upload-alt upload-icon"></i>
              <h3>Drop file here or click to browse</h3>
              <p>Maximum file size: {{ maxFileSize }}MB</p>
              <p>Supported formats: PDF, DOC, DOCX, JPG, PNG, TXT</p>
            </div>
            <input
              ref="fileInput"
              type="file"
              @change="handleFileSelect"
              :accept="acceptedFormats"
              style="display: none"
            >
          </div>
        </div>

        <!-- File Validation -->
        <div v-if="selectedFile" class="file-validation">
          <h3>File Validation</h3>
          <div class="validation-result" :class="{ 'valid': validationResult?.isValid, 'invalid': !validationResult?.isValid }">
            <div class="validation-header">
              <i :class="validationResult?.isValid ? 'fas fa-check-circle' : 'fas fa-times-circle'"></i>
              <span>{{ validationResult?.isValid ? 'Valid' : 'Invalid' }}</span>
            </div>
            <div v-if="!validationResult?.isValid" class="validation-error">
              {{ validationResult?.reason }}
            </div>
            <div v-else class="validation-details">
              <p><strong>Category:</strong> {{ validationResult?.category }}</p>
              <p><strong>Max Size:</strong> {{ formatFileSize(validationResult?.maxSize || 0) }}</p>
            </div>
          </div>
        </div>

        <!-- Upload Progress -->
        <div v-if="uploadSession" class="upload-progress">
          <h3>Upload Progress</h3>
          <div class="progress-info">
            <div class="file-info">
              <strong>{{ uploadSession.original_filename }}</strong>
              <span>{{ formatFileSize(uploadSession.file_size) }}</span>
            </div>
            <div class="session-info">
              <span>Session: {{ uploadSession.session_token.substring(0, 8) }}...</span>
              <span>Expires: {{ formatDate(uploadSession.expires_at) }}</span>
            </div>
          </div>
          
          <div class="progress-bar-container">
            <div class="progress-bar">
              <div 
                class="progress-fill"
                :style="{ width: uploadProgress + '%' }"
              ></div>
            </div>
            <span class="progress-text">
              {{ uploadSession.uploaded_chunks }} / {{ uploadSession.total_chunks }} chunks
            </span>
          </div>

          <div v-if="uploadError" class="upload-error">
            <i class="fas fa-exclamation-triangle"></i>
            <span>{{ uploadError }}</span>
          </div>
        </div>

        <!-- File Reference -->
        <div v-if="uploadComplete && !uploadError" class="file-reference">
          <h3>File Reference</h3>
          <div class="reference-form">
            <div class="form-grid">
              <div class="form-group">
                <label for="entityType">Entity Type *</label>
                <select
                  id="entityType"
                  v-model="referenceData.entity_type"
                  class="form-control"
                  required
                >
                  <option value="">Select entity type</option>
                  <option value="candidate">Candidate</option>
                  <option value="client">Client</option>
                  <option value="supplier">Supplier</option>
                  <option value="case">Case</option>
                </select>
              </div>

              <div class="form-group">
                <label for="entityId">Entity ID *</label>
                <input
                  id="entityId"
                  v-model.number="referenceData.entity_id"
                  type="number"
                  class="form-control"
                  placeholder="Enter entity ID"
                  required
                >
              </div>

              <div class="form-group">
                <label for="referenceType">Reference Type *</label>
                <select
                  id="referenceType"
                  v-model="referenceData.reference_type"
                  class="form-control"
                  required
                >
                  <option value="">Select reference type</option>
                  <option value="document">Document</option>
                  <option value="resume">Resume</option>
                  <option value="photo">Photo</option>
                  <option value="certificate">Certificate</option>
                  <option value="other">Other</option>
                </select>
              </div>

              <div class="form-group">
                <label for="referenceName">Reference Name</label>
                <input
                  id="referenceName"
                  v-model="referenceData.reference_name"
                  type="text"
                  class="form-control"
                  placeholder="Enter reference name"
                >
              </div>

              <div class="form-group full-width">
                <label for="description">Description</label>
                <textarea
                  id="description"
                  v-model="referenceData.description"
                  class="form-control"
                  rows="3"
                  placeholder="Enter description"
                ></textarea>
              </div>

              <div class="form-group">
                <label for="expiresAt">Expires At</label>
                <input
                  id="expiresAt"
                  v-model="referenceData.expires_at"
                  type="date"
                  class="form-control"
                >
              </div>

              <div class="form-group">
                <label>
                  <input
                    type="checkbox"
                    v-model="referenceData.is_public"
                  >
                  Public
                </label>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div class="modal-footer">
        <button @click="$emit('close')" class="btn btn-secondary">
          Cancel
        </button>
        <button 
          v-if="!uploadSession"
          @click="startUpload"
          class="btn btn-primary"
          :disabled="!selectedFile || !validationResult?.isValid"
        >
          Start Upload
        </button>
        <button 
          v-if="uploadSession && !uploadComplete"
          @click="cancelUpload"
          class="btn btn-danger"
        >
          Cancel Upload
        </button>
        <button 
          v-if="uploadComplete && !uploadError"
          @click="createReference"
          class="btn btn-primary"
          :disabled="!referenceData.entity_type || !referenceData.entity_id || !referenceData.reference_type"
        >
          Save Reference
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed } from 'vue'
import { useFilesStore } from '@/stores/files'

interface FileValidationResult {
  isValid: boolean
  maxSize?: number
  category?: string
  reason?: string
}

interface UploadSession {
  id: number
  session_token: string
  original_filename: string
  file_size: number
  chunk_size: number
  total_chunks: number
  uploaded_chunks: number
  status: string
  expires_at: string
}

const filesStore = useFilesStore()

// Reactive data
const fileInput = ref<HTMLInputElement>()
const selectedFile = ref<File | null>(null)
const validationResult = ref<FileValidationResult | null>(null)
const uploadSession = ref<UploadSession | null>(null)
const uploadProgress = ref(0)
const uploadComplete = ref(false)
const uploadError = ref('')
const isUploading = ref(false)
const isDragOver = ref(false)

const referenceData = reactive({
  entity_type: '',
  entity_id: 0,
  reference_type: '',
  reference_name: '',
  description: '',
  expires_at: '',
  is_public: false
})

// Computed
const maxFileSize = computed(() => 100) // 100MB
const acceptedFormats = computed(() => '.pdf,.doc,.docx,.jpg,.jpeg,.png,.txt')

// Methods
const triggerFileInput = () => {
  fileInput.value?.click()
}

const handleFileSelect = (event: Event) => {
  const target = event.target as HTMLInputElement
  const file = target.files?.[0]
  if (file) {
    handleFile(file)
  }
}

const handleDragOver = (event: DragEvent) => {
  event.preventDefault()
  isDragOver.value = true
}

const handleDragLeave = (event: DragEvent) => {
  event.preventDefault()
  isDragOver.value = false
}

const handleDrop = (event: DragEvent) => {
  event.preventDefault()
  isDragOver.value = false
  
  const file = event.dataTransfer?.files[0]
  if (file) {
    handleFile(file)
  }
}

const handleFile = async (file: File) => {
  selectedFile.value = file
  
  // Validate file
  try {
    validationResult.value = await filesStore.validateFile({
      filename: file.name,
      file_size: file.size,
      mime_type: file.type
    })
  } catch (error) {
    validationResult.value = {
      isValid: false,
      reason: 'Validation failed'
    }
  }
}

const startUpload = async () => {
  if (!selectedFile.value || !validationResult.value?.isValid) return

  isUploading.value = true
  uploadError.value = ''

  try {
    // Initiate upload
    const session = await filesStore.initiateUpload({
      original_filename: selectedFile.value.name,
      file_size: selectedFile.value.size,
      mime_type: selectedFile.value.type,
      chunk_size: 1024 * 1024 // 1MB chunks
    })

    uploadSession.value = session
    await uploadFileInChunks()
  } catch (error) {
    uploadError.value = 'Failed to initiate upload'
    isUploading.value = false
  }
}

const uploadFileInChunks = async () => {
  if (!selectedFile.value || !uploadSession.value) return

  const file = selectedFile.value
  const chunkSize = uploadSession.value.chunk_size
  const totalChunks = uploadSession.value.total_chunks

  for (let chunkNumber = 1; chunkNumber <= totalChunks; chunkNumber++) {
    const start = (chunkNumber - 1) * chunkSize
    const end = Math.min(chunkNumber * chunkSize, file.size)
    const chunk = file.slice(start, end)

    try {
      await filesStore.uploadChunk({
        session_token: uploadSession.value.session_token,
        chunk_number: chunkNumber,
        chunk_data: await chunk.arrayBuffer(),
        chunk_hash: await calculateChunkHash(chunk)
      })

      uploadProgress.value = (chunkNumber / totalChunks) * 100
      uploadSession.value.uploaded_chunks = chunkNumber
    } catch (error) {
      uploadError.value = `Failed to upload chunk ${chunkNumber}`
      isUploading.value = false
      return
    }
  }

  // Complete upload
  try {
    const fileHash = await calculateFileHash(file)
    await filesStore.completeUpload({
      session_token: uploadSession.value.session_token,
      sha256_hash: fileHash
    })

    uploadComplete.value = true
    isUploading.value = false
  } catch (error) {
    uploadError.value = 'Failed to complete upload'
    isUploading.value = false
  }
}

const calculateChunkHash = async (chunk: Blob): Promise<string> => {
  const buffer = await chunk.arrayBuffer()
  const hashBuffer = await crypto.subtle.digest('SHA-256', buffer)
  const hashArray = Array.from(new Uint8Array(hashBuffer))
  return hashArray.map(b => b.toString(16).padStart(2, '0')).join('')
}

const calculateFileHash = async (file: File): Promise<string> => {
  const buffer = await file.arrayBuffer()
  const hashBuffer = await crypto.subtle.digest('SHA-256', buffer)
  const hashArray = Array.from(new Uint8Array(hashBuffer))
  return hashArray.map(b => b.toString(16).padStart(2, '0')).join('')
}

const cancelUpload = () => {
  uploadSession.value = null
  uploadProgress.value = 0
  uploadComplete.value = false
  uploadError.value = ''
  isUploading.value = false
  selectedFile.value = null
  validationResult.value = null
}

const createReference = async () => {
  if (!uploadSession.value) return

  try {
    await filesStore.createFileReference({
      blob_id: uploadSession.value.id,
      entity_type: referenceData.entity_type,
      entity_id: referenceData.entity_id,
      reference_type: referenceData.reference_type,
      reference_name: referenceData.reference_name,
      description: referenceData.description,
      is_public: referenceData.is_public,
      expires_at: referenceData.expires_at ? new Date(referenceData.expires_at).toISOString() : undefined
    })

    emit('uploaded')
  } catch (error) {
    uploadError.value = 'Failed to create file reference'
  }
}

const formatFileSize = (bytes: number): string => {
  const sizes = ['B', 'KB', 'MB', 'GB']
  if (bytes === 0) return '0 B'
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return Math.round(bytes / Math.pow(1024, i) * 100) / 100 + ' ' + sizes[i]
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString()
}

const handleOverlayClick = (event: MouseEvent) => {
  if (event.target === event.currentTarget) {
    emit('close')
  }
}

const emit = defineEmits<{
  close: []
  uploaded: []
}>()
</script>

<style scoped>
.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal-content.large {
  background: white;
  border-radius: 8px;
  width: 90%;
  max-width: 800px;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1.5rem;
  border-bottom: 1px solid #dee2e6;
}

.modal-header h2 {
  margin: 0;
  color: #2c3e50;
}

.close-button {
  background: none;
  border: none;
  font-size: 1.5rem;
  color: #6c757d;
  cursor: pointer;
  padding: 0.5rem;
  border-radius: 4px;
}

.close-button:hover {
  background: #f8f9fa;
  color: #495057;
}

.modal-body {
  padding: 1.5rem;
}

.upload-section {
  margin-bottom: 2rem;
}

.drop-zone {
  border: 2px dashed #ced4da;
  border-radius: 8px;
  padding: 3rem;
  text-align: center;
  cursor: pointer;
  transition: all 0.3s;
}

.drop-zone:hover,
.drop-zone.drag-over {
  border-color: #007bff;
  background: #f8f9fa;
}

.drop-zone.uploading {
  border-color: #28a745;
  background: #f8fff8;
}

.drop-zone-content h3 {
  margin: 1rem 0;
  color: #495057;
}

.drop-zone-content p {
  margin: 0.5rem 0;
  color: #6c757d;
  font-size: 0.875rem;
}

.upload-icon {
  font-size: 3rem;
  color: #007bff;
  margin-bottom: 1rem;
}

.file-validation,
.upload-progress,
.file-reference {
  margin-bottom: 2rem;
}

.file-validation h3,
.upload-progress h3,
.file-reference h3 {
  margin-bottom: 1rem;
  color: #495057;
}

.validation-result {
  padding: 1rem;
  border-radius: 8px;
  margin-bottom: 1rem;
}

.validation-result.valid {
  background: #d4edda;
  border: 1px solid #c3e6cb;
  color: #155724;
}

.validation-result.invalid {
  background: #f8d7da;
  border: 1px solid #f5c6cb;
  color: #721c24;
}

.validation-header {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-weight: 500;
  margin-bottom: 0.5rem;
}

.validation-error {
  font-weight: 500;
}

.validation-details p {
  margin: 0.25rem 0;
  font-size: 0.875rem;
}

.progress-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
  flex-wrap: wrap;
  gap: 1rem;
}

.file-info strong,
.session-info span {
  display: block;
  font-size: 0.875rem;
  color: #495057;
}

.progress-bar-container {
  display: flex;
  align-items: center;
  gap: 1rem;
  margin-bottom: 1rem;
}

.progress-bar {
  flex: 1;
  height: 8px;
  background: #e9ecef;
  border-radius: 4px;
  overflow: hidden;
}

.progress-fill {
  height: 100%;
  background: #007bff;
  transition: width 0.3s;
}

.progress-text {
  font-size: 0.875rem;
  color: #495057;
  min-width: 100px;
}

.upload-error {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  color: #dc3545;
  font-weight: 500;
}

.reference-form {
  background: #f8f9fa;
  padding: 1.5rem;
  border-radius: 8px;
}

.form-grid {
  display: grid;
  grid-template-columns: repeat(2, 1fr);
  gap: 1rem;
}

.form-group {
  display: flex;
  flex-direction: column;
}

.form-group.full-width {
  grid-column: 1 / -1;
}

.form-group label {
  margin-bottom: 0.5rem;
  font-weight: 500;
  color: #495057;
}

.form-control {
  padding: 0.75rem;
  border: 1px solid #ced4da;
  border-radius: 4px;
  font-size: 0.875rem;
}

.form-control:focus {
  outline: none;
  border-color: #007bff;
  box-shadow: 0 0 0 2px rgba(0, 123, 255, 0.25);
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  padding: 1.5rem;
  border-top: 1px solid #dee2e6;
}

.btn {
  padding: 0.75rem 1.5rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-weight: 500;
  transition: all 0.2s;
}

.btn-primary {
  background: #007bff;
  color: white;
}

.btn-primary:hover:not(:disabled) {
  background: #0056b3;
}

.btn-secondary {
  background: #6c757d;
  color: white;
}

.btn-secondary:hover {
  background: #545b62;
}

.btn-danger {
  background: #dc3545;
  color: white;
}

.btn-danger:hover {
  background: #c82333;
}

.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

/* Responsive design */
@media (max-width: 768px) {
  .modal-content.large {
    width: 95%;
    margin: 1rem;
  }

  .drop-zone {
    padding: 2rem;
  }

  .upload-icon {
    font-size: 2rem;
  }

  .progress-info {
    flex-direction: column;
    align-items: flex-start;
  }

  .form-grid {
    grid-template-columns: 1fr;
  }

  .modal-footer {
    flex-direction: column;
  }

  .modal-footer .btn {
    width: 100%;
  }
}
</style>
