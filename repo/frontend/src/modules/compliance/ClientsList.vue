<template>
  <div class="clients-list">
    <div class="page-header">
      <h1>Clients</h1>
      <button 
        @click="showCreateModal = true" 
        class="btn btn-primary"
        data-testid="add-client-button"
      >
        <i class="fas fa-plus"></i> Add Client
      </button>
    </div>

    <!-- Filters -->
    <div class="filters-section">
      <div class="filters-grid">
        <div class="filter-group">
          <label for="statusFilter">Status</label>
          <select 
            id="statusFilter" 
            v-model="filters.status" 
            @change="loadClients"
            class="form-control"
          >
            <option value="">All Status</option>
            <option value="active">Active</option>
            <option value="inactive">Inactive</option>
            <option value="suspended">Suspended</option>
          </select>
        </div>
        
        <div class="filter-group">
          <label for="searchFilter">Search</label>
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
          <label>&nbsp;</label>
          <button @click="resetFilters" class="btn btn-secondary">Reset</button>
        </div>
      </div>
    </div>

    <!-- Clients Table -->
    <div class="table-container">
      <div v-if="loading" class="loading">
        <i class="fas fa-spinner fa-spin"></i> Loading...
      </div>
      
      <div v-else-if="clients.length === 0" class="no-data">
        <i class="fas fa-users"></i>
        <p>No clients found</p>
      </div>
      
      <table v-else class="data-table">
        <thead>
          <tr>
            <th @click="sortBy('name')" class="sortable">
              Name 
              <i :class="getSortIcon('name')"></i>
            </th>
            <th @click="sortBy('code')" class="sortable">
              Code 
              <i :class="getSortIcon('code')"></i>
            </th>
            <th>Contact Person</th>
            <th>Contact Email</th>
            <th>Status</th>
            <th>Created</th>
            <th>Actions</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="client in clients" :key="client.id">
            <td>
              <router-link 
                :to="{ name: 'client-details', params: { id: client.id } }"
                class="client-link"
              >
                {{ client.name }}
              </router-link>
            </td>
            <td>{{ client.code }}</td>
            <td>{{ client.contact_person || '-' }}</td>
            <td>{{ client.contact_email || '-' }}</td>
            <td>
              <span :class="['status-badge', client.status]">
                {{ formatStatus(client.status) }}
              </span>
            </td>
            <td>{{ formatDate(client.created_at) }}</td>
            <td>
              <div class="action-buttons">
                <button 
                  @click="editClient(client)"
                  class="btn btn-sm btn-outline-primary"
                  title="Edit"
                >
                  <i class="fas fa-edit"></i>
                </button>
                <button 
                  @click="viewQualifications(client)"
                  class="btn btn-sm btn-outline-info"
                  title="View Qualifications"
                >
                  <i class="fas fa-certificate"></i>
                </button>
                <button 
                  v-if="client.status === 'active'"
                  @click="deactivateClient(client)"
                  class="btn btn-sm btn-outline-warning"
                  title="Deactivate"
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
    <ClientModal 
      v-if="showCreateModal || showEditModal"
      :client="editingClient"
      :is-edit="showEditModal"
      @save="handleSaveClient"
      @cancel="closeModal"
    />

    <!-- Qualifications Modal -->
    <QualificationsModal
      v-if="showQualificationsModal"
      :client="selectedClient"
      @close="showQualificationsModal = false"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, onMounted, computed, watch } from 'vue'
import { useComplianceStore } from '@/stores/compliance'
import { debounce } from '@/utils/helpers'
import ClientModal from './ClientModal.vue'
import QualificationsModal from './QualificationsModal.vue'

interface Client {
  id: number
  name: string
  code: string
  contact_person?: string
  contact_phone?: string
  contact_email?: string
  address?: string
  status: string
  created_at: string
  updated_at: string
}

const complianceStore = useComplianceStore()

// Reactive data
const clients = ref<Client[]>([])
const loading = ref(false)
const currentPage = ref(1)
const totalPages = ref(1)
const totalItems = ref(0)

const filters = reactive({
  status: '',
  search: ''
})

const sortField = ref('name')
const sortDirection = ref<'asc' | 'desc'>('asc')

// Modal states
const showCreateModal = ref(false)
const showEditModal = ref(false)
const showQualificationsModal = ref(false)
const editingClient = ref<Client | null>(null)
const selectedClient = ref<Client | null>(null)

// Computed
const debouncedSearch = computed(() => 
  debounce(() => {
    currentPage.value = 1
    loadClients()
  }, 300)
)

// Methods
const loadClients = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      limit: 20,
      status: filters.status || undefined,
      search: filters.search || undefined,
      sort_by: sortField.value,
      sort_direction: sortDirection.value
    }
    
    const response = await complianceStore.getClients(params)
    clients.value = response.data
    totalPages.value = response.total_pages
    totalItems.value = response.total
  } catch (error) {
    console.error('Error loading clients:', error)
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
  loadClients()
}

const getSortIcon = (field: string) => {
  if (sortField.value !== field) return 'fas fa-sort'
  return sortDirection.value === 'asc' ? 'fas fa-sort-up' : 'fas fa-sort-down'
}

const resetFilters = () => {
  filters.status = ''
  filters.search = ''
  currentPage.value = 1
  loadClients()
}

const editClient = (client: Client) => {
  editingClient.value = { ...client }
  showEditModal.value = true
}

const viewQualifications = (client: Client) => {
  selectedClient.value = client
  showQualificationsModal.value = true
}

const deactivateClient = async (client: Client) => {
  if (!confirm(`Are you sure you want to deactivate ${client.name}?`)) return
  
  try {
    await complianceStore.deactivateClient(client.id)
    await loadClients()
  } catch (error) {
    console.error('Error deactivating client:', error)
  }
}

const handleSaveClient = async (clientData: Partial<Client>) => {
  try {
    if (showEditModal.value && editingClient.value) {
      await complianceStore.updateClient(editingClient.value.id, clientData)
    } else {
      await complianceStore.createClient(clientData)
    }
    await loadClients()
    closeModal()
  } catch (error) {
    console.error('Error saving client:', error)
  }
}

const closeModal = () => {
  showCreateModal.value = false
  showEditModal.value = false
  editingClient.value = null
}

const formatStatus = (status: string) => {
  return status.charAt(0).toUpperCase() + status.slice(1)
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString()
}

// Lifecycle
onMounted(() => {
  loadClients()
})

// Watchers
watch(currentPage, loadClients)
</script>

<style scoped>
.clients-list {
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
  margin-bottom: 1.5rem;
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

.client-link {
  color: #007bff;
  text-decoration: none;
  font-weight: 500;
}

.client-link:hover {
  text-decoration: underline;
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

.status-badge.suspended {
  background: #fff3cd;
  color: #856404;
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

.btn-outline-warning {
  background: transparent;
  border: 1px solid #ffc107;
  color: #ffc107;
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
</style>
