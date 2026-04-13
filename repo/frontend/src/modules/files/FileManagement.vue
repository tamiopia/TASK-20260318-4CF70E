<template>
  <div class="file-management">
    <div class="page-header">
      <h1>File Management</h1>
      <div class="header-actions">
        <button 
          @click="showUploadModal = true" 
          class="btn btn-primary"
          data-testid="upload-button"
        >
          <i class="fas fa-upload"></i> Upload File
        </button>
        <button 
          @click="showValidationModal = true" 
          class="btn btn-outline-info"
          data-testid="validate-file-button"
        >
          <i class="fas fa-check-circle"></i> Validate File
        </button>
      </div>
    </div>

    <!-- File Statistics -->
    <div class="stats-section">
      <div class="stats-grid">
        <div class="stat-card">
          <div class="stat-icon">
            <i class="fas fa-file"></i>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.total_files }}</div>
            <div class="stat-label">Total Files</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon">
            <i class="fas fa-database"></i>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ formatFileSize(stats.total_size) }}</div>
            <div class="stat-label">Total Size</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon">
            <i class="fas fa-copy"></i>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.duplicate_files }}</div>
            <div class="stat-label">Duplicates</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon">
            <i class="fas fa-save"></i>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ formatFileSize(stats.space_saved) }}</div>
            <div class="stat-label">Space Saved</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon">
            <i class="fas fa-shield-alt"></i>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.quarantined_files }}</div>
            <div class="stat-label">Quarantined</div>
          </div>
        </div>
        <div class="stat-card">
          <div class="stat-icon">
            <i class="fas fa-clock"></i>
          </div>
          <div class="stat-content">
            <div class="stat-number">{{ stats.pending_scans }}</div>
            <div class="stat-label">Pending Scans</div>
          </div>
        </div>
      </div>
    </div>

    <!-- Search and Filter Section -->
    <div class="filters-section">
      <div class="filters-grid">
        <div class="filter-group">
          <label for="searchFilter">Search Files</label>
          <input 
            id="searchFilter"
            v-model="filters.search" 
            @input="debouncedSearch"
            type="text" 
            placeholder="Search by filename or content..."
            class="form-control"
          >
        </div>
        
        <div class="filter-group">
          <label for="entityTypeFilter">Entity Type</label>
          <select 
            id="entityTypeFilter" 
            v-model="filters.entity_type" 
            @change="loadFiles"
            class="form-control"
          >
            <option value="">All Entities</option>
            <option value="candidate">Candidates</option>
            <option value="client">Clients</option>
            <option value="supplier">Suppliers</option>
            <option value="case">Cases</option>
          </select>
        </div>

        <div class="filter-group">
          <label for="mimeTypeFilter">MIME Type</label>
          <select 
            id="mimeTypeFilter" 
            v-model="filters.mime_type" 
            @change="loadFiles"
            class="form-control"
          >
            <option value="">All Types</option>
            <option value="application/pdf">PDF</option>
            <option value="application/msword">Word</option>
            <option value="application/vnd.openxmlformats-officedocument.wordprocessingml.document">Word 2007+</option>
            <option value="image/jpeg">JPEG</option>
            <option value="image/png">PNG</option>
            <option value="text/plain">Text</option>
          </select>
        </div>

        <div class="filter-group">
          <label for="attachmentTypeFilter">Attachment Type</label>
          <select 
            id="attachmentTypeFilter" 
            v-model="filters.attachment_type" 
            @change="loadFiles"
            class="form-control"
          >
            <option value="">All Types</option>
            <option value="resume">Resume</option>
            <option value="document">Document</option>
            <option value="photo">Photo</option>
            <option value="certificate">Certificate</option>
            <option value="other">Other</option>
          </select>
        </div>

        <div class="filter-group">
          <label for="dateFromFilter">From Date</label>
          <input
            id="dateFromFilter"
            v-model="filters.created_after"
            type="date"
            class="form-control"
            @change="loadFiles"
          >
        </div>

        <div class="filter-group">
          <label for="dateToFilter">To Date</label>
          <input
            id="dateToFilter"
            v-model="filters.created_before"
            type="date"
            class="form-control"
            @change="loadFiles"
          >
        </div>

        <div class="filter-group">
          <label>&nbsp;</label>
          <button @click="resetFilters" class="btn btn-secondary">Reset</button>
        </div>
      </div>
    </div>

    <!-- Files Table -->
    <div class="table-container">
      <div v-if="loading" class="loading">
        <i class="fas fa-spinner fa-spin"></i> Loading...
      </div>
      
      <div v-else-if="files.length === 0" class="no-data">
        <i class="fas fa-file"></i>
        <p>No files found</p>
      </div>
      
      <table v-else class="data-table">
        <thead>
          <tr>
            <th @click="sortBy('original_filename')" class="sortable">
              Filename 
              <i :class="getSortIcon('original_filename')"></i>
            </th>
            <th @click="sortBy('file_size')" class="sortable">
              Size 
              <i :class="getSortIcon('file_size')"></i>
            </th>
            <th>Type</th>
            <th>Entity</th>
            <th>Attachment Type</th>
            <th>Status</th>
            <th>Upload Date</th>
            <th>Downloads</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="file in files" :key="file.id">
            <td>
              <div class="file-info">
                <i :class="getFileIcon(file.mime_type)" class="file-icon"></i>
                <div class="file-details">
                  <div class="filename">{{ file.original_filename }}</div>
                  <div class="file-hash">{{ file.sha256_hash.substring(0, 12) }}...</div>
                </div>
              </div>
            </td>
            <td>{{ formatFileSize(file.file_size) }}</td>
            <td>
              <span class="mime-type-badge">{{ file.mime_type }}</span>
            </td>
            <td>
              <span class="entity-badge">{{ formatEntityType(file.entity_type) }}</span>
              <div v-if="file.entity_name" class="entity-name">{{ file.entity_name }}</div>
            </td>
            <td>
              <span v-if="file.attachment_type" class="attachment-type-badge">
                {{ file.attachment_type }}
              </span>
              <span v-else class="no-attachment">-</span>
            </td>
            <td>
              <div class="file-status">
                <span :class="['status-badge', file.status]">
                  {{ formatStatus(file.status) }}
                </span>
                <span v-if="file.quarantine" class="quarantine-badge">
                  <i class="fas fa-exclamation-triangle"></i> Quarantined
                </span>
              </div>
            </td>
            <td>{{ formatDate(file.created_at) }}</td>
            <td>{{ file.download_count || 0 }}</td>
            <td>
              <div class="action-buttons">
                <button 
                  @click="downloadFile(file)"
                  class="btn btn-sm btn-outline-primary"
                  title="Download"
                  :disabled="file.quarantine"
                >
                  <i class="fas fa-download"></i>
                </button>
                <button 
                  @click="viewFileInfo(file)"
                  class="btn btn-sm btn-outline-info"
                  title="View Info"
                >
                  <i class="fas fa-info-circle"></i>
                </button>
                <button 
                  v-if="file.status === 'pending' && !file.quarantine"
                  @click="scanFile(file)"
                  class="btn btn-sm btn-outline-success"
                  title="Scan for Viruses"
                >
                  <i class="fas fa-shield-alt"></i>
                </button>
                <button 
                  v-if="!file.quarantine"
                  @click="quarantineFile(file)"
                  class="btn btn-sm btn-outline-warning"
                  title="Quarantine"
                >
                  <i class="fas fa-ban"></i>
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Pagination -->
    <div v-if="totalPages > 1" class="pagination">
      <button 
        @click="currentPage--" 
        :disabled="currentPage === 1"
        class="btn btn-outline-primary"
      >
        Previous
      </button>
      <span class="page-info">
        Page {{ currentPage }} of {{ totalPages }} ({{ totalItems }} total)
      </span>
      <button 
        @click="currentPage++" 
        :disabled="currentPage === totalPages"
        class="btn btn-outline-primary"
      >
        Next
      </button>
    </div>

    <!-- Upload Modal -->
    <UploadModal 
      v-if="showUploadModal"
      @close="showUploadModal = false"
      @uploaded="handleFileUploaded"
    />

    <!-- Validation Modal -->
    <ValidationModal 
      v-if="showValidationModal"
      @close="showValidationModal = false"
    />

    <!-- File Info Modal -->
    <FileInfoModal
      v-if="showFileInfoModal"
      :file="selectedFile"
      @close="showFileInfoModal = false"
    />

    <!-- Quarantine Modal -->
    <QuarantineModal
      v-if="showQuarantineModal"
      :file="selectedFile"
      @close="showQuarantineModal = false"
      @quarantined="handleFileQuarantined"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed, watch } from 'vue'
