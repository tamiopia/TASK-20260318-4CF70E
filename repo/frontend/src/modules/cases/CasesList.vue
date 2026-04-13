<template>
  <div class="cases-list">
    <div class="page-header">
      <h1>Cases</h1>
      <button 
        @click="showCreateModal = true" 
        class="btn btn-primary"
        data-testid="add-case-button"
      >
        <i class="fas fa-plus"></i> New Case
      </button>
    </div>

    <!-- Search and Filter Section -->
    <div class="filters-section">
      <div class="filters-grid">
        <div class="filter-group">
          <label for="statusFilter">Status</label>
          <select 
            id="statusFilter" 
            v-model="filters.status" 
            @change="loadCases"
            class="form-control"
          >
            <option value="">All Status</option>
            <option value="draft">Draft</option>
            <option value="open">Open</option>
            <option value="in_progress">In Progress</option>
            <option value="under_review">Under Review</option>
            <option value="closed">Closed</option>
            <option value="cancelled">Cancelled</option>
          </select>
        </div>
        
        <div class="filter-group">
          <label for="typeFilter">Case Type</label>
          <select 
            id="typeFilter" 
            v-model="filters.type" 
            @change="loadCases"
            class="form-control"
          >
            <option value="">All Types</option>
            <option value="compliance">Compliance</option>
            <option value="recruitment">Recruitment</option>
            <option value="investigation">Investigation</option>
            <option value="audit">Audit</option>
            <option value="other">Other</option>
          </select>
        </div>

        <div class="filter-group">
          <label for="priorityFilter">Priority</label>
          <select 
            id="priorityFilter" 
            v-model="filters.priority" 
            @change="loadCases"
            class="form-control"
          >
            <option value="">All Priorities</option>
            <option value="low">Low</option>
            <option value="medium">Medium</option>
            <option value="high">High</option>
            <option value="urgent">Urgent</option>
          </select>
        </div>

        <div class="filter-group">
          <label for="assignedToFilter">Assigned To</label>
          <select 
            id="assignedToFilter" 
            v-model="filters.assigned_to" 
            @change="loadCases"
            class="form-control"
          >
            <option value="">All Assignments</option>
            <option value="unassigned">Unassigned</option>
            <option value="me">My Cases</option>
          </select>
        </div>

        <div class="filter-group">
          <label for="searchFilter">Search</label>
          <input 
            id="searchFilter"
            v-model="filters.search" 
            @input="debouncedSearch"
            type="text" 
            placeholder="Search by title, description, or case number..."
            class="form-control"
          >
        </div>
        
        <div class="filter-group">
          <label>&nbsp;</label>
          <button @click="resetFilters" class="btn btn-secondary">Reset</button>
        </div>
      </div>
    </div>

    <!-- Cases Table -->
    <div class="table-container">
      <div v-if="loading" class="loading">
        <i class="fas fa-spinner fa-spin"></i> Loading...
      </div>
      
      <div v-else-if="cases.length === 0" class="no-data">
        <i class="fas fa-folder-open"></i>
        <p>No cases found</p>
      </div>
      
      <table v-else class="data-table">
        <thead>
          <tr>
            <th @click="sortBy('case_number')" class="sortable">
              Case Number 
              <i :class="getSortIcon('case_number')"></i>
            </th>
            <th @click="sortBy('title')" class="sortable">
              Title 
              <i :class="getSortIcon('title')"></i>
            </th>
            <th>Type</th>
            <th>Priority</th>
            <th>Status</th>
            <th>Assigned To</th>
            <th>Due Date</th>
            <th>Created</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="case_ in cases" :key="case_.id" :class="getRowClass(case_)">
            <td>
              <router-link 
                :to="{ name: 'case-details', params: { id: case_.id } }"
                class="case-link"
                :data-case-number="case_.case_number"
              >
                {{ case_.case_number }}
              </router-link>
            </td>
            <td>
              <div class="case-title">
                <strong>{{ case_.title }}</strong>
                <p v-if="case_.description" class="case-description">
                  {{ truncateText(case_.description, 100) }}
                </p>
              </div>
            </td>
            <td>
              <span class="type-badge">{{ formatCaseType(case_.case_type) }}</span>
            </td>
            <td>
              <span :class="['priority-badge', case_.priority]">
                {{ formatPriority(case_.priority) }}
              </span>
            </td>
            <td>
              <span :class="['status-badge', case_.status]">
                {{ formatStatus(case_.status) }}
              </span>
            </td>
            <td>
              <div v-if="case_.assigned_to" class="assigned-user">
                <i class="fas fa-user"></i>
                {{ case_.assigned_to_name || 'User ' + case_.assigned_to }}
              </div>
              <span v-else class="unassigned">Unassigned</span>
            </td>
            <td>
              <div v-if="case_.due_date" :class="getDueDateClass(case_.due_date)">
                <i class="fas fa-calendar"></i>
                {{ formatDate(case_.due_date) }}
                <span class="days-remaining">
                  ({{ getDaysRemaining(case_.due_date) }})
                </span>
              </div>
              <span v-else class="no-due-date">No due date</span>
            </td>
            <td>{{ formatDate(case_.created_at) }}</td>
            <td>
              <div class="action-buttons">
                <button 
                  @click="viewCase(case_)"
                  class="btn btn-sm btn-outline-primary"
                  title="View Details"
                >
                  <i class="fas fa-eye"></i>
                </button>
                <button 
                  @click="editCase(case_)"
                  class="btn btn-sm btn-outline-info"
                  title="Edit"
                >
                  <i class="fas fa-edit"></i>
                </button>
                <button 
                  v-if="case_.status === 'draft'"
                  @click="deleteCase(case_)"
                  class="btn btn-sm btn-outline-danger"
                  title="Delete"
                >
                  <i class="fas fa-trash"></i>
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

    <!-- Create/Edit Modal -->
    <CaseModal 
      v-if="showCreateModal || showEditModal"
      :case="editingCase"
      :is-edit="showEditModal"
      @save="handleSaveCase"
      @cancel="closeModal"
    />

    <!-- Delete Confirmation Modal -->
    <DeleteConfirmationModal
      v-if="showDeleteModal"
      :item="deletingCase"
      item-type="case"
      @confirm="handleDeleteCase"
      @cancel="showDeleteModal = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed, watch } from 'vue'
