<template>
  <div class="validation-modal">
    <div class="modal-header">
      <h3>File Validation</h3>
    </div>
    <div class="modal-body">
      <form @submit.prevent="submitForm">
        <div class="form-group">
          <label>Validation Status:</label>
          <select v-model="form.validation_status" required>
            <option value="valid">Valid</option>
            <option value="invalid">Invalid</option>
            <option value="quarantined">Quarantined</option>
          </select>
        </div>
        <div class="form-group">
          <label>Validation Reason:</label>
          <textarea v-model="form.validation_reason" required></textarea>
        </div>
        <div class="form-group">
          <label>Validated By:</label>
          <input v-model="form.validated_by" type="text" />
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
  validation_status: 'valid',
  validation_reason: '',
  validated_by: ''
})

const submitForm = () => {
  emit('close')
}
</script>

<style scoped>
.validation-modal {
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
