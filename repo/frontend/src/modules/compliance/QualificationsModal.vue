<template>
  <div class="modal-overlay" @click="handleOverlayClick">
    <div class="modal-content large" @click.stop>
      <div class="modal-header">
        <h2>Qualifications - {{ client?.name }}</h2>
        <button @click="$emit('close')" class="close-button">
          <i class="fas fa-times"></i>
        </button>
      </div>

      <div class="modal-body">
        <!-- Add Qualification Section -->
        <div class="section-header">
          <h3>Add New Qualification</h3>
          <button 
            @click="showAddForm = !showAddForm" 
            class="btn btn-primary"
            data-testid="add-qualification-button"
          >
            <i :class="showAddForm ? 'fas fa-minus' : 'fas fa-plus'"></i>
            {{ showAddForm ? 'Hide Form' : 'Add Qualification' }}
          </button>
        </div>

        <div v-if="showAddForm" class="add-qualification-form">
          <form @submit.prevent="handleAddQualification" class="form-grid">
            <div class="form-group">
              <label for="qualificationType" class="required">Qualification Type *</label>
              <select
                id="qualificationType"
                v-model="newQualification.qualification_type"
                class="form-control"
                :class="{ 'is-invalid': errors.qualification_type }"
                required
              >
                <option value="">Select type</option>
                <option value="Business License">Business License</option>
                <option value="Professional License">Professional License</option>
                <option value="Certification">Certification</option>
                <option value="Permit">Permit</option>
                <option value="Registration">Registration</option>
                <option value="Other">Other</option>
              </select>
              <div v-if="errors.qualification_type" class="error-message">
                {{ errors.qualification_type }}
              </div>
            </div>

            <div class="form-group">
              <label for="qualificationNumber">Qualification Number</label>
              <input
                id="qualificationNumber"
                v-model="newQualification.qualification_number"
                type="text"
                class="form-control"
                placeholder="Enter qualification number"
                data-testid="qualification-number"
              >
            </div>

            <div class="form-group">
              <label for="issuingAuthority">Issuing Authority</label>
              <input
                id="issuingAuthority"
                v-model="newQualification.issuing_authority"
                type="text"
                class="form-control"
                placeholder="Enter issuing authority"
                data-testid="issuing-authority"
              >
            </div>

            <div class="form-group">
              <label for="issuedDate">Issued Date</label>
              <input
                id="issuedDate"
                v-model="newQualification.issued_date"
                type="date"
                class="form-control"
                data-testid="issued-date"
              >
            </div>

            <div class="form-group">
              <label for="expiryDate">Expiry Date</label>
              <input
                id="expiryDate"
                v-model="newQualification.expiry_date"
                type="date"
                class="form-control"
                data-testid="expiry-date"
              >
            </div>

            <div class="form-group full-width">
              <label for="notes">Notes</label>
              <textarea
                id="notes"
                v-model="newQualification.notes"
                class="form-control"
                rows="3"
                placeholder="Enter any additional notes"
                data-testid="notes"
              ></textarea>
            </div>

            <div class="form-actions">
              <button type="button" @click="resetAddForm" class="btn btn-secondary">
                Clear
              </button>
              <button type="submit" class="btn btn-primary" :disabled="isSubmitting">
                <i v-if="isSubmitting" class="fas fa-spinner fa-spin"></i>
                Add Qualification
              </button>
            </div>
          </form>
        </div>

        <!-- Existing Qualifications -->
        <div class="section-header">
          <h3>Existing Qualifications</h3>
          <div class="qualification-stats">
            <span class="stat-item">
              <i class="fas fa-certificate"></i>
              {{ qualifications.length }} Total
            </span>
            <span class="stat-item expired" v-if="expiredCount > 0">
              <i class="fas fa-exclamation-triangle"></i>
              {{ expiredCount }} Expired
            </span>
            <span class="stat-item expiring" v-if="expiringCount > 0">
              <i class="fas fa-clock"></i>
              {{ expiringCount }} Expiring Soon
            </span>
          </div>
        </div>

        <div v-if="loading" class="loading">
          <i class="fas fa-spinner fa-spin"></i> Loading qualifications...
        </div>

        <div v-else-if="qualifications.length === 0" class="no-data">
          <i class="fas fa-certificate"></i>
          <p>No qualifications found for this client</p>
        </div>

        <div v-else class="qualifications-list">
          <div 
            v-for="qualification in qualifications" 
            :key="qualification.id"
            class="qualification-card"
            :class="getStatusClass(qualification)"
          >
            <div class="qualification-header">
              <div class="qualification-info">
                <h4>{{ qualification.qualification_type }}</h4>
                <p v-if="qualification.qualification_number" class="qualification-number">
                  {{ qualification.qualification_number }}
                </p>
                <p v-if="qualification.issuing_authority" class="issuing-authority">
                  {{ qualification.issuing_authority }}
                </p>
              </div>
              <div class="qualification-status">
                <span :class="['status-badge', qualification.status]">
                  {{ formatStatus(qualification.status) }}
                </span>
              </div>
            </div>

            <div class="qualification-dates">
              <div class="date-item" v-if="qualification.issued_date">
                <i class="fas fa-calendar-plus"></i>
                <span>Issued: {{ formatDate(qualification.issued_date) }}</span>
              </div>
              <div class="date-item" v-if="qualification.expiry_date">
                <i class="fas fa-calendar-times"></i>
                <span>Expires: {{ formatDate(qualification.expiry_date) }}</span>
                <span 
                  v-if="getDaysUntilExpiry(qualification.expiry_date) !== null"
                  :class="['expiry-warning', getExpiryClass(qualification.expiry_date)]"
                >
                  ({{ getDaysUntilExpiry(qualification.expiry_date) }})
                </span>
              </div>
            </div>

            <div v-if="qualification.notes" class="qualification-notes">
              <p>{{ qualification.notes }}</p>
            </div>

            <div class="qualification-actions">
              <button 
                @click="editQualification(qualification)"
                class="btn btn-sm btn-outline-primary"
                title="Edit"
              >
                <i class="fas fa-edit"></i>
              </button>
              <button 
                v-if="qualification.status === 'valid'"
                @click="updateQualificationStatus(qualification.id, 'expired')"
                class="btn btn-sm btn-outline-warning"
                title="Mark as Expired"
              >
                <i class="fas fa-times-circle"></i>
              </button>
              <button 
                v-if="qualification.status === 'expired'"
                @click="updateQualificationStatus(qualification.id, 'valid')"
                class="btn btn-sm btn-outline-success"
                title="Mark as Valid"
              >
                <i class="fas fa-check-circle"></i>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, computed, onMounted } from 'vue'