import { useFilesStore } from '@/stores/files'
import { debounce } from '@/utils/helpers'
import UploadModal from './UploadModal.vue'
import ValidationModal from './ValidationModal.vue'
import FileInfoModal from './FileInfoModal.vue'
import QuarantineModal from './QuarantineModal.vue'

interface File {
  id: number
  sha256_hash: string
  file_size: number
  mime_type: string
  original_filename: string
  entity_type: string
  entity_id: number
  entity_name?: string
  attachment_type?: string
  status: string
  quarantine: boolean
  virus_scan_status: string
  created_at: string
  download_count: number
}

interface FileStats {
  total_files: number
  total_size: number
  duplicate_files: number
  space_saved: number
  quarantined_files: number
  pending_scans: number
}

const filesStore = useFilesStore()

// Reactive data
const files = ref<File[]>([])
const loading = ref(false)
const currentPage = ref(1)
const totalPages = ref(1)
const totalItems = ref(0)
const stats = ref<FileStats>({
  total_files: 0,
  total_size: 0,
  duplicate_files: 0,
  space_saved: 0,
  quarantined_files: 0,
  pending_scans: 0
})

const filters = reactive({
  search: '',
  entity_type: '',
  mime_type: '',
  attachment_type: '',
  created_after: '',
  created_before: ''
})

