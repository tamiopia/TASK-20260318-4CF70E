<template>
  <div class="modal-overlay" @click="handleOverlayClick">
    <div class="modal-content large" @click.stop>
      <div class="modal-header">
        <h2>{{ isEdit ? 'Edit Case' : 'Create New Case' }}</h2>
        <button @click="$emit('cancel')" class="close-button">
          <i class="fas fa-times"></i>
        </button>
      </div>

      <form @submit.prevent="handleSubmit" class="modal-body">
        <div class="form-grid">
          <div class="form-group full-width">
            <label for="title" class="required">Case Title *</label>
            <input
              id="title"
              v-model="formData.title"
              type="text"
              class="form-control"
              :class="{ 'is-invalid': errors.title }"
              placeholder="Enter case title"
              data-testid="case-title"
              required
            >
            <div v-if="errors.title" class="error-message">{{ errors.title }}</div>
          </div>

          <div class="form-group">
            <label for="caseType" class="required">Case Type *</label>
            <select
              id="caseType"
              v-model="formData.case_type"
              class="form-control"
              :class="{ 'is-invalid': errors.case_type }"
              required
            >
              <option value="">Select case type</option>
              <option value="compliance">Compliance</option>
              <option value="recruitment">Recruitment</option>
              <option value="investigation">Investigation</option>
              <option value="audit">Audit</option>
              <option value="other">Other</option>
            </select>
            <div v-if="errors.case_type" class="error-message">{{ errors.case_type }}</div>
          </div>

          <div class="form-group">
            <label for="priority" class="required">Priority *</label>
            <select
              id="priority"
              v-model="formData.priority"
              class="form-control"
              :class="{ 'is-invalid': errors.priority }"
              required
            >
              <option value="">Select priority</option>
              <option value="low">Low</option>
              <option value="medium">Medium</option>
              <option value="high">High</option>
              <option value="urgent">Urgent</option>
            </select>
            <div v-if="errors.priority" class="error-message">{{ errors.priority }}</div>
          </div>

          <div class="form-group">
            <label for="dueDate">Due Date</label>
            <input
              id="dueDate"
              v-model="formData.due_date"
              type="date"
              class="form-control"
              data-testid="due-date"
            >
          </div>

          <div class="form-group">
            <label for="estimatedCompletion">Estimated Completion</label>
            <input
              id="estimatedCompletion"
              v-model="formData.estimated_completion_date"
              type="date"
              class="form-control"
              data-testid="estimated-completion-date"
            >
          </div>

          <div class="form-group full-width">
            <label for="description">Description</label>
            <textarea
              id="description"
              v-model="formData.description"
              class="form-control"
              rows="4"
              placeholder="Enter case description"
              data-testid="case-description"
            ></textarea>
          </div>

          <div class="form-group">
            <label for="tags">Tags</label>
            <input
              id="tags"
              v-model="formData.tags"
              type="text"
              class="form-control"
              placeholder="Enter tags separated by commas"
              data-testid="tags"
            >
            <small class="form-text">Separate multiple tags with commas</small>
          </div>

          <div class="form-group full-width">
            <label for="customFields">Custom Fields (JSON)</label>
            <textarea
              id="customFields"
              v-model="formData.custom_fields"
              class="form-control"
              rows="3"
              placeholder='{"field1": "value1", "field2": "value2"}'
              data-testid="custom-fields"
            ></textarea>
            <small class="form-text">Enter valid JSON format for custom fields</small>
          </div>
        </div>

        <!-- Duplicate Check Warning -->
        <div v-if="duplicateWarning" class="duplicate-warning">
          <div class="warning-header">
            <i class="fas fa-exclamation-triangle"></i>
            <h3>Potential Duplicate Detected</h3>
          </div>
          <div class="warning-content">
            <p>A similar case was found recently:</p>
            <div class="similar-case">
              <strong>{{ duplicateWarning.title }}</strong>
              <span class="case-type">{{ formatCaseType(duplicateWarning.case_type) }}</span>
              <span class="created">{{ formatDate(duplicateWarning.created_at) }}</span>
            </div>
            <p class="warning-message">
              You may want to review the existing case before proceeding.
            </p>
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
          :disabled="isSubmitting || duplicateWarning"
          data-testid="save-case-button"
        >
          <i v-if="isSubmitting" class="fas fa-spinner fa-spin"></i>
          {{ isEdit ? 'Update Case' : 'Create Case' }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive, watch, computed } from 'vue'

interface Case {
  id?: number
  title: string
  description?: string
  case_type: string
  priority: string
  due_date?: string
  estimated_completion_date?: string
  tags?: string
  custom_fields?: string
  client_id?: number
  department_id?: number
  team_id?: number
}

