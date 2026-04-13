<template>
  <div class="medication-restrictions">
    <div class="page-header">
      <h1>Medication Restrictions</h1>
      <button 
        @click="showCreateModal = true" 
        class="btn btn-primary"
        data-testid="add-restriction-button"
      >
        <i class="fas fa-plus"></i> Add Restriction
      </button>
    </div>

    <!-- Search and Filter Section -->
    <div class="filters-section">
      <div class="filters-grid">
        <div class="filter-group">
          <label for="searchFilter">Search Medication</label>
          <input 
            id="searchFilter"
            v-model="filters.search" 
            @input="debouncedSearch"
            type="text" 
            placeholder="Search by name or code..."
            class="form-control"
          >
        </div>
        
        <div class="filter-group">
          <label for="typeFilter">Restriction Type</label>
          <select 
            id="typeFilter" 
            v-model="filters.type" 
            @change="loadRestrictions"
            class="form-control"
          >
            <option value="">All Types</option>
            <option value="prescription_required">Prescription Required</option>
            <option value="controlled_substance">Controlled Substance</option>
            <option value="restricted_quantity">Restricted Quantity</option>
            <option value="age_restricted">Age Restricted</option>
            <option value="license_required">License Required</option>
          </select>
        </div>

        <div class="filter-group">
          <label for="statusFilter">Status</label>
          <select 
            id="statusFilter" 
            v-model="filters.status" 
            @change="loadRestrictions"
            class="form-control"
          >
            <option value="">All Status</option>
            <option value="active">Active</option>
            <option value="inactive">Inactive</option>
          </select>
        </div>
        
        <div class="filter-group">
          <label>&nbsp;</label>
          <button @click="resetFilters" class="btn btn-secondary">Reset</button>
        </div>
      </div>
    </div>

    <!-- Restrictions Check Tool -->
    <div class="check-tool-section">
      <h3>Check Medication Restrictions</h3>
      <div class="check-form">
        <div class="check-form-grid">
          <div class="form-group">
            <label for="medicationName">Medication Name *</label>
            <input
              id="medicationName"
              v-model="checkForm.medication_name"
              type="text"
              class="form-control"
              placeholder="Enter medication name"
              required
            >
          </div>

          <div class="form-group">
            <label for="medicationCode">Medication Code</label>
            <input
              id="medicationCode"
              v-model="checkForm.medication_code"
              type="text"
              class="form-control"
              placeholder="Enter medication code (optional)"
            >
          </div>

          <div class="form-group">
            <label for="quantity">Quantity</label>
            <input
              id="quantity"
              v-model.number="checkForm.quantity"
              type="number"
              min="1"
              class="form-control"
              placeholder="Enter quantity"
            >
          </div>

          <div class="form-group">
            <label for="daysSupply">Days Supply</label>
            <input
              id="daysSupply"
              v-model.number="checkForm.days_supply"
              type="number"
              min="1"
              class="form-control"
              placeholder="Enter days supply (optional)"
            >
          </div>

          <div class="form-group">
            <label for="clientAge">Client Age</label>
            <input
              id="clientAge"
              v-model.number="checkForm.client_age"
              type="number"
              min="0"
              class="form-control"
              placeholder="Enter client age (optional)"
            >
          </div>

          <div class="form-group">
            <label>&nbsp;</label>
            <button 
              @click="checkRestriction" 
              class="btn btn-primary"
              :disabled="isChecking || !checkForm.medication_name"
            >
              <i v-if="isChecking" class="fas fa-spinner fa-spin"></i>
              Check Restriction
            </button>
          </div>
        </div>

        <!-- Check Results -->
        <div v-if="checkResult" class="check-results">
          <div :class="['result-card', checkResult.allowed ? 'allowed' : 'not-allowed']">
            <div class="result-header">
              <i :class="checkResult.allowed ? 'fas fa-check-circle' : 'fas fa-times-circle'"></i>
              <h4>{{ checkResult.allowed ? 'Allowed' : 'Not Allowed' }}</h4>
            </div>
            
            <div v-if="checkResult.reason" class="result-reason">
              <strong>Reason:</strong> {{ checkResult.reason }}
            </div>

            <div v-if="checkResult.restriction_type" class="result-details">
              <p><strong>Restriction Type:</strong> {{ formatRestrictionType(checkResult.restriction_type) }}</p>
              <p v-if="checkResult.max_quantity"><strong>Maximum Quantity:</strong> {{ checkResult.max_quantity }}</p>
              <p v-if="checkResult.max_days_supply"><strong>Maximum Days Supply:</strong> {{ checkResult.max_days_supply }}</p>
              <p v-if="checkResult.required_licenses && checkResult.required_licenses.length > 0">
                <strong>Required Licenses:</strong>
                <span v-for="license in checkResult.required_licenses" :key="license" class="license-tag">
                  {{ license }}
                </span>
              </p>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Restrictions Table -->
    <div class="table-container">
      <div v-if="loading" class="loading">
        <i class="fas fa-spinner fa-spin"></i> Loading...
      </div>
      
      <div v-else-if="restrictions.length === 0" class="no-data">
        <i class="fas fa-pills"></i>
        <p>No medication restrictions found</p>
      </div>
      
      <table v-else class="data-table">
        <thead>
          <tr>
            <th @click="sortBy('medication_name')" class="sortable">
              Medication Name 
              <i :class="getSortIcon('medication_name')"></i>
            </th>
            <th @click="sortBy('medication_code')" class="sortable">
              Code 
              <i :class="getSortIcon('medication_code')"></i>
            </th>
            <th>Restriction Type</th>
            <th>Max Quantity</th>
            <th>Max Days Supply</th>
            <th>Min Age</th>
            <th>Status</th>
            <th>Created</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="restriction in restrictions" :key="restriction.id">
            <td>
              <strong>{{ restriction.medication_name }}</strong>
            </td>
            <td>{{ restriction.medication_code || '-' }}</td>
            <td>
              <span class="restriction-type-badge">
                {{ formatRestrictionType(restriction.restriction_type) }}
              </span>
            </td>
            <td>{{ restriction.max_quantity || '-' }}</td>
            <td>{{ restriction.max_days_supply || '-' }}</td>
            <td>{{ restriction.min_age ? restriction.min_age + ' years' : '-' }}</td>
            <td>
              <span :class="['status-badge', restriction.status]">
                {{ formatStatus(restriction.status) }}
              </span>
            </td>
            <td>{{ formatDate(restriction.created_at) }}</td>
            <td>
              <div class="action-buttons">
                <button 
                  @click="editRestriction(restriction)"
                  class="btn btn-sm btn-outline-primary"
                  title="Edit"
                >
                  <i class="fas fa-edit"></i>
                </button>
                <button 
                  v-if="restriction.status === 'active'"
                  @click="toggleStatus(restriction)"
                  class="btn btn-sm btn-outline-warning"
                  title="Deactivate"
                >
                  <i class="fas fa-ban"></i>
                </button>
                <button 
                  v-if="restriction.status === 'inactive'"
                  @click="toggleStatus(restriction)"
                  class="btn btn-sm btn-outline-success"
                  title="Activate"
                >
                  <i class="fas fa-check"></i>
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
        Page {{ currentPage }} of {{ totalPages }}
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
    <RestrictionModal 
      v-if="showCreateModal || showEditModal"
      :restriction="editingRestriction"
      :is-edit="showEditModal"
      @save="handleSaveRestriction"
      @cancel="closeModal"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed, watch } from 'vue'