const sortField = ref('created_at')
const sortDirection = ref<'asc' | 'desc'>('desc')

// Modal states
const showUploadModal = ref(false)
const showValidationModal = ref(false)
const showFileInfoModal = ref(false)
const showQuarantineModal = ref(false)
const selectedFile = ref<File | null>(null)

// Computed
const debouncedSearch = computed(() => 
  debounce(() => {
    currentPage.value = 1
    loadFiles()
  }, 300)
)

// Methods
const loadFiles = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      limit: 20,
      search: filters.search || undefined,
      entity_type: filters.entity_type || undefined,
      mime_type: filters.mime_type || undefined,
      attachment_type: filters.attachment_type || undefined,
      created_after: filters.created_after || undefined,
      created_before: filters.created_before || undefined,
      sort_by: sortField.value,
      sort_direction: sortDirection.value
    }
    
    const response = await filesStore.getFiles(params)
    files.value = response.data
    totalPages.value = response.total_pages
    totalItems.value = response.total
  } catch (error) {
    console.error('Error loading files:', error)
  } finally {
    loading.value = false
  }
}

const loadStats = async () => {
  try {
    stats.value = await filesStore.getFileStatistics()
  } catch (error) {
    console.error('Error loading stats:', error)
  }
}

const sortBy = (field: string) => {
  if (sortField.value === field) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortField.value = field
    sortDirection.value = 'asc'
  }
  loadFiles()
}

const getSortIcon = (field: string) => {
  if (sortField.value !== field) return 'fas fa-sort'
  return sortDirection.value === 'asc' ? 'fas fa-sort-up' : 'fas fa-sort-down'
}