interface DuplicateWarning {
  title: string
  case_type: string
  created_at: string
}

interface Props {
  case?: Case | null
  isEdit?: boolean
}

const props = withDefaults(defineProps<Props>(), {
  isEdit: false
})

const emit = defineEmits<{
  save: [data: Partial<Case>]
  cancel: []
}>()

// Form data
const formData = reactive<Partial<Case>>({
  title: '',
  description: '',
  case_type: '',
  priority: '',
  due_date: '',
  estimated_completion_date: '',
  tags: '',
  custom_fields: ''
})

// Validation errors
const errors = ref<Record<string, string>>({})

// State
const isSubmitting = ref(false)
const duplicateWarning = ref<DuplicateWarning | null>(null)

// Computed
const isValid = computed(() => {
  return formData.title && formData.case_type && formData.priority && !Object.keys(errors.value).length
})

// Watch for case changes
watch(() => props.case, (newCase) => {
  if (newCase) {
    Object.assign(formData, newCase)
  } else {
    resetForm()
  }
}, { immediate: true })

// Watch title changes to check for duplicates
watch(() => formData.title, debounce(async (newTitle) => {
  if (newTitle && newTitle.length > 3 && !props.isEdit) {
    await checkForDuplicates(newTitle)
  } else {
    duplicateWarning.value = null
  }
}, 500))

// Methods
const resetForm = () => {
  Object.assign(formData, {
    title: '',
    description: '',
    case_type: '',
    priority: '',
    due_date: '',
    estimated_completion_date: '',
    tags: '',
    custom_fields: ''
  })
  errors.value = {}
  duplicateWarning.value = null
}

const validateForm = (): boolean => {
  errors.value = {}

  if (!formData.title?.trim()) {
    errors.value.title = 'Case title is required'
  } else if (formData.title.length < 3) {
    errors.value.title = 'Case title must be at least 3 characters'
  }

  if (!formData.case_type) {
    errors.value.case_type = 'Case type is required'
  }

  if (!formData.priority) {
    errors.value.priority = 'Priority is required'
  }

  // Validate custom fields if provided
  if (formData.custom_fields) {
    try {
      JSON.parse(formData.custom_fields)
    } catch (e) {
      errors.value.custom_fields = 'Invalid JSON format for custom fields'
    }
  }

  return Object.keys(errors.value).length === 0
}

const checkForDuplicates = async (title: string) => {
  // This would call the API to check for duplicates
  // For now, we'll simulate it
  try {
    // const response = await casesStore.checkDuplicate(title)
    // if (response.isDuplicate) {
    //   duplicateWarning.value = response.similarCases[0]
    // }
  } catch (error) {
    console.error('Error checking duplicates:', error)
  }
}

const debounce = (fn: Function, delay: number) => {
  let timeoutId: number
  return (...args: any[]) => {
    clearTimeout(timeoutId)
    timeoutId = setTimeout(() => fn(...args), delay)
  }
}

const handleSubmit = async () => {
  if (!validateForm()) return

  if (duplicateWarning.value) {
    if (!confirm('A similar case exists. Are you sure you want to proceed?')) {
      return
    }
  }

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

const formatCaseType = (type: string) => {
  return type.charAt(0).toUpperCase() + type.slice(1)
}

const formatDate = (dateString: string) => {
  return new Date(dateString).toLocaleDateString()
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

.modal-content.large {
  background: white;
  border-radius: 8px;
  width: 90%;
  max-width: 700px;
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

.form-text {
  font-size: 0.75rem;
  color: #6c757d;
  margin-top: 0.25rem;
}

.error-message {
  color: #dc3545;
  font-size: 0.75rem;
  margin-top: 0.25rem;
}

.duplicate-warning {
  background: #fff3cd;
  border: 1px solid #ffeaa7;
  border-radius: 8px;
  padding: 1.5rem;
  margin-bottom: 1.5rem;
}

.warning-header {
  display: flex;
  align-items: center;
  gap: 1rem;
  margin-bottom: 1rem;
}

.warning-header i {
  font-size: 1.5rem;
  color: #856404;
}

.warning-header h3 {
  margin: 0;
  color: #856404;
}

.warning-content p {
  margin-bottom: 1rem;
  color: #856404;
}

.similar-case {
  background: white;
  padding: 1rem;
  border-radius: 4px;
  margin-bottom: 1rem;
}

.similar-case strong {
  display: block;
  margin-bottom: 0.5rem;
  color: #495057;
}

.similar-case span {
  display: inline-block;
  margin-right: 1rem;
  padding: 0.25rem 0.5rem;
  background: #f8f9fa;
  border-radius: 4px;
  font-size: 0.75rem;
  color: #495057;
}

.warning-message {
  font-style: italic;
  color: #856404;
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
  .modal-content.large {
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
