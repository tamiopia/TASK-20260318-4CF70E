<template>
  <div class="file-info-modal">
    <div class="modal-header">
      <h3>File Information</h3>
    </div>
    <div class="modal-body">
      <div class="file-details">
        <div class="detail-item">
          <label>Original Name:</label>
          <span>{{ file.original_name }}</span>
        </div>
        <div class="detail-item">
          <label>Stored Name:</label>
          <span>{{ file.stored_name }}</span>
        </div>
        <div class="detail-item">
          <label>MIME Type:</label>
          <span>{{ file.mime_type }}</span>
        </div>
        <div class="detail-item">
          <label>Size:</label>
          <span>{{ formatFileSize(file.size) }}</span>
        </div>
        <div class="detail-item">
          <label>Checksum:</label>
          <span>{{ file.checksum }}</span>
        </div>
        <div class="detail-item">
          <label>Status:</label>
          <span :class="getStatusClass(file.status)">{{ file.status }}</span>
        </div>
        <div class="detail-item">
          <label>Created:</label>
          <span>{{ formatDate(file.created_at) }}</span>
        </div>
      </div>
      <div class="form-actions">
        <button type="button" @click="$emit('close')">Close</button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { defineProps, defineEmits } from 'vue'
import { formatDate, formatFileSize, getStatusColor } from '@/utils/helpers'

interface Props {
  file: {
    id: number
    original_name: string
    stored_name: string
    mime_type: string
    size: number
    checksum: string
    status: string
    created_at: string
  }
}

const props = defineProps<Props>()
const emit = defineEmits(['close'])

const getStatusClass = (status: string): string => {
  return `status-${status}`
}
</script>

<style scoped>
.file-info-modal {
  padding: 20px;
  max-width: 600px;
}

.modal-header {
  margin-bottom: 20px;
}

.file-details {
  display: grid;
  grid-template-columns: 150px 1fr;
  gap: 10px;
}

.detail-item {
  display: flex;
  flex-direction: column;
  padding: 10px 0;
  border-bottom: 1px solid #eee;
}

.detail-item label {
  font-weight: bold;
  margin-bottom: 5px;
}

.form-actions {
  display: flex;
  justify-content: flex-end;
  margin-top: 20px;
}
</style>
