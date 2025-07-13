import { ref, reactive, computed } from 'vue'

export function usePagination(options = {}) {
  const {
    defaultPageSize = 20,
    pageSizes = [10, 20, 50, 100]
  } = options

  const pagination = reactive({
    currentPage: 1,
    pageSize: defaultPageSize,
    total: 0,
    pageSizes
  })

  const loading = ref(false)

  const paginationInfo = computed(() => ({
    page: pagination.currentPage,
    pageSize: pagination.pageSize,
    offset: (pagination.currentPage - 1) * pagination.pageSize,
    limit: pagination.pageSize
  }))

  const handlePageChange = (page) => {
    pagination.currentPage = page
  }

  const handleSizeChange = (size) => {
    pagination.pageSize = size
    pagination.currentPage = 1 // 重置到第一页
  }

  const resetPagination = () => {
    pagination.currentPage = 1
    pagination.total = 0
  }

  const updateTotal = (total) => {
    pagination.total = total
  }

  return {
    pagination,
    loading,
    paginationInfo,
    handlePageChange,
    handleSizeChange,
    resetPagination,
    updateTotal
  }
} 