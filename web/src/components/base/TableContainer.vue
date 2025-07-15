<template>
  <div class="macos-table-container">
    <el-table
      ref="tableRef"
      :data="data"
      :loading="loading"
      class="macos-table"
      :height="height"
      :max-height="maxHeight"
      v-bind="$attrs"
      @selection-change="handleSelectionChange"
      @sort-change="handleSortChange"
      @row-click="handleRowClick"
      @row-dblclick="handleRowDblClick"
    >
      <slot />
    </el-table>
    
    <!-- 分页组件 -->
    <div v-if="showPagination" class="macos-pagination">
      <el-pagination
        :current-page="currentPage"
        :page-size="pageSize"
        :total="total"
        :page-sizes="pageSizes"
        :small="small"
        :disabled="loading"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="handleSizeChange"
        @current-change="handleCurrentChange"
      >
        <!-- 自定义总数显示，包含选择信息 -->
        <template #total>
          <span class="pagination-total-info">
            共 {{ total }} 条记录
            <span v-if="selectedRows.length > 0" class="selected-info">
              ，已选择 {{ selectedRows.length }} 条
            </span>
          </span>
        </template>
      </el-pagination>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'

const props = defineProps({
  data: {
    type: Array,
    default: () => []
  },
  loading: {
    type: Boolean,
    default: false
  },
  height: {
    type: [String, Number],
    default: 'auto'
  },
  maxHeight: {
    type: [String, Number],
    default: 'calc(100vh - 280px)' // 减少偏移量，给表格更多空间
  },
  showPagination: {
    type: Boolean,
    default: true
  },
  total: {
    type: Number,
    default: 0
  },
  currentPage: {
    type: Number,
    default: 1
  },
  pageSize: {
    type: Number,
    default: 20
  },
  pageSizes: {
    type: Array,
    default: () => [10, 20, 50, 100]
  },
  small: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits([
  'selection-change',
  'sort-change',
  'row-click',
  'row-dblclick',
  'page-change',
  'size-change',
  'update:currentPage',
  'update:pageSize'
])

const tableRef = ref()
const selectedRows = ref([])

const handleSelectionChange = (selection) => {
  selectedRows.value = selection
  emit('selection-change', selection)
}

const handleSortChange = (sortInfo) => {
  emit('sort-change', sortInfo)
}

const handleRowClick = (row, column, event) => {
  emit('row-click', row, column, event)
}

const handleRowDblClick = (row, column, event) => {
  emit('row-dblclick', row, column, event)
}

const handleCurrentChange = (page) => {
  emit('update:currentPage', page)
  emit('page-change', page)
}

const handleSizeChange = (size) => {
  emit('update:pageSize', size)
  emit('size-change', size)
}

// 表格方法
const clearSelection = () => {
  tableRef.value?.clearSelection()
}

const toggleRowSelection = (row, selected) => {
  tableRef.value?.toggleRowSelection(row, selected)
}

const toggleAllSelection = () => {
  tableRef.value?.toggleAllSelection()
}

const setCurrentRow = (row) => {
  tableRef.value?.setCurrentRow(row)
}

const clearSort = () => {
  tableRef.value?.clearSort()
}

const doLayout = () => {
  tableRef.value?.doLayout()
}

defineExpose({
  tableRef,
  selectedRows,
  clearSelection,
  toggleRowSelection,
  toggleAllSelection,
  setCurrentRow,
  clearSort,
  doLayout
})
</script>

<style scoped>
.macos-table-container {
  display: flex;
  flex-direction: column;
  height: 100%;
}

.macos-table {
  flex: 1;
  overflow: auto;
}

.macos-table :deep(.el-table__body-wrapper) {
  overflow-y: auto;
  overflow-x: auto;
}

.macos-table :deep(.el-table__header-wrapper) {
  background: #f8f9fa;
}

.macos-table :deep(.el-table__header) {
  background: #f8f9fa;
  font-weight: 600;
}

.macos-table :deep(.el-table__row) {
  transition: background-color 0.2s ease;
}

.macos-table :deep(.el-table__row:hover) {
  background: #f8f9fa !important;
}

.macos-pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 10px 16px; /* 减少分页器内边距 */
  background: #f8f9fa;
  border-top: 1px solid #e5e7eb;
  flex-shrink: 0;
  margin-top: auto; /* 确保分页器贴底 */
  min-height: 44px; /* 设置最小高度 */
}

/* 自定义分页总数显示样式 */
.pagination-total-info {
  color: #6b7280;
  font-size: 14px;
  font-weight: 500;
}

.pagination-total-info .selected-info {
  color: #409eff;
  font-weight: 600;
}

/* 滚动条样式 */
.macos-table :deep(.el-table__body-wrapper::-webkit-scrollbar) {
  width: 8px;
  height: 8px;
}

.macos-table :deep(.el-table__body-wrapper::-webkit-scrollbar-track) {
  background: rgba(0, 0, 0, 0.1);
  border-radius: 4px;
}

.macos-table :deep(.el-table__body-wrapper::-webkit-scrollbar-thumb) {
  background: linear-gradient(180deg, #bdc3c7, #95a5a6);
  border-radius: 4px;
}

.macos-table :deep(.el-table__body-wrapper::-webkit-scrollbar-thumb:hover) {
  background: linear-gradient(180deg, #95a5a6, #7f8c8d);
}

/* 确保分页组件样式 */
.macos-pagination :deep(.el-pagination) {
  display: flex;
  align-items: center;
  gap: 8px;
}

.macos-pagination :deep(.el-pagination__total) {
  color: #6b7280;
  font-size: 14px;
  margin-right: 8px;
}

.macos-pagination :deep(.el-pagination__sizes) {
  margin-left: 0;
  margin-right: 8px;
}

.macos-pagination :deep(.el-pagination__jump) {
  color: #6b7280;
  font-size: 14px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .macos-pagination {
    padding: 12px 16px;
  }
  
  .pagination-total-info {
    font-size: 12px;
  }
  
  .pagination-total-info .selected-info {
    display: block;
    margin-top: 4px;
  }
}
</style> 