import { useCasesStore } from '@/stores/cases'
import { debounce } from '@/utils/helpers'
import CaseModal from './CaseModal.vue'
import DeleteConfirmationModal from '@/components/DeleteConfirmationModal.vue'

interface Case {
  id: number
  case_number: string
  title: string
  description?: string
  case_type: string
  priority: string
  status: string
  assigned_to?: number
  assigned_to_name?: string
  due_date?: string
  created_at: string
  updated_at: string
}

const casesStore = useCasesStore()

// Reactive data
const cases = ref<Case[]>([])
const loading = ref(false)
const currentPage = ref(1)
const totalPages = ref(1)
const totalItems = ref(0)

const filters = reactive({
  status: '',
  type: '',
  priority: '',
  assigned_to: '',
  search: ''
})

const sortField = ref('created_at')
const sortDirection = ref<'asc' | 'desc'>('desc')

// Modal states
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showDeleteModal = ref(false)
const editingCase = ref<Case | null>(null)
const deletingCase = ref<Case | null>(null)

// Computed
const debouncedSearch = computed(() => 
  debounce(() => {
    currentPage.value = 1
    loadCases()
  }, 300)
)

// Methods
const loadCases = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      limit: 20,
      status: filters.status || undefined,
      case_type: filters.type || undefined,
      priority: filters.priority || undefined,
      assigned_to: filters.assigned_to || undefined,
      search: filters.search || undefined,
      sort_by: sortField.value,
      sort_direction: sortDirection.value
    }
    
    const response = await casesStore.getCases(params)
    cases.value = response.data
    totalPages.value = response.total_pages
    totalItems.value = response.total
  } catch (error) {
    console.error('Error loading cases:', error)
  } finally {
    loading.value = false
  }
}

const sortBy = (field: string) => {
  if (sortField.value === field) {
    sortDirection.value = sortDirection.value === 'asc' ? 'desc' : 'asc'
  } else {
    sortField.value = field
    sortDirection.value = 'asc'
  }
  loadCases()
}

const getSortIcon = (field: string) => {
  if (sortField.value !== field) return 'fas fa-sort'
  return sortDirection.value === 'asc' ? 'fas fa-sort-up' : 'fas fa-sort-down'
}

const resetFilters = () => {
  filters.status = ''
  filters.type = ''
  filters.priority = ''
  filters.assigned_to = ''
  filters.search = ''
  currentPage.value = 1
  loadCases()
}

const getRowClass = (case_: Case) => {
  const classes = []
  if (case_.priority === 'urgent') classes.push('urgent-case')
  if (case_.priority === 'high') classes.push('high-priority-case')
  if (case_.status === 'overdue') classes.push('overdue-case')
  return classes.join(' ')
}

const getDueDateClass = (dueDate: string) => {
  const daysUntil = getDaysRemaining(dueDate)
  if (daysUntil.includes('Overdue')) return 'overdue'
  if (daysUntil.includes('Today')) return 'due-today'
  if (daysUntil.includes('Tomorrow')) return 'due-soon'
  if (parseInt(daysUntil) <= 3) return 'due-soon'
  return 'normal'
}

const getDaysRemaining = (dueDate: string): string => {
  const today = new Date()
  const due = new Date(dueDate)
  const diffTime = due.getTime() - today.getTime()
  const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))

  if (diffDays < 0) return 'Overdue'
  if (diffDays === 0) return 'Today'
  if (diffDays === 1) return 'Tomorrow'
  return `${diffDays} days`
}

