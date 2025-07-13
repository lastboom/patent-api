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