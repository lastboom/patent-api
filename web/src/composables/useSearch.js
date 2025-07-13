import { ref, reactive, computed } from 'vue'
import { debounce } from '@/utils/common'

export function useSearch(options = {}) {
  const {
    defaultSearchForm = {},
    searchDelay = 300,
    autoSearch = true
  } = options

  const searchForm = reactive({
    keyword: '',
    ...defaultSearchForm
  })

  const searchLoading = ref(false)
  const searchResults = ref([])

  // 搜索历史
  const searchHistory = ref([])

  // 添加搜索历史
  const addSearchHistory = (keyword) => {
    if (!keyword || keyword.trim() === '') return
    
    const history = searchHistory.value.filter(item => item !== keyword)
    history.unshift(keyword)
    
    // 保持最多10条历史记录
    searchHistory.value = history.slice(0, 10)
    
    // 存储到localStorage
    localStorage.setItem('searchHistory', JSON.stringify(searchHistory.value))
  }

  // 加载搜索历史
  const loadSearchHistory = () => {
    try {
      const history = localStorage.getItem('searchHistory')
      if (history) {
        searchHistory.value = JSON.parse(history)
      }
    } catch (error) {
      console.error('加载搜索历史失败:', error)
    }
  }

  // 清空搜索历史
  const clearSearchHistory = () => {
    searchHistory.value = []
    localStorage.removeItem('searchHistory')
  }

  // 防抖搜索
  const debouncedSearch = debounce((searchFn) => {
    searchFn(searchForm)
  }, searchDelay)

  const handleSearch = (searchFn) => {
    if (searchForm.keyword) {
      addSearchHistory(searchForm.keyword)
    }
    searchFn(searchForm)
  }

  const handleReset = (resetFn) => {
    Object.keys(searchForm).forEach(key => {
      if (key === 'keyword') {
        searchForm[key] = ''
      } else {
        searchForm[key] = defaultSearchForm[key] || ''
      }
    })
    
    if (resetFn) {
      resetFn(searchForm)
    }
  }

  const handleKeywordChange = (searchFn) => {
    if (autoSearch && searchFn) {
      debouncedSearch(searchFn)
    }
  }

  // 高级搜索状态
  const showAdvancedSearch = ref(false)

  const toggleAdvancedSearch = () => {
    showAdvancedSearch.value = !showAdvancedSearch.value
  }

  // 搜索建议
  const searchSuggestions = ref([])

  const updateSearchSuggestions = (suggestions) => {
    searchSuggestions.value = suggestions
  }

  // 初始化
  loadSearchHistory()

  return {
    searchForm,
    searchLoading,
    searchResults,
    searchHistory,
    showAdvancedSearch,
    searchSuggestions,
    handleSearch,
    handleReset,
    handleKeywordChange,
    toggleAdvancedSearch,
    addSearchHistory,
    clearSearchHistory,
    updateSearchSuggestions
  }
} 