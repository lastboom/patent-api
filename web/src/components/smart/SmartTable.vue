<template>
  <TableContainer
    :data="data"
    :loading="loading"
    :height="height"
    :max-height="maxHeight"
    :show-pagination="showPagination"
    :total="total"
    :current-page="currentPage"
    :page-size="pageSize"
    :page-sizes="pageSizes"
    @selection-change="handleSelectionChange"
    @sort-change="handleSortChange"
    @row-click="handleRowClick"
    @row-dblclick="handleRowDblClick"
    @page-change="handlePageChange"
    @size-change="handleSizeChange"
  >
    <!-- 选择列 -->
    <el-table-column
      v-if="selection"
      type="selection"
      width="55"
      fixed="left"
    />
    
    <!-- 动态生成表格列 -->
    <template v-for="column in columns" :key="column.prop">
      <el-table-column
        v-if="!column.hidden"
        :type="column.type === 'selection' ? 'selection' : undefined"
        :prop="column.prop"
        :label="column.label"
        :width="column.width"
        :min-width="column.minWidth"
        :fixed="column.fixed"
        :sortable="column.sortable"
        :align="column.align || 'left'"
        :show-overflow-tooltip="column.showOverflowTooltip !== false"
      >
        <template #default="scope" v-if="column.slot || column.formatter || column.type">
          <!-- 自定义插槽 -->
          <slot 
            v-if="column.slot" 
            :name="column.slot" 
            :row="scope.row" 
            :column="scope.column" 
            :$index="scope.$index"
          />
          
          <!-- 状态标签 -->
          <el-tag
            v-else-if="column.type === 'tag'"
            :type="getTagType(scope.row[column.prop], column.tagMap, column.tagType)"
            :class="column.class"
          >
            {{ getTagText(scope.row[column.prop], column.tagMap) }}
          </el-tag>
          
          <!-- 开关 -->
          <el-switch
            v-else-if="column.type === 'switch'"
            v-model="scope.row[column.prop]"
            :disabled="column.disabled"
            @change="handleSwitchChange(scope.row, column)"
          />
          
          <!-- 图片 -->
          <el-image
            v-else-if="column.type === 'image'"
            :src="scope.row[column.prop]"
            :preview-src-list="[scope.row[column.prop]]"
            :style="{ width: column.imageWidth || '50px', height: column.imageHeight || '50px' }"
            fit="cover"
          />
          
          <!-- 链接 -->
          <el-link
            v-else-if="column.type === 'link'"
            :type="column.linkType || 'primary'"
            @click="handleLinkClick(scope.row, column)"
          >
            {{ scope.row[column.prop] }}
          </el-link>
          
          <!-- 日期格式化 -->
          <span v-else-if="column.type === 'date'">
            {{ column.formatter ? column.formatter(scope.row[column.prop], scope.row) : scope.row[column.prop] }}
          </span>
          
          <!-- 货币格式化 -->
          <span v-else-if="column.type === 'currency'" class="currency-amount">
            {{ formatCurrency(scope.row[column.prop] || 0) }}
          </span>
          
          <!-- 操作按钮 -->
          <div v-else-if="column.type === 'actions'" class="table-actions">
            <template v-for="action in column.actions" :key="action.key">
              <el-button
                v-if="!action.hidden || !action.hidden(scope.row)"
                :type="action.type || 'primary'"
                :size="action.size || 'small'"
                :icon="action.icon"
                :disabled="action.disabled && action.disabled(scope.row)"
                :class="action.class"
                @click="handleActionClick(scope.row, action)"
              >
                {{ action.label }}
              </el-button>
            </template>
          </div>
          
          <!-- 格式化显示 -->
          <span v-else-if="column.formatter">
            {{ column.formatter(scope.row[column.prop], scope.row) }}
          </span>
          
          <!-- 默认显示 -->
          <span v-else>
            {{ scope.row[column.prop] }}
          </span>
        </template>
      </el-table-column>
    </template>
    
    <!-- 自定义列插槽 -->
    <slot />
  </TableContainer>
</template>

<script setup>
import { computed } from 'vue'
import TableContainer from '@/components/base/TableContainer.vue'
import { formatCurrency } from '@/utils/format'

const props = defineProps({
  data: {
    type: Array,
    default: () => []
  },
  columns: {
    type: Array,
    default: () => []
  },
  selection: {
    type: Boolean,
    default: false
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
    default: 600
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
  }
})

const emit = defineEmits([
  'selection-change',
  'sort-change',
  'row-click',
  'row-dblclick',
  'page-change',
  'size-change',
  'switch-change',
  'link-click',
  'action-click'
])

const getTagType = (value, tagMap, tagType) => {
  // 如果有tagType函数，优先使用
  if (typeof tagType === 'function') {
    const result = tagType(value)
    // 确保返回的类型是ElTag支持的类型
    const validTypes = ['primary', 'success', 'info', 'warning', 'danger']
    return validTypes.includes(result) ? result : 'info'
  }
  
  // 如果有tagMap配置，使用tagMap
  if (!tagMap) return 'info'
  const item = tagMap.find(item => item.value === value)
  const type = item ? item.type : 'info'
  
  // 确保返回的类型是ElTag支持的类型
  const validTypes = ['primary', 'success', 'info', 'warning', 'danger']
  return validTypes.includes(type) ? type : 'info'
}

const getTagText = (value, tagMap) => {
  if (!tagMap) return value
  const item = tagMap.find(item => item.value === value)
  return item ? item.label : value
}

const handleSelectionChange = (selection) => {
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

const handlePageChange = (pageInfo) => {
  emit('page-change', pageInfo)
}

const handleSizeChange = (sizeInfo) => {
  emit('size-change', sizeInfo)
}

const handleSwitchChange = (row, column) => {
  emit('switch-change', row, column)
}

const handleLinkClick = (row, column) => {
  emit('link-click', row, column)
}

const handleActionClick = (row, action) => {
  if (action.handler) {
    action.handler(row)
  }
  emit('action-click', row, action)
}
</script>

<style scoped>
.table-actions {
  display: flex;
  gap: 4px;
  flex-wrap: nowrap;
  align-items: center;
}

.table-actions .el-button {
  padding: 0 8px;
  font-size: 12px;
  height: 24px;
  white-space: nowrap;
}
</style> 