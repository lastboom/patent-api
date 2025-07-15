<template>
  <PageContainer
    :title="title"
    :header-icon="headerIcon"
    :show-stats="showStats"
    :show-search="showSearch"
    :stat-cards="stats"
  >
    <!-- 横幅区域 -->
    <template #banner>
      <slot name="banner" />
    </template>

    <!-- 统计卡片 -->
    <template #stats>
      <slot name="stats" />
    </template>

    <!-- 操作按钮 -->
    <template #actions>
      <ActionButtons
        :actions="actions"
        @action="handleAction"
      />
      <slot name="actions" />
    </template>

    <!-- 搜索区域 -->
    <template #search>
      <SmartSearch
        v-bind="searchConfig"
        @search="onSearch"
        @reset="onReset"
        @export="onExport"
        @collapse-change="onSearchCollapseChange"
      />
    </template>

    <!-- 表格内容 -->
    <SmartTable
      v-bind="tableConfig"
      @selection-change="onSelectionChange"
      @sort-change="onSortChange"
      @row-click="onRowClick"
      @row-dblclick="onRowDblClick"
      @page-change="onPageChange"
      @size-change="onSizeChange"
      @action-click="onActionClick"
    >
      <!-- 自定义列插槽 -->
      <slot />
    </SmartTable>

    <!-- 表单对话框 -->
    <FormDialog
      v-model="dialogVisible"
      :title="entityName"
      :form-data="formData"
      :rules="formRules"
      :loading="dialogLoading"
      :is-edit="isEdit"
      @confirm="onSaveData"
      @cancel="onCloseDialog"
    >
      <template #form="{ formData }">
        <slot name="form" :formData="formData" />
      </template>
    </FormDialog>

    <!-- 额外内容 -->
    <template #extra>
      <slot name="extra" />
    </template>
  </PageContainer>
</template>

<script setup>
import { computed } from 'vue'
import PageContainer from '@/components/base/PageContainer.vue'
import ActionButtons from '@/components/base/ActionButtons.vue'
import SmartSearch from '@/components/smart/SmartSearch.vue'
import SmartTable from '@/components/smart/SmartTable.vue'
import FormDialog from '@/components/base/FormDialog.vue'
import { useTable } from '@/composables/useTable'
import { useCRUD } from '@/composables/useCRUD'

const props = defineProps({
  title: {
    type: String,
    required: true
  },
  headerIcon: {
    type: [String, Object],
    default: null
  },
  showStats: {
    type: Boolean,
    default: true
  },
  showSearch: {
    type: Boolean,
    default: true
  },
  stats: {
    type: Array,
    default: () => []
  },
  apiService: {
    type: Object,
    required: true
  },
  entityName: {
    type: String,
    default: '记录'
  },
  columns: {
    type: Array,
    default: () => []
  },
  searchFilters: {
    type: Array,
    default: () => []
  },
  defaultSearchForm: {
    type: Object,
    default: () => ({})
  },
  defaultFormData: {
    type: Object,
    default: () => ({})
  },
  formRules: {
    type: Object,
    default: () => ({})
  },
  actions: {
    type: Array,
    default: () => []
  },
  pageSize: {
    type: Number,
    default: 20
  },
  selection: {
    type: Boolean,
    default: false
  },
  searchCollapsed: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits([
  'action',
  'search',
  'reset',
  'export',
  'selection-change',
  'sort-change',
  'row-click',
  'row-dblclick',
  'page-change',
  'size-change',
  'action-click',
  'save-data',
  'close-dialog',
  'search-collapse-change'
])

// 使用表格功能
const {
  tableData,
  loading,
  selectedRows,
  pagination,
  searchForm,
  sortInfo,
  tableConfig,
  searchConfig,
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
} = useTable({
  apiService: props.apiService,
  columns: props.columns,
  searchFilters: props.searchFilters,
  defaultSearchForm: props.defaultSearchForm,
  pageSize: props.pageSize,
  selection: props.selection,
  searchCollapsed: props.searchCollapsed
})

// 使用CRUD功能
const {
  formData,
  dialogVisible,
  dialogLoading,
  isEdit,
  currentEditId,
  dialogTitle,
  showAddDialog,
  showEditDialog,
  saveData,
  deleteData,
  batchDelete,
  exportData,
  refreshData,
  handleSelectionChange,
  closeDialog,
  resetForm
} = useCRUD({
  apiService: props.apiService,
  entityName: props.entityName,
  defaultFormData: props.defaultFormData,
  validateRules: props.formRules
})

// 处理操作按钮点击
const handleAction = (action) => {
  switch (action.key) {
    case 'add':
      showAddDialog()
      break
    case 'refresh':
      refresh()
      break
    case 'export':
      onExport()
      break
    case 'batch-delete':
      batchDelete()
      break
    default:
      emit('action', action)
  }
}

// 处理表格操作
const onActionClick = (row, action) => {
  switch (action.key) {
    case 'edit':
      showEditDialog(row)
      break
    case 'delete':
      deleteData(row.id, row.name)
      break
    case 'view':
      emit('action-click', row, action)
      break
    default:
      emit('action-click', row, action)
  }
}

// 处理导出
const onExport = async () => {
  const params = getCurrentParams()
  await exportData(params)
  emit('export', params)
}

// 处理保存数据
const onSaveData = async (data) => {
  const result = await saveData()
  if (result) {
    refresh()
    emit('save-data', data, result)
  }
}

// 处理关闭对话框
const onCloseDialog = () => {
  closeDialog()
  emit('close-dialog')
}

// 处理搜索折叠状态变化
const onSearchCollapseChange = (collapsed) => {
  emit('search-collapse-change', collapsed)
}

// 暴露方法给父组件
defineExpose({
  refresh,
  reload,
  showAddDialog,
  showEditDialog,
  deleteData,
  batchDelete,
  exportData,
  tableData,
  loading,
  selectedRows,
  searchForm,
  formData,
  dialogVisible,
  getCurrentParams
})
</script> 