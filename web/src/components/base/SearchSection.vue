<template>
  <div class="macos-search-section">
    <!-- 收缩/展开按钮 -->
    <div class="search-toggle-bar">
      <div class="search-toggle-left">
        <el-icon class="search-icon"><Search /></el-icon>
        <span class="search-title">搜索筛选</span>
      </div>
      <el-button
        @click="toggleCollapse"
        :icon="isCollapsed ? ArrowDown : ArrowUp"
        circle
        size="small"
        class="toggle-button"
      />
    </div>
    
    <!-- 搜索表单区域 -->
    <div 
      class="search-form-container"
      :class="{ 'collapsed': isCollapsed }"
    >
      <el-form :model="searchForm" inline class="macos-form">
        <slot name="filters" :searchForm="searchForm" />
        
        <el-form-item v-if="showSearchInput">
          <el-input
            v-model="searchForm.keyword"
            :placeholder="searchPlaceholder"
            clearable
            class="macos-input"
            @keyup.enter="handleSearch"
          >
            <template #append>
              <el-button @click="handleSearch" :icon="Search" />
            </template>
          </el-input>
        </el-form-item>
        
        <el-form-item>
          <div class="macos-search-actions">
            <el-button type="primary" @click="handleSearch" :icon="Search">
              搜索
            </el-button>
            <el-button @click="handleReset" :icon="Refresh">
              重置
            </el-button>
            <slot name="extra-actions" />
          </div>
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<script setup>
import { reactive, watch, ref, onMounted } from 'vue'
import { Search, Refresh, ArrowDown, ArrowUp } from '@element-plus/icons-vue'

const props = defineProps({
  searchPlaceholder: {
    type: String,
    default: '请输入搜索关键词...'
  },
  showSearchInput: {
    type: Boolean,
    default: true
  },
  defaultSearchForm: {
    type: Object,
    default: () => ({})
  },
  defaultCollapsed: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['search', 'reset', 'collapse-change'])

const searchForm = reactive({
  keyword: '',
  ...props.defaultSearchForm
})

const isCollapsed = ref(props.defaultCollapsed)

// 切换收缩/展开状态
const toggleCollapse = () => {
  isCollapsed.value = !isCollapsed.value
  emit('collapse-change', isCollapsed.value)
  
  // 保存状态到localStorage
  localStorage.setItem('searchSectionCollapsed', isCollapsed.value.toString())
}

// 从localStorage恢复状态
onMounted(() => {
  const savedState = localStorage.getItem('searchSectionCollapsed')
  if (savedState !== null) {
    isCollapsed.value = savedState === 'true'
  }
})

const handleSearch = () => {
  emit('search', searchForm)
}

const handleReset = () => {
  Object.keys(searchForm).forEach(key => {
    if (key === 'keyword') {
      searchForm[key] = ''
    } else {
      searchForm[key] = props.defaultSearchForm[key] || ''
    }
  })
  emit('reset', searchForm)
}

// 监听外部变化
watch(() => props.defaultSearchForm, (newVal) => {
  Object.assign(searchForm, newVal)
}, { deep: true })

defineExpose({
  searchForm,
  handleSearch,
  handleReset,
  isCollapsed,
  toggleCollapse
})
</script>

<style scoped>
.macos-search-section {
  background: transparent;
}

/* 收缩/展开控制栏 */
.search-toggle-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8px 12px;
  background: rgba(255, 255, 255, 0.8);
  border-radius: 6px;
  margin-bottom: 8px;
  border: 1px solid rgba(0, 0, 0, 0.1);
  backdrop-filter: blur(10px);
  transition: all 0.3s ease;
}

.search-toggle-bar:hover {
  background: rgba(255, 255, 255, 0.9);
  border-color: rgba(0, 0, 0, 0.15);
}

.search-toggle-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.search-icon {
  font-size: 16px;
  color: #409eff;
}

.search-title {
  font-size: 14px;
  font-weight: 500;
  color: #374151;
}

.toggle-button {
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: rgba(64, 158, 255, 0.1);
  border: 1px solid rgba(64, 158, 255, 0.3);
  color: #409eff;
  transition: all 0.3s ease;
}

.toggle-button:hover {
  background: rgba(64, 158, 255, 0.2);
  border-color: rgba(64, 158, 255, 0.5);
  transform: scale(1.1);
}

/* 搜索表单容器 */
.search-form-container {
  max-height: 200px;
  overflow: hidden;
  transition: all 0.4s cubic-bezier(0.25, 0.8, 0.25, 1);
  opacity: 1;
  transform: translateY(0);
}

.search-form-container.collapsed {
  max-height: 0;
  opacity: 0;
  transform: translateY(-10px);
  margin-bottom: -8px;
}

.macos-form {
  margin: 0;
  line-height: 1.2;
}

.macos-form :deep(.el-form-item) {
  margin-bottom: 4px;
}

.macos-form :deep(.el-form-item__content) {
  line-height: 1.2;
}

.macos-form .el-form-item {
  margin-bottom: 4px;
  margin-right: 12px;
}

.macos-form .el-form-item:last-child {
  margin-right: 0;
}

.macos-form .el-form-item__label {
  padding: 0 6px 0 0;
  font-size: 12px;
  font-weight: 500;
  color: #374151;
  line-height: 1.2;
}

.macos-input {
  width: 250px;
}

/* 压缩表单元素高度 */
.macos-form :deep(.el-input__wrapper) {
  min-height: 28px;
}

.macos-form :deep(.el-input__inner) {
  padding: 0 8px;
  font-size: 12px;
}

.macos-form :deep(.el-select) {
  height: 28px;
}

.macos-form :deep(.el-select .el-input__wrapper) {
  min-height: 28px;
}

.macos-form :deep(.el-date-editor) {
  height: 28px;
}

.macos-form :deep(.el-date-editor .el-input__wrapper) {
  min-height: 28px;
}

.macos-search-actions {
  display: flex;
  gap: 6px;
  align-items: center;
}

.macos-search-actions .el-button {
  margin-left: 0;
  height: 28px;
  padding: 0 10px;
  font-size: 12px;
}

.macos-form :deep(.el-button) {
  height: 28px;
  padding: 0 10px;
  font-size: 12px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .macos-search-section {
    padding: 0;
  }
  
  .search-toggle-bar {
    padding: 6px 10px;
  }
  
  .search-title {
    font-size: 13px;
  }
  
  .macos-form {
    display: block;
  }
  
  .macos-form .el-form-item {
    display: block;
    margin-bottom: 4px;
    margin-right: 0;
  }
  
  .macos-input {
    width: 100%;
  }
  
  .macos-search-actions {
    justify-content: flex-start;
  }
}
</style> 