const truncateText = (text: string, maxLength: number): string => {
  if (text.length <= maxLength) return text
  return text.substring(0, maxLength) + '...'
}

const viewCase = (case_: Case) => {
  // Navigate to case details
  // This could also open a modal if preferred
  console.log('View case:', case_)
}

const editCase = (case_: Case) => {
  editingCase.value = { ...case_ }
  showEditModal.value = true
}

const deleteCase = (case_: Case) => {
  deletingCase.value = case_
  showDeleteModal.value = true
}

const handleSaveCase = async (caseData: Partial<Case>) => {
  try {
    if (showEditModal.value && editingCase.value) {
      await casesStore.updateCase(editingCase.value.id, caseData)
    } else {
      await casesStore.createCase(caseData)
    }
    await loadCases()
    closeModal()
  } catch (error) {
    console.error('Error saving case:', error)
  }
}

const handleDeleteCase = async () => {
  if (!deletingCase.value) return

  try {
    await casesStore.deleteCase(deletingCase.value.id)
    await loadCases()
    showDeleteModal.value = false
    deletingCase.value = null
  } catch (error) {
    console.error('Error deleting case:', error)
  }
}

const closeModal = () => {
  showCreateModal.value = false
  showEditModal.value = false
  editingCase.value = null
}

const formatCaseType = (type: string) => {
  return type.charAt(0).toUpperCase() + type.slice(1)
}

const formatPriority = (priority: string) => {
  return priority.charAt(0).toUpperCase() + priority.slice(1)
}

const formatStatus = (status: string) => {
  return status.split('_').map(word => word.charAt(0).toUpperCase() + word.slice(1)).join(' ')
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString()
}

// Lifecycle
onMounted(() => {
  loadCases()
})

// Watchers
watch(currentPage, loadCases)
</script>

<style scoped>
.cases-list {
  padding: 1.5rem;
}

.page-header {
  display: flex;
  justify-content: between;
  align-items: center;
  margin-bottom: 2rem;
}

.page-header h1 {
  margin: 0;
  color: #2c3e50;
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

.data-table tr.urgent-case {
  border-left: 4px solid #dc3545;
}

.data-table tr.high-priority-case {
  border-left: 4px solid #ffc107;
}

.data-table tr.overdue-case {
  border-left: 4px solid #dc3545;
  background: #fff5f5;
}

.case-link {
  color: #007bff;
  text-decoration: none;
  font-weight: 500;
  font-family: monospace;
}

.case-link:hover {
  text-decoration: underline;
}

.case-title strong {
  display: block;
  margin-bottom: 0.25rem;
}

.case-description {
  margin: 0;
  font-size: 0.875rem;
  color: #6c757d;
  line-height: 1.4;
}

.type-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 500;
  background: #e3f2fd;
  color: #1976d2;
}

.priority-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.875rem;
  font-weight: 500;
}

.priority-badge.urgent {
  background: #f8d7da;
  color: #721c24;
}

.priority-badge.high {
  background: #fff3cd;
  color: #856404;
}

.priority-badge.medium {
  background: #d1ecf1;
  color: #0c5460;
}

.priority-badge.low {
  background: #d4edda;
  color: #155724;
}

.status-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.875rem;
  font-weight: 500;
}

.status-badge.draft {
  background: #f8f9fa;
  color: #495057;
}

.status-badge.open {
  background: #cce5ff;
  color: #004085;
}

.status-badge.in_progress {
  background: #fff3cd;
  color: #856404;
}

.status-badge.under_review {
  background: #e2e3e5;
  color: #383d41;
}

.status-badge.closed {
  background: #d4edda;
  color: #155724;
}

.status-badge.cancelled {
  background: #f8d7da;
  color: #721c24;
}

.assigned-user {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.875rem;
  color: #495057;
}

.unassigned {
  font-size: 0.875rem;
  color: #6c757d;
  font-style: italic;
}

.due-date {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.due-date i {
  font-size: 0.875rem;
  color: #6c757d;
}

.days-remaining {
  font-size: 0.75rem;
  font-weight: 500;
}

.due-date.overdue .days-remaining {
  color: #dc3545;
}

.due-date.due-today .days-remaining {
  color: #ffc107;
}

.due-date.due-soon .days-remaining {
  color: #fd7e14;
}

.due-date.normal .days-remaining {
  color: #28a745;
}

.no-due-date {
  font-size: 0.875rem;
  color: #6c757d;
  font-style: italic;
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

.btn-secondary {
  background: #6c757d;
  color: white;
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

.btn-outline-danger {
  background: transparent;
  border: 1px solid #dc3545;
  color: #dc3545;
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

  .case-description {
    display: none;
  }

  .assigned-user {
    flex-direction: column;
    align-items: flex-start;
    gap: 0.25rem;
  }

  .due-date {
    font-size: 0.75rem;
  }

  .action-buttons {
    flex-direction: column;
    gap: 0.25rem;
  }
}
</style>
