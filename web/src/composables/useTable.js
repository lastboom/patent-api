import { ref, reactive, computed } from 'vue'
import { usePagination } from './usePagination'
import { useSearch } from './useSearch'

export function useTable(options = {}) {
  const {
    apiService,
    columns = [],
    searchFilters = [],
    defaultSearchForm = {},
    autoLoad = true,
    pageSize = 20
  } = options

  // 使用分页和搜索功能
  const { pagination, paginationInfo, handlePageChange, handleSizeChange, resetPagination, updateTotal } = usePagination({ defaultPageSize: pageSize })
  const { searchForm, handleSearch, handleReset } = useSearch({ defaultSearchForm })

  // 表格数据
  const tableData = ref([])
  const loading = ref(false)
  const selectedRows = ref([])

  // 排序信息
  const sortInfo = reactive({
    prop: '',
    order: ''
  })

  // 加载数据
  const loadData = async (params = {}) => {
    if (!apiService?.getList) return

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
      
      // 处理响应数据
      if (response.data) {
        tableData.value = response.data.list || response.data.data || response.data
        updateTotal(response.data.total || response.data.count || 0)
      } else {
        tableData.value = response.list || response.data || response
        updateTotal(response.total || response.count || tableData.value.length)
      }

      return response
    } catch (error) {
      console.error('加载数据失败:', error)
      tableData.value = []
      updateTotal(0)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 搜索处理
  const onSearch = (searchParams) => {
    Object.assign(searchForm, searchParams)
    resetPagination()
    loadData()
  }

  // 重置搜索
  const onReset = () => {
    handleReset()
    resetPagination()
    loadData()
  }

  // 分页处理
  const onPageChange = (page) => {
    handlePageChange(page)
    loadData()
  }

  const onSizeChange = (size) => {
    handleSizeChange(size)
    loadData()
  }

  // 排序处理
  const onSortChange = ({ prop, order }) => {
    sortInfo.prop = prop
    sortInfo.order = order
    resetPagination()
    loadData()
  }

  // 选择处理
  const onSelectionChange = (selection) => {
    selectedRows.value = selection
  }

  // 行点击处理
  const onRowClick = (row, column, event) => {
    // 可以在这里添加行点击逻辑
  }

  // 行双击处理
  const onRowDblClick = (row, column, event) => {
    // 可以在这里添加行双击逻辑
  }

  // 刷新数据
  const refresh = () => {
    loadData()
  }

  // 重新加载（重置所有状态）
  const reload = () => {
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
    showExport: !!apiService?.export
  }))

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