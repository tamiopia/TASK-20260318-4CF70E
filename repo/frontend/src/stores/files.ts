import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { File, FileReference, AttachmentIndex, UploadSession, FileStatistics } from '@/types/files'

export const useFilesStore = defineStore('files', () => {
  const files = ref<File[]>([])
  const references = ref<FileReference[]>([])
  const attachments = ref<AttachmentIndex[]>([])
  const uploadSessions = ref<UploadSession[]>([])
  const statistics = ref<FileStatistics | null>(null)
  
  const loading = ref(false)
  const error = ref<string | null>(null)

  const totalFiles = computed(() => files.value.length)
  const totalSize = computed(() => 
    files.value.reduce((acc, file) => acc + (file.size || 0), 0)
  )
  const uploadingFiles = computed(() => 
    uploadSessions.value.filter(session => session.status === 'uploading')
  )

  const setFiles = (newFiles: File[]) => {
    files.value = newFiles
  }

  const addFile = (file: File) => {
    files.value.push(file)
  }

  const updateFile = (id: number, updates: Partial<File>) => {
    const index = files.value.findIndex(f => f.id === id)
    if (index !== -1) {
      files.value[index] = { ...files.value[index], ...updates }
    }
  }

  const deleteFile = (id: number) => {
    const index = files.value.findIndex(f => f.id === id)
    if (index !== -1) {
      files.value.splice(index, 1)
    }
  }

  const setReferences = (newReferences: FileReference[]) => {
    references.value = newReferences
  }

  const setAttachments = (newAttachments: AttachmentIndex[]) => {
    attachments.value = newAttachments
  }

  const setStatistics = (newStatistics: FileStatistics) => {
    statistics.value = newStatistics
  }

  const setLoading = (isLoading: boolean) => {
    loading.value = isLoading
  }

  const setError = (errorMessage: string | null) => {
    error.value = errorMessage
  }

  return {
    files,
    references,
    attachments,
    uploadSessions,
    statistics,
    loading,
    error,
    totalFiles,
    totalSize,
    uploadingFiles,
    setFiles,
    addFile,
    updateFile,
    deleteFile,
    setReferences,
    setAttachments,
    setStatistics,
    setLoading,
    setError
  }
})
