<template>
  <SearchSection
    :search-placeholder="searchPlaceholder"
    :show-search-input="showSearchInput"
    :default-search-form="defaultSearchForm"
    :default-collapsed="defaultCollapsed"
    @search="handleSearch"
    @reset="handleReset"
    @collapse-change="handleCollapseChange"
  >
    <template #filters="{ searchForm }">
      <!-- 动态筛选器 -->
      <template v-for="filter in filters" :key="filter.key">
        <el-form-item v-if="shouldShowFilter(filter)" :label="filter.label">
          <!-- 下拉选择 -->
          <el-select
            v-if="filter.type === 'select'"
            v-model="searchForm[filter.key]"
            :placeholder="filter.placeholder"
            :clearable="filter.clearable !== false"
            :multiple="filter.multiple"
            :class="filter.class"
          >
            <el-option
              v-for="option in filter.options"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </el-select>
          
          <!-- 日期选择 -->
          <el-date-picker
            v-else-if="filter.type === 'date'"
            v-model="searchForm[filter.key]"
            :type="filter.dateType || 'date'"
            :placeholder="filter.placeholder"
            :format="filter.format"
            :value-format="filter.valueFormat"
            :clearable="filter.clearable !== false"
            :class="filter.class"
          />
          
          <!-- 日期范围选择 -->
          <el-date-picker
            v-else-if="filter.type === 'daterange'"
            v-model="searchForm[filter.key]"
            type="daterange"
            :start-placeholder="filter.startPlaceholder || '开始日期'"
            :end-placeholder="filter.endPlaceholder || '结束日期'"
            :format="filter.format"
            :value-format="filter.valueFormat"
            :clearable="filter.clearable !== false"
            :class="filter.class"
          />
          
          <!-- 数字输入 -->
          <el-input-number
            v-else-if="filter.type === 'number'"
            v-model="searchForm[filter.key]"
            :placeholder="filter.placeholder"
            :min="filter.min"
            :max="filter.max"
            :step="filter.step"
            :precision="filter.precision"
            :class="filter.class"
          />
          
          <!-- 开关 -->
          <el-switch
            v-else-if="filter.type === 'switch'"
            v-model="searchForm[filter.key]"
            :active-text="filter.activeText"
            :inactive-text="filter.inactiveText"
            :class="filter.class"
          />
          
          <!-- 文本输入 -->
          <el-input
            v-else
            v-model="searchForm[filter.key]"
            :placeholder="filter.placeholder"
            :clearable="filter.clearable !== false"
            :class="filter.class"
          />
        </el-form-item>
      </template>
    </template>
    
    <template #extra-actions>
      <el-button v-if="showAdvanced" type="info" @click="toggleAdvanced">
        {{ showAdvancedFilters ? '收起' : '高级筛选' }}
      </el-button>
      <el-button v-if="showExport" type="success" @click="handleExport">
        导出
      </el-button>
    </template>
  </SearchSection>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import SearchSection from '@/components/base/SearchSection.vue'

const props = defineProps({
  filters: {
    type: Array,
    default: () => []
  },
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
  showAdvanced: {
    type: Boolean,
    default: false
  },
  showExport: {
    type: Boolean,
    default: false
  },
  defaultCollapsed: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['search', 'reset', 'export', 'collapse-change'])

const showAdvancedFilters = ref(false)

const shouldShowFilter = (filter) => {
  if (!filter.advanced) return true
  return showAdvancedFilters.value
}

const toggleAdvanced = () => {
  showAdvancedFilters.value = !showAdvancedFilters.value
}

const handleSearch = (searchForm) => {
  emit('search', searchForm)
}

const handleReset = (searchForm) => {
  showAdvancedFilters.value = false
  emit('reset', searchForm)
}

const handleExport = () => {
  emit('export')
}

const handleCollapseChange = (collapsed) => {
  emit('collapse-change', collapsed)
}
</script> 