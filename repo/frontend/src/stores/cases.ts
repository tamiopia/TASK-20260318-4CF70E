import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { Case, CaseAssignment, CaseProcessingRecord, CaseFee, CaseComment, CaseStatus } from '@/types/cases'

export const useCasesStore = defineStore('cases', () => {
  const cases = ref<Case[]>([])
  const assignments = ref<CaseAssignment[]>([])
  const processingRecords = ref<CaseProcessingRecord[]>([])
  const fees = ref<CaseFee[]>([])
  const comments = ref<CaseComment[]>([])
  
  const loading = ref(false)
  const error = ref<string | null>(null)

  const totalCases = computed(() => cases.value.length)
  const activeCases = computed(() => cases.value.filter(c => c.status !== 'closed'))
  const assignedCases = computed(() => cases.value.filter(c => c.assigned_to))
  const overdueCases = computed(() => 
    cases.value.filter(c => {
      if (!c.due_date) return false
      const dueDate = new Date(c.due_date)
      const now = new Date()
      return dueDate < now && c.status !== 'closed'
    })
  )

  const setCases = (newCases: Case[]) => {
    cases.value = newCases
  }

  const addCase = (caseItem: Case) => {
    cases.value.push(caseItem)
  }

  const updateCase = (id: number, updates: Partial<Case>) => {
    const index = cases.value.findIndex(c => c.id === id)
    if (index !== -1) {
      cases.value[index] = { ...cases.value[index], ...updates }
    }
  }

  const deleteCase = (id: number) => {
    const index = cases.value.findIndex(c => c.id === id)
    if (index !== -1) {
      cases.value.splice(index, 1)
    }
  }

  const setAssignments = (newAssignments: CaseAssignment[]) => {
    assignments.value = newAssignments
  }

  const setProcessingRecords = (newRecords: CaseProcessingRecord[]) => {
    processingRecords.value = newRecords
  }

  const setFees = (newFees: CaseFee[]) => {
    fees.value = newFees
  }

  const setComments = (newComments: CaseComment[]) => {
    comments.value = newComments
  }

  const setLoading = (isLoading: boolean) => {
    loading.value = isLoading
  }

  const setError = (errorMessage: string | null) => {
    error.value = errorMessage
  }

  return {
    cases,
    assignments,
    processingRecords,
    fees,
    comments,
    loading,
    error,
    totalCases,
    activeCases,
    assignedCases,
    overdueCases,
    setCases,
    addCase,
    updateCase,
    deleteCase,
    setAssignments,
    setProcessingRecords,
    setFees,
    setComments,
    setLoading,
    setError
  }
})
