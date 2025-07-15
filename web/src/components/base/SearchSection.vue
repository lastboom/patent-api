<template>
  <div class="macos-search-section">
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
</template>

<script setup>
import { reactive, watch } from 'vue'
import { Search, Refresh } from '@element-plus/icons-vue'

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
  }
})

const emit = defineEmits(['search', 'reset'])

const searchForm = reactive({
  keyword: '',
  ...props.defaultSearchForm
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
  handleReset
})
</script>

<style scoped>
.macos-search-section {
  background: transparent;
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