import { useComplianceStore } from '@/stores/compliance'
import { debounce } from '@/utils/helpers'
import RestrictionModal from './RestrictionModal.vue'

interface MedicationRestriction {
  id: number
  medication_name: string
  medication_code?: string
  restriction_type: string
  max_quantity?: number
  max_days_supply?: number
  min_age?: number
  required_licenses?: string
  description?: string
  status: string
  created_at: string
}

interface CheckForm {
  medication_name: string
  medication_code: string
  quantity: number
  days_supply?: number
  client_age?: number
}

interface CheckResult {
  allowed: boolean
  restriction_type?: string
  reason?: string
  max_quantity?: number
  max_days_supply?: number
  required_licenses?: string[]
}

const complianceStore = useComplianceStore()

// Reactive data
const restrictions = ref<MedicationRestriction[]>([])
const loading = ref(false)
const currentPage = ref(1)
const totalPages = ref(1)
const totalItems = ref(0)

const filters = reactive({
  search: '',
  type: '',
  status: ''
})

const sortField = ref('medication_name')
const sortDirection = ref<'asc' | 'desc'>('asc')

// Check form
const checkForm = reactive<CheckForm>({
  medication_name: '',
  medication_code: '',
  quantity: 1,
  days_supply: undefined,
  client_age: undefined
})

const checkResult = ref<CheckResult | null>(null)
const isChecking = ref(false)

// Modal states
const showCreateModal = ref(false)
const showEditModal = ref(false)
const editingRestriction = ref<MedicationRestriction | null>(null)

// Computed
const debouncedSearch = computed(() => 
  debounce(() => {
    currentPage.value = 1
    loadRestrictions()
  }, 300)
)

// Methods
const loadRestrictions = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      limit: 20,
      search: filters.search || undefined,
      restriction_type: filters.type || undefined,
      status: filters.status || undefined,
      sort_by: sortField.value,
      sort_direction: sortDirection.value
    }
    
    const response = await complianceStore.getMedicationRestrictions(params)
    restrictions.value = response.data
    totalPages.value = response.total_pages
    totalItems.value = response.total
  } catch (error) {
    console.error('Error loading restrictions:', error)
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
  loadRestrictions()
}