const resetFilters = () => {
  filters.search = ''
  filters.entity_type = ''
  filters.mime_type = ''
  filters.attachment_type = ''
  filters.created_after = ''
  filters.created_before = ''
  currentPage.value = 1
  loadFiles()
}

const downloadFile = async (file: File) => {
  try {
    await filesStore.downloadFile(file.id)
    // Update download count
    file.download_count = (file.download_count || 0) + 1
  } catch (error) {
    console.error('Error downloading file:', error)
  }
}

const viewFileInfo = (file: File) => {
  selectedFile.value = file
  showFileInfoModal.value = true
}

const scanFile = async (file: File) => {
  try {
    await filesStore.scanFile(file.blob_id)
    // Update file status
    file.virus_scan_status = 'clean'
    await loadFiles()
  } catch (error) {
    console.error('Error scanning file:', error)
  }
}

const quarantineFile = (file: File) => {
  selectedFile.value = file
  showQuarantineModal.value = true
}

const handleFileUploaded = () => {
  showUploadModal.value = false
  loadFiles()
  loadStats()
}

const handleFileQuarantined = () => {
  showQuarantineModal.value = false
  selectedFile.value = null
  loadFiles()
  loadStats()
}

const getFileIcon = (mimeType: string) => {
  if (mimeType.includes('pdf')) return 'fas fa-file-pdf'
  if (mimeType.includes('word') || mimeType.includes('document')) return 'fas fa-file-word'
  if (mimeType.includes('image')) return 'fas fa-file-image'
  if (mimeType.includes('text')) return 'fas fa-file-alt'
  if (mimeType.includes('excel') || mimeType.includes('spreadsheet')) return 'fas fa-file-excel'
  if (mimeType.includes('powerpoint') || mimeType.includes('presentation')) return 'fas fa-file-powerpoint'
  if (mimeType.includes('zip') || mimeType.includes('archive')) return 'fas fa-file-archive'
  return 'fas fa-file'
}

const formatFileSize = (bytes: number): string => {
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  if (bytes === 0) return '0 B'
  const i = Math.floor(Math.log(bytes) / Math.log(1024))
  return Math.round(bytes / Math.pow(1024, i) * 100) / 100 + ' ' + sizes[i]
}

const formatEntityType = (entityType: string) => {
  return entityType.charAt(0).toUpperCase() + entityType.slice(1)
}

const formatStatus = (status: string) => {
  return status.charAt(0).toUpperCase() + status.slice(1)
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString()
}

// Lifecycle
onMounted(() => {
  loadFiles()
  loadStats()
})

// Watchers
watch(currentPage, loadFiles)
</script>

<style scoped>
.file-management {
  padding: 1.5rem;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
}

.page-header h1 {
  margin: 0;
  color: #2c3e50;
}

.header-actions {
  display: flex;
  gap: 1rem;
}

.stats-section {
  margin-bottom: 2rem;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1rem;
}

.stat-card {
  background: white;
  border-radius: 8px;
  padding: 1.5rem;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
  display: flex;
  align-items: center;
  gap: 1rem;
}

.stat-icon {
  width: 48px;
  height: 48px;
  border-radius: 50%;
  background: #f8f9fa;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #007bff;
  font-size: 1.25rem;
}

.stat-content {
  flex: 1;
}

.stat-number {
  font-size: 1.5rem;
  font-weight: 700;
  color: #2c3e50;
  line-height: 1;
}

.stat-label {
  font-size: 0.875rem;
  color: #6c757d;
  margin-top: 0.25rem;
}

.filters-section {
  background: #f8f9fa;
  padding: 1rem;
  border-radius: 8px;
  margin-bottom: 2rem;
}

.filters-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1rem;
  align-items: end;
}

.filter-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-weight: 500;
  color: #495057;
}

.table-container {
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
  overflow: hidden;
}

.loading, .no-data {
  text-align: center;
  padding: 3rem;
  color: #6c757d;
}

.no-data i {
  font-size: 3rem;
  margin-bottom: 1rem;
  display: block;
}

