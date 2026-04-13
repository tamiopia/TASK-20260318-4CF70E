<template>
  <div class="restriction-modal">
    <div class="modal-header">
      <h3>Medication Restriction</h3>
    </div>
    <div class="modal-body">
      <form @submit.prevent="submitForm">
        <div class="form-group">
          <label>Medication Name:</label>
          <input v-model="form.medication_name" type="text" required />
        </div>
        <div class="form-group">
          <label>Restriction Type:</label>
          <select v-model="form.restriction_type" required>
            <option value="controlled">Controlled</option>
            <option value="prescription_only">Prescription Only</option>
            <option value="prohibited">Prohibited</option>
          </select>
        </div>
        <div class="form-group">
          <label>Reason:</label>
          <textarea v-model="form.restriction_reason" required></textarea>
        </div>
        <div class="form-group">
          <label>Effective Date:</label>
          <input v-model="form.effective_date" type="date" required />
        </div>
        <div class="form-actions">
          <button type="button" @click="$emit('close')">Cancel</button>
          <button type="submit">Save</button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'

const emit = defineEmits(['close'])

const form = reactive({
  medication_name: '',
  restriction_type: 'controlled',
  restriction_reason: '',
  effective_date: ''
})

const submitForm = () => {
  emit('close')
}
</script>

<style scoped>
.restriction-modal {
  padding: 20px;
}

.modal-header {
  margin-bottom: 20px;
}

.form-group {
  margin-bottom: 15px;
}

.form-group label {
  display: block;
  margin-bottom: 5px;
  font-weight: bold;
}

.form-group input,
.form-group select,
.form-group textarea {
  width: 100%;
  padding: 8px;
  border: 1px solid #ddd;
  border-radius: 4px;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 20px;
}
</style>