import { useComplianceStore } from '@/stores/compliance'

interface Client {
  id: number
  name: string
  code: string
}

interface Qualification {
  id: number
  qualification_type: string
  qualification_number?: string
  issuing_authority?: string
  issued_date?: string
  expiry_date?: string
  status: string
  notes?: string
  created_at: string
}

interface Props {
  client: Client
}

const props = defineProps<Props>()
const emit = defineEmits<{
  close: []
}>()

const complianceStore = useComplianceStore()

// State
const qualifications = ref<Qualification[]>([])
const loading = ref(false)
const showAddForm = ref(false)
const isSubmitting = ref(false)

// Form data
const newQualification = reactive({
  qualification_type: '',
  qualification_number: '',
  issuing_authority: '',
  issued_date: '',
  expiry_date: '',
  notes: ''
})

// Validation errors
const errors = ref<Record<string, string>>({})

// Computed
const expiredCount = computed(() => 
  qualifications.value.filter(q => q.status === 'expired').length
)

const expiringCount = computed(() => 
  qualifications.value.filter(q => {
    if (!q.expiry_date) return false
    const daysUntil = getDaysUntilExpiry(q.expiry_date)
    return daysUntil !== null && daysUntil >= 0 && daysUntil <= 30
  }).length
)

// Methods
const loadQualifications = async () => {
  loading.value = true
  try {
    qualifications.value = await complianceStore.getQualificationProfiles('client', props.client.id)
  } catch (error) {
    console.error('Error loading qualifications:', error)
  } finally {
    loading.value = false
  }
}

const validateQualification = (): boolean => {
  errors.value = {}

  if (!newQualification.qualification_type.trim()) {
    errors.value.qualification_type = 'Qualification type is required'
  }

  return Object.keys(errors.value).length === 0
}

const handleAddQualification = async () => {
  if (!validateQualification()) return

  isSubmitting.value = true
  try {
    await complianceStore.createQualificationProfile({
      entity_type: 'client',
      entity_id: props.client.id,
      qualification_type: newQualification.qualification_type,
      qualification_number: newQualification.qualification_number,
      issuing_authority: newQualification.issuing_authority,
      issued_date: newQualification.issued_date || undefined,
      expiry_date: newQualification.expiry_date || undefined,
      notes: newQualification.notes
    })

    await loadQualifications()
    resetAddForm()
    showAddForm.value = false
  } catch (error) {
    console.error('Error adding qualification:', error)
  } finally {
    isSubmitting.value = false
  }
}

const resetAddForm = () => {
  Object.assign(newQualification, {
    qualification_type: '',
    qualification_number: '',
    issuing_authority: '',
    issued_date: '',
    expiry_date: '',
    notes: ''
  })
  errors.value = {}
}

const editQualification = (qualification: Qualification) => {
  // Populate form with qualification data for editing
  Object.assign(newQualification, {
    qualification_type: qualification.qualification_type,
    qualification_number: qualification.qualification_number || '',
    issuing_authority: qualification.issuing_authority || '',
    issued_date: qualification.issued_date || '',
    expiry_date: qualification.expiry_date || '',
    notes: qualification.notes || ''
  })
  showAddForm.value = true
}

const updateQualificationStatus = async (qualificationId: number, status: string) => {
  try {
    await complianceStore.updateQualificationStatus(qualificationId, status)
    await loadQualifications()
  } catch (error) {
    console.error('Error updating qualification status:', error)
  }
}

