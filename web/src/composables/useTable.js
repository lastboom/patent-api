import { ref, reactive, computed, onUnmounted } from 'vue'
import { usePagination } from './usePagination'
import { useSearch } from './useSearch'

export function useTable(options = {}) {
  const {
    apiService,
    columns = [],
    searchFilters = [],
    defaultSearchForm = {},
    autoLoad = true,
    pageSize = 20,
    selection = false,
    searchCollapsed = false
  } = options

  // 使用分页和搜索功能
  const { pagination, paginationInfo, handlePageChange, handleSizeChange, resetPagination, updateTotal } = usePagination({ defaultPageSize: pageSize })
  const { searchForm, handleSearch, handleReset } = useSearch({ defaultSearchForm })

  // 表格数据
  const tableData = ref([])
  const loading = ref(false)
  const selectedRows = ref([])

  // 组件销毁状态
  const isDestroyed = ref(false)

  // 排序信息
  const sortInfo = reactive({
    prop: '',
    order: ''
  })

  // 加载数据
  const loadData = async (params = {}) => {
    if (!apiService?.getList || isDestroyed.value) return

    try {
      loading.value = true
      
      const requestParams = {
        ...searchForm,
        ...paginationInfo.value,
        ...params
      }

      // 添加排序参数
      if (sortInfo.prop) {
        requestParams.sortBy = sortInfo.prop
        requestParams.sortOrder = sortInfo.order === 'ascending' ? 'asc' : 'desc'
      }

      const response = await apiService.getList(requestParams)
      
      // 检查组件是否已销毁
      if (isDestroyed.value) return
      
      // 处理响应数据，确保tableData始终是数组
      let data = []
      let total = 0
      
      if (response && typeof response === 'object') {
        // 尝试从不同的字段获取数据
        if (Array.isArray(response.data)) {
          data = response.data
          total = response.total || response.count || data.length
        } else if (Array.isArray(response.list)) {
          data = response.list
          total = response.total || response.count || data.length
        } else if (Array.isArray(response)) {
          data = response
          total = data.length
        } else if (response.data && typeof response.data === 'object') {
          // 如果data是对象，可能包含list字段
          if (Array.isArray(response.data.list)) {
            data = response.data.list
            total = response.data.total || response.data.count || data.length
          } else if (Array.isArray(response.data.data)) {
            data = response.data.data
            total = response.data.total || response.data.count || data.length
          } else {
            console.warn('响应数据格式异常:', response)
            data = []
            total = 0
          }
        } else {
          console.warn('响应数据格式异常:', response)
          data = []
          total = 0
        }
      } else {
        console.warn('响应数据格式异常:', response)
        data = []
        total = 0
      }
      
      // 再次检查组件是否已销毁
      if (isDestroyed.value) return
      
      // 确保data是数组
      tableData.value = Array.isArray(data) ? data : []
      updateTotal(total)

      return response
    } catch (error) {
      console.error('加载数据失败:', error)
      if (!isDestroyed.value) {
        tableData.value = []
        updateTotal(0)
      }
      throw error
    } finally {
      if (!isDestroyed.value) {
        loading.value = false
      }
    }
  }

  // 搜索处理
  const onSearch = (searchParams) => {
    if (isDestroyed.value) return
    Object.assign(searchForm, searchParams)
    resetPagination()
    loadData()
  }

  // 重置搜索
  const onReset = () => {
    if (isDestroyed.value) return
    handleReset()
    resetPagination()
    loadData()
  }

  // 分页处理
  const onPageChange = (page) => {
    if (isDestroyed.value) return
    handlePageChange(page)
    loadData()
  }

  const onSizeChange = (size) => {
    if (isDestroyed.value) return
    handleSizeChange(size)
    loadData()
  }

  // 排序处理
  const onSortChange = ({ prop, order }) => {
    if (isDestroyed.value) return
    sortInfo.prop = prop
    sortInfo.order = order
    resetPagination()
    loadData()
  }

  // 选择处理
  const onSelectionChange = (selection) => {
    if (isDestroyed.value) return
    selectedRows.value = selection
  }

  // 行点击处理
  const onRowClick = (row, column, event) => {
    if (isDestroyed.value) return
    // 可以在这里添加行点击逻辑
  }

  // 行双击处理
  const onRowDblClick = (row, column, event) => {
    if (isDestroyed.value) return
    // 可以在这里添加行双击逻辑
  }

  // 刷新数据
  const refresh = () => {
    if (isDestroyed.value) return
    loadData()
  }

  // 重新加载（重置所有状态）
  const reload = () => {
    if (isDestroyed.value) return
    handleReset()
    resetPagination()
    sortInfo.prop = ''
    sortInfo.order = ''
    selectedRows.value = []
    loadData()
  }

  // 获取当前查询参数
  const getCurrentParams = () => {
    return {
      ...searchForm,
      ...paginationInfo.value,
      sortBy: sortInfo.prop,
      sortOrder: sortInfo.order === 'ascending' ? 'asc' : 'desc'
    }
  }

  // 表格配置
  const tableConfig = computed(() => ({
    data: tableData.value,
    loading: loading.value,
    columns,
    selection,
    showPagination: true,
    total: pagination.total,
    currentPage: pagination.currentPage,
    pageSize: pagination.pageSize,
    pageSizes: pagination.pageSizes
  }))

  // 搜索配置
  const searchConfig = computed(() => ({
    filters: searchFilters,
    defaultSearchForm,
    showAdvanced: searchFilters.some(filter => filter.advanced),
    showExport: !!apiService?.export,
    defaultCollapsed: searchCollapsed
  }))

  // 组件销毁时设置销毁状态
  onUnmounted(() => {
    isDestroyed.value = true
  })

  // 自动加载数据
  if (autoLoad) {
    loadData()
  }

  return {
    // 数据
    tableData,
    loading,
    selectedRows,
    pagination,
    searchForm,
    sortInfo,
    
    // 配置
    tableConfig,
    searchConfig,
    
    // 方法
    loadData,
    refresh,
    reload,
    onSearch,
    onReset,
    onPageChange,
    onSizeChange,
    onSortChange,
    onSelectionChange,
    onRowClick,
    onRowDblClick,
    getCurrentParams
  }
} 