.data-table {
  width: 100%;
  border-collapse: collapse;
}

.data-table th {
  background: #f8f9fa;
  padding: 1rem;
  text-align: left;
  font-weight: 600;
  color: #495057;
  border-bottom: 1px solid #dee2e6;
}

.data-table th.sortable {
  cursor: pointer;
  user-select: none;
}

.data-table th.sortable:hover {
  background: #e9ecef;
}

.data-table td {
  padding: 1rem;
  border-bottom: 1px solid #dee2e6;
}

.data-table tr:hover {
  background: #f8f9fa;
}

.file-info {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.file-icon {
  font-size: 1.5rem;
  color: #6c757d;
}

.file-details {
  flex: 1;
}

.filename {
  font-weight: 500;
  color: #2c3e50;
  margin-bottom: 0.25rem;
}

.file-hash {
  font-size: 0.75rem;
  font-family: monospace;
  color: #6c757d;
}

.mime-type-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 500;
  background: #e3f2fd;
  color: #1976d2;
}

.entity-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 500;
  background: #d1ecf1;
  color: #0c5460;
}

.entity-name {
  font-size: 0.75rem;
  color: #6c757d;
  margin-top: 0.25rem;
}

.attachment-type-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 500;
  background: #f8f9fa;
  color: #495057;
}

.no-attachment {
  font-style: italic;
  color: #6c757d;
}

.file-status {
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.status-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 500;
}

.status-badge.clean {
  background: #d4edda;
  color: #155724;
}

.status-badge.pending {
  background: #fff3cd;
  color: #856404;
}

.status-badge.infected {
  background: #f8d7da;
  color: #721c24;
}

.quarantine-badge {
  padding: 0.25rem 0.5rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 500;
  background: #f8d7da;
  color: #721c24;
}

.action-buttons {
  display: flex;
  gap: 0.5rem;
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 1rem;
  margin-top: 1.5rem;
}

.page-info {
  color: #6c757d;
}

/* Button styles */
.btn {
  padding: 0.5rem 1rem;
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

.btn-primary:hover {
  background: #0056b3;
}

.btn-outline-primary {
  background: transparent;
  border: 1px solid #007bff;
  color: #007bff;
}

.btn-outline-primary:hover {
  background: #007bff;
  color: white;
}

.btn-outline-info {
  background: transparent;
  border: 1px solid #17a2b8;
  color: #17a2b8;
}

.btn-outline-info:hover {
  background: #17a2b8;
  color: white;
}

.btn-outline-success {
  background: transparent;
  border: 1px solid #28a745;
  color: #28a745;
}

.btn-outline-success:hover {
  background: #28a745;
  color: white;
}

.btn-outline-warning {
  background: transparent;
  border: 1px solid #ffc107;
  color: #ffc107;
}

.btn-outline-warning:hover {
  background: #ffc107;
  color: #212529;
}

.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-sm {
  padding: 0.25rem 0.5rem;
  font-size: 0.875rem;
}

.form-control {
  padding: 0.5rem;
  border: 1px solid #ced4da;
  border-radius: 4px;
  font-size: 0.875rem;
}

.form-control:focus {
  outline: none;
  border-color: #007bff;
  box-shadow: 0 0 0 2px rgba(0,123,255,0.25);
}

/* Responsive design */
@media (max-width: 768px) {
  .page-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 1rem;
  }

  .header-actions {
    width: 100%;
    justify-content: flex-start;
  }

  .stats-grid {
    grid-template-columns: repeat(2, 1fr);
  }

  .filters-grid {
    grid-template-columns: 1fr;
  }

  .data-table {
    font-size: 0.875rem;
  }

  .data-table th,
  .data-table td {
    padding: 0.5rem;
  }

  .file-info {
    flex-direction: column;
    align-items: flex-start;
    gap: 0.5rem;
  }

  .file-status {
    flex-wrap: wrap;
  }

  .action-buttons {
    flex-wrap: wrap;
  }
}
</style>