const getStatusClass = (qualification: Qualification) => {
  if (qualification.status === 'expired') return 'expired'
  if (qualification.expiry_date && getDaysUntilExpiry(qualification.expiry_date) !== null && getDaysUntilExpiry(qualification.expiry_date) <= 30) return 'expiring'
  return ''
}

const formatStatus = (status: string) => {
  return status.charAt(0).toUpperCase() + status.slice(1)
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString()
}

const getDaysUntilExpiry = (expiryDate: string): string | null => {
  const today = new Date()
  const expiry = new Date(expiryDate)
  const diffTime = expiry.getTime() - today.getTime()
  const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24))

  if (diffDays < 0) return null
  if (diffDays === 0) return 'Expires today'
  if (diffDays === 1) return 'Expires tomorrow'
  return `${diffDays} days`
}

const getExpiryClass = (expiryDate: string) => {
  const daysUntil = getDaysUntilExpiry(expiryDate)
  if (daysUntil === null) return ''
  if (daysUntil === 'Expires today' || daysUntil === 'Expires tomorrow') return 'urgent'
  if (parseInt(daysUntil) <= 7) return 'soon'
  return 'normal'
}

const handleOverlayClick = (event: MouseEvent) => {
  if (event.target === event.currentTarget) {
    emit('close')
  }
}

// Lifecycle
onMounted(() => {
  loadQualifications()
})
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
  width: 95%;
  max-width: 900px;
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

.section-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1.5rem;
  padding-bottom: 0.75rem;
  border-bottom: 1px solid #e9ecef;
}

.section-header h3 {
  margin: 0;
  color: #495057;
}

.qualification-stats {
  display: flex;
  gap: 1rem;
}

.stat-item {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.875rem;
  color: #6c757d;
}

.stat-item.expired {
  color: #dc3545;
}

.stat-item.expiring {
  color: #ffc107;
}

.add-qualification-form {
  background: #f8f9fa;
  padding: 1.5rem;
  border-radius: 8px;
  margin-bottom: 2rem;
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

.form-group .required::after {
  content: ' *';
  color: #dc3545;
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

.form-control.is-invalid {
  border-color: #dc3545;
}

.error-message {
  color: #dc3545;
  font-size: 0.75rem;
  margin-top: 0.25rem;
}

.form-actions {
  grid-column: 1 / -1;
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  margin-top: 1rem;
}

.loading, .no-data {
  text-align: center;
  padding: 3rem;
  color: #6c757d;
}

.qualifications-list {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.qualification-card {
  border: 1px solid #dee2e6;
  border-radius: 8px;
  padding: 1.5rem;
  background: white;
  transition: all 0.2s;
}

.qualification-card:hover {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.qualification-card.expired {
  border-color: #dc3545;
  background: #fff5f5;
}

.qualification-card.expiring {
  border-color: #ffc107;
  background: #fffbf0;
}

.qualification-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 1rem;
}

.qualification-info h4 {
  margin: 0 0 0.5rem 0;
  color: #2c3e50;
}

.qualification-info p {
  margin: 0.25rem 0;
  font-size: 0.875rem;
  color: #6c757d;
}

.status-badge {
  padding: 0.25rem 0.75rem;
  border-radius: 20px;
  font-size: 0.75rem;
  font-weight: 500;
}

.status-badge.valid {
  background: #d4edda;
  color: #155724;
}

.status-badge.expired {
  background: #f8d7da;
  color: #721c24;
}

.status-badge.pending {
  background: #fff3cd;
  color: #856404;
}

.qualification-dates {
  display: flex;
  gap: 2rem;
  margin-bottom: 1rem;
  flex-wrap: wrap;
}

.date-item {
  display: flex;
  align-items: center;
  gap: 0.5rem;
  font-size: 0.875rem;
  color: #6c757d;
}

.expiry-warning {
  font-weight: 500;
}

.expiry-warning.urgent {
  color: #dc3545;
}

.expiry-warning.soon {
  color: #ffc107;
}

.qualification-notes {
  margin-bottom: 1rem;
  padding: 0.75rem;
  background: #f8f9fa;
  border-radius: 4px;
  border-left: 4px solid #007bff;
}

.qualification-notes p {
  margin: 0;
  font-size: 0.875rem;
  color: #495057;
}

.qualification-actions {
  display: flex;
  gap: 0.5rem;
}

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

.btn-secondary:hover {
  background: #545b62;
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
  font-size: 0.75rem;
}

/* Responsive design */
@media (max-width: 768px) {
  .modal-content.large {
    width: 98%;
    margin: 0.5rem;
  }

  .section-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 1rem;
  }

  .qualification-stats {
    flex-wrap: wrap;
  }

  .form-grid {
    grid-template-columns: 1fr;
  }

  .qualification-header {
    flex-direction: column;
    gap: 1rem;
  }

  .qualification-dates {
    flex-direction: column;
    gap: 0.5rem;
  }
}
</style>
