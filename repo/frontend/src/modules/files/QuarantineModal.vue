<template>
  <div class="quarantine-modal">
    <div class="modal-header">
      <h3>Quarantine File</h3>
    </div>
    <div class="modal-body">
      <form @submit.prevent="submitForm">
        <div class="form-group">
          <label>Quarantine Reason:</label>
          <textarea v-model="form.quarantine_reason" required></textarea>
        </div>
        <div class="form-group">
          <label>Quarantine Action:</label>
          <select v-model="form.quarantine_action" required>
            <option value="delete">Delete File</option>
            <option value="review">Manual Review</option>
          </select>
        </div>
        <div class="form-actions">
          <button type="button" @click="$emit('close')">Cancel</button>
          <button type="submit">Quarantine</button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, reactive } from 'vue'

const emit = defineEmits(['close'])

const form = reactive({
  quarantine_reason: '',
  quarantine_action: 'delete'
})

const submitForm = () => {
  emit('close')
}
</script>

<style scoped>
.quarantine-modal {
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
