<template>
  <div class="modal-overlay" @click="handleOverlayClick">
    <div class="modal-content" @click.stop>
      <div class="modal-header">
        <h2>{{ isEdit ? 'Edit Supplier' : 'Add New Supplier' }}</h2>
        <button @click="$emit('cancel')" class="close-button">
          <i class="fas fa-times"></i>
        </button>
      </div>

      <form @submit.prevent="handleSubmit" class="modal-body">
        <div class="form-grid">
          <div class="form-group">
            <label for="name" class="required">Supplier Name *</label>
            <input
              id="name"
              v-model="formData.name"
              type="text"
              class="form-control"
              :class="{ 'is-invalid': errors.name }"
              placeholder="Enter supplier name"
              data-testid="supplier-name"
              required
            >
            <div v-if="errors.name" class="error-message">{{ errors.name }}</div>
          </div>

          <div class="form-group">
            <label for="code" class="required">Supplier Code *</label>
            <input
              id="code"
              v-model="formData.code"
              type="text"
              class="form-control"
              :class="{ 'is-invalid': errors.code }"
              placeholder="Enter supplier code"
              data-testid="supplier-code"
              required
            >
            <div v-if="errors.code" class="error-message">{{ errors.code }}</div>
          </div>

          <div class="form-group">
            <label for="licenseNumber">License Number</label>
            <input
              id="licenseNumber"
              v-model="formData.license_number"
              type="text"
              class="form-control"
              placeholder="Enter license number"
              data-testid="license-number"
            >
          </div>

          <div class="form-group">
            <label for="contactPerson">Contact Person</label>
            <input
              id="contactPerson"
              v-model="formData.contact_person"
              type="text"
              class="form-control"
              placeholder="Enter contact person name"
              data-testid="contact-person"
            >
          </div>

          <div class="form-group">
            <label for="contactPhone">Contact Phone</label>
            <input
              id="contactPhone"
              v-model="formData.contact_phone"
              type="tel"
              class="form-control"
              placeholder="Enter phone number"
              data-testid="contact-phone"
            >
          </div>

          <div class="form-group">
            <label for="contactEmail">Contact Email</label>
            <input
              id="contactEmail"
              v-model="formData.contact_email"
              type="email"
              class="form-control"
              :class="{ 'is-invalid': errors.contact_email }"
              placeholder="Enter email address"
              data-testid="contact-email"
            >
            <div v-if="errors.contact_email" class="error-message">{{ errors.contact_email }}</div>
          </div>

          <div class="form-group full-width">
            <label for="address">Address</label>
            <textarea
              id="address"
              v-model="formData.address"
              class="form-control"
              rows="3"
              placeholder="Enter address"
              data-testid="address"
            ></textarea>
          </div>
        </div>
      </form>

      <div class="modal-footer">
        <button @click="$emit('cancel')" class="btn btn-secondary">
          Cancel
        </button>
        <button 
          @click="handleSubmit" 
          class="btn btn-primary"
          :disabled="isSubmitting"
          data-testid="save-supplier-button"
        >
          <i v-if="isSubmitting" class="fas fa-spinner fa-spin"></i>
          {{ isEdit ? 'Update Supplier' : 'Create Supplier' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch, computed } from 'vue'

interface Supplier {
  id?: number
  name: string
  code: string
  license_number?: string
  contact_person?: string
  contact_phone?: string
  contact_email?: string
  address?: string
  status?: string
}

interface Props {
  supplier?: Supplier | null
  isEdit?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  isEdit: false
})

const emit = defineEmits<{
  save: [data: Partial<Supplier>]
  cancel: []
}>()

// Form data
const formData = reactive<Partial<Supplier>>({
  name: '',
  code: '',
  license_number: '',
  contact_person: '',
  contact_phone: '',
  contact_email: '',
  address: ''
})

// Validation errors
const errors = ref<Record<string, string>>({})

// State
const isSubmitting = ref(false)

// Computed
const isValid = computed(() => {
  return formData.name && formData.code && !Object.keys(errors.value).length
})

// Watch for supplier changes
watch(() => props.supplier, (newSupplier) => {
  if (newSupplier) {
    Object.assign(formData, newSupplier)
  } else {
    resetForm()
  }
}, { immediate: true })

// Methods
const resetForm = () => {
  Object.assign(formData, {
    name: '',
    code: '',
    license_number: '',
    contact_person: '',
    contact_phone: '',
    contact_email: '',
    address: ''
  })
  errors.value = {}
}

const validateForm = (): boolean => {
  errors.value = {}

  if (!formData.name?.trim()) {
    errors.value.name = 'Supplier name is required'
  }

  if (!formData.code?.trim()) {
    errors.value.code = 'Supplier code is required'
  } else if (formData.code.length < 2) {
    errors.value.code = 'Supplier code must be at least 2 characters'
  }

  if (formData.contact_email && !isValidEmail(formData.contact_email)) {
    errors.value.contact_email = 'Please enter a valid email address'
  }

  return Object.keys(errors.value).length === 0
}

const isValidEmail = (email: string): boolean => {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  return emailRegex.test(email)
}

const handleSubmit = async () => {
  if (!validateForm()) return

  isSubmitting.value = true

  try {
    emit('save', { ...formData })
  } finally {
    isSubmitting.value = false
  }
}

const handleOverlayClick = (event: MouseEvent) => {
  if (event.target === event.currentTarget) {
    emit('cancel')
  }
}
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

.modal-content {
  background: white;
  border-radius: 8px;
  width: 90%;
  max-width: 600px;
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
  transition: border-color 0.15s ease-in-out, box-shadow 0.15s ease-in-out;
}

.form-control:focus {
  outline: none;
  border-color: #007bff;
  box-shadow: 0 0 0 2px rgba(0, 123, 255, 0.25);
}

.form-control.is-invalid {
  border-color: #dc3545;
}

.form-control.is-invalid:focus {
  border-color: #dc3545;
  box-shadow: 0 0 0 2px rgba(220, 53, 69, 0.25);
}

.error-message {
  color: #dc3545;
  font-size: 0.75rem;
  margin-top: 0.25rem;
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

.btn-primary:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.btn-secondary {
  background: #6c757d;
  color: white;
}

.btn-secondary:hover {
  background: #545b62;
}

/* Responsive design */
@media (max-width: 768px) {
  .modal-content {
    width: 95%;
    margin: 1rem;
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
