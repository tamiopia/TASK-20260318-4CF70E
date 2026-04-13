export const formatDate = (date: string): string => {
  return new Date(date).toLocaleDateString()
}

export const formatDateTime = (date: string): string => {
  return new Date(date).toLocaleString()
}

export const formatFileSize = (bytes: number): string => {
  if (bytes === 0) return '0 Bytes'
  const k = 1024
  const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  const size = parseFloat((bytes / Math.pow(k, i)).toFixed(2))
  return `${size} ${sizes[i]}`
}

export const getStatusColor = (status: string): string => {
  switch (status) {
    case 'active':
      return '#67c23a'
    case 'inactive':
      return '#dc3545'
    case 'expired':
      return '#f56c6c'
    case 'suspended':
      return '#ff9800'
    default:
      return '#6c757d'
  }
}

export const truncateText = (text: string, maxLength: number): string => {
  if (text.length <= maxLength) return text
  return text.substring(0, maxLength) + '...'
}

export const debounce = <T extends (...args: any[]) => any>(
  func: T,
  delay: number
): (...args: Parameters<T>) => void => {
  let timeoutId: ReturnType<typeof setTimeout>
  return (...args: Parameters<T>) => {
    clearTimeout(timeoutId)
    timeoutId = setTimeout(() => func(...args), delay)
  }
}
