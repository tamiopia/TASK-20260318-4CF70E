import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import type { Client, Supplier, QualificationProfile, MedicationRestriction, PrescriptionRecord, PurchaseLedger } from '@/types/compliance'

export const useComplianceStore = defineStore('compliance', () => {
  const clients = ref<Client[]>([])
  const suppliers = ref<Supplier[]>([])
  const qualifications = ref<QualificationProfile[]>([])
  const medicationRestrictions = ref<MedicationRestriction[]>([])
  const prescriptions = ref<PrescriptionRecord[]>([])
  const purchaseLedger = ref<PurchaseLedger[]>([])
  
  const loading = ref(false)
  const error = ref<string | null>(null)

  const totalClients = computed(() => clients.value.length)
  const activeClients = computed(() => clients.value.filter(c => c.status === 'active'))
  const totalSuppliers = computed(() => suppliers.value.length)
  const activeSuppliers = computed(() => suppliers.value.filter(s => s.status === 'active'))
  const expiringQualifications = computed(() => 
    qualifications.value.filter(q => {
      if (!q.expiry_date) return false
      const expiryDate = new Date(q.expiry_date)
      const thirtyDaysFromNow = new Date()
      thirtyDaysFromNow.setDate(thirtyDaysFromNow.getDate() + 30)
      return expiryDate <= thirtyDaysFromNow
    })
  )

  const setClients = (newClients: Client[]) => {
    clients.value = newClients
  }

  const setSuppliers = (newSuppliers: Supplier[]) => {
    suppliers.value = newSuppliers
  }

  const setQualifications = (newQualifications: QualificationProfile[]) => {
    qualifications.value = newQualifications
  }

  const addClient = (client: Client) => {
    clients.value.push(client)
  }

  const updateClient = (id: number, updates: Partial<Client>) => {
    const index = clients.value.findIndex(c => c.id === id)
    if (index !== -1) {
      clients.value[index] = { ...clients.value[index], ...updates }
    }
  }

  const deleteClient = (id: number) => {
    const index = clients.value.findIndex(c => c.id === id)
    if (index !== -1) {
      clients.value.splice(index, 1)
    }
  }

  const addSupplier = (supplier: Supplier) => {
    suppliers.value.push(supplier)
  }

  const updateSupplier = (id: number, updates: Partial<Supplier>) => {
    const index = suppliers.value.findIndex(s => s.id === id)
    if (index !== -1) {
      suppliers.value[index] = { ...suppliers.value[index], ...updates }
    }
  }

  const deleteSupplier = (id: number) => {
    const index = suppliers.value.findIndex(s => s.id === id)
    if (index !== -1) {
      suppliers.value.splice(index, 1)
    }
  }

  const setLoading = (isLoading: boolean) => {
    loading.value = isLoading
  }

  const setError = (errorMessage: string | null) => {
    error.value = errorMessage
  }

  return {
    clients,
    suppliers,
    qualifications,
    medicationRestrictions,
    prescriptions,
    purchaseLedger,
    loading,
    error,
    totalClients,
    activeClients,
    totalSuppliers,
    activeSuppliers,
    expiringQualifications,
    setClients,
    setSuppliers,
    setQualifications,
    addClient,
    updateClient,
    deleteClient,
    addSupplier,
    updateSupplier,
    deleteSupplier,
    setLoading,
    setError
  }
})