const getSortIcon = (field: string) => {
  if (sortField.value !== field) return 'fas fa-sort'
  return sortDirection.value === 'asc' ? 'fas fa-sort-up' : 'fas fa-sort-down'
}

const resetFilters = () => {
  filters.search = ''
  filters.type = ''
  filters.status = ''
  currentPage.value = 1
  loadRestrictions()
}

const checkRestriction = async () => {
  if (!checkForm.medication_name.trim()) return

  isChecking.value = true
  checkResult.value = null

  try {
    const response = await complianceStore.checkMedicationRestriction({
      medication_name: checkForm.medication_name,
      medication_code: checkForm.medication_code || undefined,
      quantity: checkForm.quantity,
      days_supply: checkForm.days_supply || undefined,
      client_age: checkForm.client_age || undefined
    })
    
    checkResult.value = response
  } catch (error) {
    console.error('Error checking restriction:', error)
    checkResult.value = {
      allowed: false,
      reason: 'Error checking restriction'
    }
  } finally {
    isChecking.value = false
  }
}

const editRestriction = (restriction: MedicationRestriction) => {
  editingRestriction.value = { ...restriction }
  showEditModal.value = true
}

const toggleStatus = async (restriction: MedicationRestriction) => {
  const newStatus = restriction.status === 'active' ? 'inactive' : 'active'
  const action = newStatus === 'active' ? 'activate' : 'deactivate'
  
  if (!confirm(`Are you sure you want to ${action} this restriction?`)) return
  
  try {
    await complianceStore.updateMedicationRestriction(restriction.id, { status: newStatus })
    await loadRestrictions()
  } catch (error) {
    console.error('Error updating restriction status:', error)
  }
}

const handleSaveRestriction = async (restrictionData: Partial<MedicationRestriction>) => {
  try {
    if (showEditModal.value && editingRestriction.value) {
      await complianceStore.updateMedicationRestriction(editingRestriction.value.id, restrictionData)
    } else {
      await complianceStore.createMedicationRestriction(restrictionData)
    }
    await loadRestrictions()
    closeModal()
  } catch (error) {
    console.error('Error saving restriction:', error)
  }
}

const closeModal = () => {
  showCreateModal.value = false
  showEditModal.value = false
  editingRestriction.value = null
}

const formatRestrictionType = (type: string) => {
  return type.split('_').map(word => word.charAt(0).toUpperCase() + word.slice(1)).join(' ')
}

const formatStatus = (status: string) => {
  return status.charAt(0).toUpperCase() + status.slice(1)
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString()
}

// Lifecycle
onMounted(() => {
  loadRestrictions()
})

// Watchers
watch(currentPage, loadRestrictions)
</script>

<style scoped>
.medication-restrictions {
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

.check-tool-section {
  background: #e3f2fd;
  padding: 1.5rem;
  border-radius: 8px;
  margin-bottom: 2rem;
}

.check-tool-section h3 {
  margin: 0 0 1.5rem 0;
  color: #1976d2;
}

.check-form-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 1rem;
  align-items: end;
}

.check-results {
  margin-top: 1.5rem;
}

.result-card {
  border-radius: 8px;
  padding: 1.5rem;
  border-left: 4px solid;
}

.result-card.allowed {
  background: #e8f5e8;
  border-left-color: #4caf50;
}

.result-card.not-allowed {
  background: #ffebee;
  border-left-color: #f44336;
}

.result-header {
  display: flex;
  align-items: center;
  gap: 1rem;
  margin-bottom: 1rem;
}

.result-header i {
  font-size: 1.5rem;
}

.result-card.allowed .result-header i {
  color: #4caf50;
}

.result-card.not-allowed .result-header i {
  color: #f44336;
}

.result-header h4 {
  margin: 0;
  font-size: 1.25rem;
}

.result-reason {
  margin-bottom: 1rem;
  color: #495057;
}

.result-details p {
  margin: 0.5rem 0;
  color: #6c757d;
}

.license-tag {
  display: inline-block;
  background: #007bff;
  color: white;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-size: 0.75rem;
  margin-right: 0.5rem;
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

.restriction-type-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 500;
  background: #e3f2fd;
  color: #1976d2;
}

.status-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.875rem;
  font-weight: 500;
}

.status-badge.active {
  background: #d4edda;
  color: #155724;
}

.status-badge.inactive {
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

.btn-outline-warning {
  background: transparent;
  border: 1px solid #ffc107;
  color: #ffc107;
}

.btn-outline-warning:hover {
  background: #ffc107;
  color: #212529;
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

  .filters-grid,
  .check-form-grid {
    grid-template-columns: 1fr;
  }
}
</style>
