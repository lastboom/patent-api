<template>
  <ListPageTemplate
    title="通知书管理"
    :header-icon="Document"
    entity-name="通知书"
    :api-service="noticeApi"
    :columns="visibleColumns"
    :search-filters="searchFilters"
    :actions="actions"
    :selection="true"
    @action="handleAction"
    @view-detail="handleViewDetail"
    @custom-action="handleCustomAction"
    @action-click="handleActionClick"
    @selection-change="handleSelectionChange"
  >
    <!-- 统计卡片 -->
    <template #stats>
      <StatCard
        :icon="Document"
        :value="stats.total"
        label="总通知书数"
        type="default"
      />
      <StatCard
        :icon="Calendar"
        :value="stats.today"
        label="今日通知书"
        type="primary"
      />
      <StatCard
        :icon="Warning"
        :value="stats.expired"
        label="即将到期"
        type="warning"
      />
      <StatCard
        :icon="Check"
        :value="processedPercentage"
        label="处理进度"
        type="success"
        suffix="%"
      />
    </template>

    <!-- 自定义操作按钮 -->
    <template #extra-actions>
      <el-button @click="handleColumnSettings" :icon="Setting" size="small">
        字段设置
      </el-button>
      <el-button @click="handleBatchStatusUpdate" :icon="Edit" type="warning" size="small" :disabled="selectedRows.length === 0">
        批量修改状态
      </el-button>
      <el-button @click="handlePDFPreview" :icon="View" size="small">
        PDF预览
      </el-button>
      <el-button @click="handleBatchProcess" :icon="Setting" size="small">
        批量处理
      </el-button>
    </template>

    <!-- 表单字段 -->
    <template #form="{ formData }">
<!--      <el-form-item label="通知书编号" prop="notice_number">-->
<!--        <el-input v-model="formData.notice_number" placeholder="请输入通知书编号" />-->
<!--      </el-form-item>-->
      <el-form-item label="申请编号" prop="application_number">
        <el-input v-model="formData.application_number" placeholder="请输入申请编号" />
      </el-form-item>
      <el-form-item label="通知书类型" prop="notice_type">
        <el-select v-model="formData.notice_type" placeholder="请选择通知书类型" class="wide-select">
          <el-option 
            v-for="option in generateNoticeTypeOptions()" 
            :key="option.value"
            :label="option.label" 
            :value="option.value" 
          />
        </el-select>
      </el-form-item>
      <el-form-item label="发明名称" prop="invention_title">
        <el-input v-model="formData.invention_title" placeholder="请输入发明名称" />
      </el-form-item>
      <el-form-item label="发文日期" prop="issue_date">
        <el-date-picker
          v-model="formData.issue_date"
          type="date"
          placeholder="请选择发文日期"
          value-format="YYYY-MM-DD"
        />
      </el-form-item>
      <el-form-item label="申请日期" prop="application_date">
        <el-date-picker
          v-model="formData.application_date"
          type="date"
          placeholder="请选择申请日期"
          value-format="YYYY-MM-DD"
        />
      </el-form-item>
      <el-form-item label="状态" prop="status">
        <el-radio-group v-model="formData.status">
          <el-radio label="未处理">未处理</el-radio>
          <el-radio label="处理中">处理中</el-radio>
          <el-radio label="已完成">已完成</el-radio>
          <el-radio label="已过期">已过期</el-radio>
          <el-radio label="已驳回">已驳回</el-radio>
        </el-radio-group>
      </el-form-item>
    </template>
  </ListPageTemplate>

  <!-- 字段设置对话框 -->
  <el-dialog
    v-model="columnSettingsVisible"
    title="字段设置"
    width="600px"
    :show-close="true"
  >
    <div class="column-settings">
      <div class="column-settings-header">
        <el-button @click="selectAllColumns" size="small">全选</el-button>
        <el-button @click="deselectAllColumns" size="small">取消全选</el-button>
        <el-button @click="resetColumns" size="small">重置</el-button>
      </div>
      
      <el-divider />
      
      <div class="column-list">
        <draggable
          v-model="columnSettings"
          item-key="prop"
          handle=".drag-handle"
          @end="handleColumnSort"
        >
          <template #item="{ element }">
            <div class="column-item">
              <div class="drag-handle">
                <el-icon><Rank /></el-icon>
              </div>
              <el-checkbox
                v-model="element.visible"
                :disabled="element.fixed"
                @change="updateVisibleColumns"
              >
                {{ element.label }}
              </el-checkbox>
              <div class="column-actions">
                <el-input-number
                  v-if="element.hasWidth"
                  v-model="element.width"
                  :min="80"
                  :max="500"
                  size="small"
                  @change="updateVisibleColumns"
                />
              </div>
            </div>
          </template>
        </draggable>
      </div>
    </div>
    
    <template #footer>
      <el-button @click="columnSettingsVisible = false">取消</el-button>
      <el-button type="primary" @click="saveColumnSettings">保存</el-button>
    </template>
  </el-dialog>

  <!-- 批量状态修改对话框 -->
  <el-dialog
    v-model="batchStatusVisible"
    title="批量修改状态"
    width="500px"
    :show-close="true"
  >
    <div class="batch-status-form">
      <el-form :model="batchStatusForm" label-width="100px">
        <el-form-item label="选中数量">
          <span>{{ selectedRows.length }} 条记录</span>
        </el-form-item>
        <el-form-item label="新状态" required>
          <el-select v-model="batchStatusForm.status" placeholder="请选择新状态">
            <el-option label="未处理" value="未处理" />
            <el-option label="处理中" value="处理中" />
            <el-option label="已完成" value="已完成" />
            <el-option label="已过期" value="已过期" />
            <el-option label="已驳回" value="已驳回" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input
            v-model="batchStatusForm.remark"
            type="textarea"
            :rows="3"
            placeholder="请输入修改备注（可选）"
          />
        </el-form-item>
      </el-form>
    </div>
    
    <template #footer>
      <el-button @click="batchStatusVisible = false">取消</el-button>
      <el-button type="primary" @click="confirmBatchStatusUpdate" :loading="batchStatusLoading">
        确认修改
      </el-button>
    </template>
  </el-dialog>

  <!-- PDF预览对话框 -->
  <NoticePreview 
    v-model:visible="previewVisible" 
    :preview-data="previewData" 
    @closed="handlePreviewClosed"
  />
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { 
  Document, 
  Calendar, 
  Warning, 
  Check, 
  View, 
  Edit, 
  Delete, 
  Download, 
  Setting,
  Plus,
  Refresh,
  Rank,
  Picture,
  Folder,
  FullScreen,
  Loading
} from '@element-plus/icons-vue'
import { ListPageTemplate, StatCard, NoticePreview } from '@/components'
import { useNoticePreview } from '@/composables/useNoticePreview'
import { useTable } from '@/composables/useTable'
import { useCRUD } from '@/composables/useCRUD'
import { noticeApi } from '@/services/api'
import { formatDate } from '@/utils/common'
import draggable from 'vuedraggable'

const router = useRouter()

// 使用预览组合式函数
const { 
  visible: previewVisible, 
  previewData, 
  openPreview, 
  closePreview,
  handleDialogClose: handlePreviewClosed
} = useNoticePreview()

// 使用组合式函数
const { 
  tableData: notices, 
  loading, 
  pagination, 
  searchForm: searchParams, 
  loadData, 
  onSearch: search,
  refresh: handleRefresh 
} = useTable({
  apiService: noticeApi
})

const { 
  selectedRows, 
  handleEdit, 
  handleDelete, 
  handleBatchDelete: batchDelete 
} = useCRUD(noticeApi, loadData)

// 统计数据
const stats = ref({
  total: 0,
  today: 0,
  expired: 0,
  processed: 0
})

// 处理进度百分比
const processedPercentage = computed(() => {
  if (stats.value.total === 0) return 0
  return Math.round((stats.value.processed / stats.value.total) * 100)
})

// PDF预览相关
const pdfDialogVisible = ref(false)
const selectedPDF = ref(null)
const pdfCarouselHeight = ref('600px')
const currentFile = ref(null)

// 计算属性：文件分类
const imageFiles = computed(() => {
  if (!selectedPDF.value || !selectedPDF.value.files) return []
  return selectedPDF.value.files.filter(file => isImageFile(file))
})

const pdfFiles = computed(() => {
  if (!selectedPDF.value || !selectedPDF.value.files) return []
  return selectedPDF.value.files.filter(file => isPdfFile(file))
})

const otherFiles = computed(() => {
  if (!selectedPDF.value || !selectedPDF.value.files) return []
  return selectedPDF.value.files.filter(file => !isImageFile(file) && !isPdfFile(file))
})

// 获取预览状态类型
const getPreviewStatusType = (status) => {
  const statusMap = {
    '待处理': 'info',
    '处理中': 'warning',
    '已完成': 'success',
    '已驳回': 'danger',
    '已过期': 'warning'
  }
  return statusMap[status] || 'info'
}

// 字段设置相关
const columnSettingsVisible = ref(false)
const columnSettings = ref([
  // { prop: 'notice_number', label: '通知书编号', visible: true, fixed: true, width: 150, hasWidth: true },
  { prop: 'application_number', label: '申请编号', visible: true, fixed: false, width: 150, hasWidth: true },
  { prop: 'notice_type', label: '通知书类型', visible: true, fixed: false, width: 180, hasWidth: true },
  { prop: 'invention_title', label: '发明名称', visible: true, fixed: false, minWidth: 200, hasWidth: false },
  { prop: 'issue_date', label: '发文日期', visible: true, fixed: false, width: 120, hasWidth: true },
  { prop: 'application_date', label: '申请日期', visible: true, fixed: false, width: 120, hasWidth: true },
  { prop: 'reminder_date', label: '提醒日期', visible: true, fixed: false, width: 150, hasWidth: true },
  { prop: 'reminder_type', label: '提醒类型', visible: true, fixed: false, width: 120, hasWidth: true },
  { prop: 'next_fee_due_days', label: '距离缴费日天数', visible: true, fixed: false, width: 150, hasWidth: true },
  { prop: 'status', label: '状态', visible: true, fixed: false, width: 100, hasWidth: true },
  { prop: 'created_at', label: '创建时间', visible: false, fixed: false, width: 150, hasWidth: true },
  { prop: 'updated_at', label: '更新时间', visible: false, fixed: false, width: 150, hasWidth: true },
  { prop: 'tongzhisid', label: '通知书ID', visible: false, fixed: false, width: 120, hasWidth: true },
])

// 批量状态修改相关
const batchStatusVisible = ref(false)
const batchStatusLoading = ref(false)
const batchStatusForm = ref({
  status: '',
  remark: ''
})

// 计算可见列
const visibleColumns = computed(() => {
  const columns = columnSettings.value
    .filter(col => col.visible)
    .map(col => {
      const column = {
        prop: col.prop,
        label: col.label,
        showOverflowTooltip: true
      }
      
      if (col.fixed) {
        column.fixed = 'left'
      }
      
      if (col.hasWidth && col.width) {
        column.width = col.width
      } else if (col.minWidth) {
        column.minWidth = col.minWidth
      }
      
      // 特殊列处理
      if (col.prop === 'notice_type') {
        column.type = 'tag'
        column.tagType = 'info'
      } else if (col.prop === 'issue_date' || col.prop === 'application_date' || col.prop === 'reminder_date') {
        column.type = 'date'
        column.formatter = (value) => formatDate(value)
      } else if (col.prop === 'reminder_type') {
        column.formatter = (value) => {
          if (!value) return '-'
          return value === '缴费' ? '缴费' : '答复'
        }
        column.cellClass = (row) => {
          if (row.reminder_type === '缴费') {
            return 'text-primary'
          } else if (row.reminder_type === '答复') {
            return 'text-warning'
          }
          return ''
        }
      } else if (col.prop === 'next_fee_due_days') {
        column.formatter = (value) => {
          if (value === null || value === undefined || value === 0) {
            return '-'
          }
          return `${value}天`
        }
        column.cellClass = (row) => {
          if (row.next_fee_due_days <= 30 && row.next_fee_due_days > 0) {
            return 'text-warning'
          } else if (row.next_fee_due_days <= 0) {
            return 'text-danger'
          }
          return 'text-success'
        }
      } else if (col.prop === 'status') {
        column.type = 'tag'
        column.tagType = (value) => getStatusTagType(value)
      } else if (col.prop === 'created_at' || col.prop === 'updated_at') {
        column.type = 'date'
        column.formatter = (value) => formatDate(value)
      }
      
      return column
    })
  
  // 添加操作列
  columns.push({
    label: '操作',
    type: 'actions',
    width: 200,
    fixed: 'right',
    actions: [
      {
        key: 'view',
        label: '查看',
        type: 'primary',
        size: 'small',
        icon: View
      },
      {
        key: 'preview',
        label: '预览',
        type: 'success',
        size: 'small',
        icon: Document
      },
      {
        key: 'status',
        label: '状态',
        type: 'warning',
        size: 'small',
        icon: Edit
      }
    ]
  })
  
  return columns
})

// 通知书类型映射表
const NOTICE_TYPE_MAP = {
  '200101': '专利申请受理通知书',
  '200021': '费用减缴审批通知书',
  '200602': '办理登记手续通知书',
  '200028': '手续合格通知书',
  '200701': '缴费通知书',
  '210401': '第一次审查意见通知书',
  '400002': '实用新型专利证书',
  '210304': '发明专利申请初步审查合格通知书',
  '220302': '第N次补正通知书',
  '220301': '第N次审查意见通知书',
  '210308': '发明专利申请公布及进入实质审查通知书',
  '210403': '第N次审查意见通知书',
  '200103': '缴纳申请费通知书',
  '210305': '发明专利申请公布通知书',
  '200020': '审查业务专用函',
  '200023': '视为未提出通知书',
  '200022': '视为撤回通知书',
  '200702': '专利权终止通知书',
  '210407': '驳回决定',
  '200305': '驳回决定',
  '230301': '第N次补正通知书',
  '210302': '补正通知书',
  '400003': '外观设计专利证书',
  '200601': '视为放弃取得专利权通知书',
  '200026': '恢复权利请求审批通知书',
  '230302': '第N次审查意见通知书',
  '210307': '发明专利申请进入实质审查阶段通知书',
  '200029': '办理手续补正通知书',
  '400001': '发明专利证书',
  '200027': '退款审批通知书',
  '200301': '重新确定申请日通知书',
  '200032': '办理恢复权利手续补正通知书',
  '200905': '复审请求受理通知书',
  '200025': '修改更正通知书',
  '200912': '复审决定书（首页）',
  '200024': '延长期限审批通知书',
  '200031': '补缴费用通知书',
  '210306': '实审请求期限届满前通知书',
  '200047': '专利申请停止优先审查通知书',
  '200102': '文件不受理通知书',
  '200913': '复审案件结案通知书'
}

// 生成通知书类型选项
const generateNoticeTypeOptions = () => {
  return Object.entries(NOTICE_TYPE_MAP).map(([code, name]) => ({
    label: `${name} (${code})`,
    value: name
  }))
}

// 根据通知书类型名称获取编码
const getNoticeTypeCode = (noticeTypeName) => {
  return Object.keys(NOTICE_TYPE_MAP).find(code => NOTICE_TYPE_MAP[code] === noticeTypeName) || ''
}

// 根据编码获取通知书类型名称
const getNoticeTypeName = (code) => {
  return NOTICE_TYPE_MAP[code] || ''
}

// 通知书类型相关工具函数（供组件内使用）
const noticeTypeUtils = {
  NOTICE_TYPE_MAP,
  generateNoticeTypeOptions,
  getNoticeTypeCode,
  getNoticeTypeName
}

// 搜索筛选器配置
const searchFilters = [
  {
    key: 'notice_type',
    label: '通知书类型',
    type: 'select',
    options: generateNoticeTypeOptions()
  },
  {
    key: 'status',
    label: '状态',
    type: 'select',
    options: [
      { label: '未处理', value: '未处理' },
      { label: '处理中', value: '处理中' },
      { label: '已完成', value: '已完成' },
      { label: '已过期', value: '已过期' },
      { label: '已驳回', value: '已驳回' }
    ]
  },
  {
    key: 'application_number',
    label: '申请编号',
    type: 'input'
  },
  {
    key: 'invention_title',
    label: '发明名称',
    type: 'input'
  },
  {
    key: 'issue_date',
    label: '发文日期',
    type: 'daterange'
  },
  {
    key: 'application_date',
    label: '申请日期',
    type: 'daterange'
  }
  // reminder_date、reminder_type、next_fee_due_days已隐藏
]

// 操作配置
const actions = [
  {
    key: 'refresh',
    label: '刷新',
    type: 'primary',
    icon: Refresh
  },
  {
    key: 'export',
    label: '导出',
    type: 'success',
    icon: Download
  },
  {
    key: 'batchDelete',
    label: '批量删除',
    type: 'danger',
    icon: Delete
  }
]

// 获取状态标签类型
const getStatusTagType = (status) => {
  const statusMap = {
    '未处理': 'info',
    '处理中': 'warning',
    '已完成': 'success',
    '已过期': 'danger',
    '已驳回': 'danger'
  }
  return statusMap[status] || 'info'
}

// 操作处理
const handleAction = (action) => {
  switch (action.key) {
    case 'refresh':
      handleRefresh()
      break
    case 'export':
      handleExport()
      break
    case 'batchDelete':
      handleBatchDelete()
      break
  }
}

// 字段设置
const handleColumnSettings = () => {
  columnSettingsVisible.value = true
}

const selectAllColumns = () => {
  columnSettings.value.forEach(col => {
    if (!col.fixed) {
      col.visible = true
    }
  })
  updateVisibleColumns()
}

const deselectAllColumns = () => {
  columnSettings.value.forEach(col => {
    if (!col.fixed) {
      col.visible = false
    }
  })
  updateVisibleColumns()
}

const resetColumns = () => {
  // 重置为默认设置
  columnSettings.value = [
    { prop: 'application_number', label: '申请编号', visible: true, fixed: false, width: 150, hasWidth: true },
    { prop: 'notice_type', label: '通知书类型', visible: true, fixed: false, width: 180, hasWidth: true },
    { prop: 'invention_title', label: '发明名称', visible: true, fixed: false, minWidth: 200, hasWidth: false },
    { prop: 'issue_date', label: '发文日期', visible: true, fixed: false, width: 120, hasWidth: true },
    { prop: 'reply_date', label: '答复日期', visible: true, fixed: false, width: 120, hasWidth: true },
    { prop: 'fee_reminder_date', label: '费用提醒时间', visible: true, fixed: false, width: 150, hasWidth: true },
    { prop: 'status', label: '状态', visible: true, fixed: false, width: 100, hasWidth: true },
    { prop: 'created_at', label: '创建时间', visible: false, fixed: false, width: 150, hasWidth: true },
    { prop: 'updated_at', label: '更新时间', visible: false, fixed: false, width: 150, hasWidth: true },
    { prop: 'tongzhisid', label: '通知书ID', visible: false, fixed: false, width: 120, hasWidth: true },
  ]
  updateVisibleColumns()
}

const updateVisibleColumns = () => {
  // 触发重新计算
  columnSettings.value = [...columnSettings.value]
}

const handleColumnSort = () => {
  updateVisibleColumns()
}

const saveColumnSettings = () => {
  localStorage.setItem('notice_column_settings', JSON.stringify(columnSettings.value))
  columnSettingsVisible.value = false
  ElMessage.success('字段设置已保存')
}

// 批量状态修改
const handleBatchStatusUpdate = () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请选择要修改状态的通知书')
    return
  }
  
  batchStatusForm.value = {
    status: '',
    remark: ''
  }
  batchStatusVisible.value = true
}

const confirmBatchStatusUpdate = async () => {
  if (!batchStatusForm.value.status) {
    ElMessage.warning('请选择新状态')
    return
  }
  
  batchStatusLoading.value = true
  try {
    const ids = selectedRows.value.map(row => row.id)
    await noticeApi.batchUpdateStatus({
      ids,
      status: batchStatusForm.value.status,
      remark: batchStatusForm.value.remark
    })
    
    ElMessage.success('批量修改状态成功')
    batchStatusVisible.value = false
    loadData()
    loadStats()
  } catch (error) {
    ElMessage.error('批量修改状态失败')
  } finally {
    batchStatusLoading.value = false
  }
}

// 选择变化处理
const handleSelectionChange = (selection) => {
  selectedRows.value = selection
}

// 加载统计数据
const loadStats = async () => {
  try {
    const response = await noticeApi.getStats()
    if (response.success) {
      stats.value = response.data
    }
  } catch (error) {
    // 加载统计数据失败，忽略错误
  }
}

// 查看详情
const handleViewDetail = (row) => {
  router.push(`/notices/${row.id}`)
    .then(() => {
      // 路由跳转成功
    })
    .catch(error => {
      // 路由跳转失败，忽略错误
    })
}

// 自定义操作
const handleCustomAction = (action, row) => {
  switch (action) {
    case 'preview-pdf':
      handlePDFPreview(row)
      break
  }
}

// 处理表格操作
const handleActionClick = (row, action) => {
  switch (action.key) {
    case 'view':
      handleViewDetail(row)
      break
    case 'preview':
      handlePDFPreview(row)
      break
    case 'status':
      handleUpdateStatus(row)
      break
    default:
      // 未知操作
  }
}

// 修改状态
const handleUpdateStatus = (row) => {
  const statusOptions = [
    { label: '未处理', value: '未处理' },
    { label: '处理中', value: '处理中' },
    { label: '已完成', value: '已完成' },
    { label: '已过期', value: '已过期' },
    { label: '已驳回', value: '已驳回' }
  ]
  
  const radioOptions = statusOptions.map(option => 
    `<label style="display: block; margin: 8px 0;">
      <input type="radio" name="status" value="${option.value}" ${row.status === option.value ? 'checked' : ''}> 
      ${option.label}
    </label>`
  ).join('')
  
  try {
    ElMessageBox.confirm(
      `<div style="margin: 16px 0;">
        <p style="margin-bottom: 12px;">当前状态：<strong>${row.status || '未设置'}</strong></p>
        <p style="margin-bottom: 12px;">选择新状态：</p>
        ${radioOptions}
      </div>`,
      '修改通知书状态',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
        dangerouslyUseHTMLString: true,
        beforeClose: (action, instance, done) => {
          if (action === 'confirm') {
            const checkedRadio = instance.$el.querySelector('input[name="status"]:checked')
            if (checkedRadio) {
              instance.confirmButtonText = '修改中...'
              instance.confirmButtonLoading = true
              
              const newStatus = checkedRadio.value
              if (newStatus !== row.status) {
                noticeApi.updateStatus({
                  id: row.id,
                  status: newStatus
                }).then(() => {
                  ElMessage.success('状态修改成功')
                  handleRefresh()
                  done()
                }).catch(error => {
                  ElMessage.error('修改状态失败')
                  instance.confirmButtonLoading = false
                  instance.confirmButtonText = '确定'
                })
              } else {
                ElMessage.info('状态未发生变化')
                done()
              }
            } else {
              ElMessage.warning('请选择状态')
              return false
            }
          } else {
            done()
          }
        }
      }
    )
  } catch (error) {
    if (error !== 'cancel') {
      // 操作失败，忽略错误
    }
  }
}

// PDF预览
const handlePDFPreview = (row) => {
  openPreview(row)
}

// 获取通知书预览数据
const fetchNoticePreview = async (noticeId, noticeData) => {
  try {
    const response = await noticeApi.getNoticePreview(noticeId)
    if (response.data && response.data.pdfFiles && response.data.pdfFiles.length > 0) {
      selectedPDF.value = {
        noticeTitle: noticeData?.notice_type || '通知书预览',
        noticeType: noticeData?.notice_type || '',
        issueDate: formatDate(noticeData?.issue_date),
        status: noticeData?.status || '待处理',
        files: response.data.pdfFiles.map(file => ({
          name: file.name,
          url: `/api/notice/file/?path=${encodeURIComponent(file.path)}`,
          size: file.size || 0,
          type: file.type || ''
        }))
      }
      // 默认选择第一个文件
      if (selectedPDF.value.files.length > 0) {
        currentFile.value = selectedPDF.value.files[0]
      }
      pdfDialogVisible.value = true
    } else {
      ElMessage.warning('该通知书暂无附件文件')
    }
  } catch (error) {
    ElMessage.error('获取通知书预览失败')
  }
}

// 批量处理
const handleBatchProcess = () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请选择要处理的通知书')
    return
  }
  
  ElMessageBox.confirm('确定要批量处理选中的通知书吗？', '确认操作', {
    confirmButtonText: '确定',
    cancelButtonText: '取消',
    type: 'warning'
  }).then(async () => {
    try {
      const ids = selectedRows.value.map(row => row.id)
      await noticeApi.batchProcess({ ids })
      ElMessage.success('批量处理成功')
      loadData()
      loadStats()
    } catch (error) {
      ElMessage.error('批量处理失败')
    }
  })
}

// 批量删除
const handleBatchDelete = () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请选择要删除的通知书')
    return
  }
  
  batchDelete(selectedRows.value.map(row => row.id))
}

// 导出
const handleExport = () => {
  // 实现导出逻辑
  ElMessage.info('导出功能开发中...')
}

// 文件预览相关方法
const isImageFile = (file) => {
  const imageExtensions = ['.jpg', '.jpeg', '.png', '.gif', '.bmp', '.webp', '.svg', '.tif', '.tiff'];
  return imageExtensions.some(ext => file.name.toLowerCase().endsWith(ext));
};

const isPdfFile = (file) => {
  return file.name.toLowerCase().endsWith('.pdf');
};

const formatFileSize = (bytes) => {
  if (bytes === 0) return '0 Bytes';
  const k = 1024;
  const sizes = ['Bytes', 'KB', 'MB', 'GB', 'TB'];
  const i = Math.floor(Math.log(bytes) / Math.log(k));
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i];
};

const selectFile = (file) => {
  currentFile.value = file;
};

const downloadFile = (file) => {
  // 创建下载链接
  const link = document.createElement('a');
  link.href = file.url + '&disposition=attachment';
  link.download = file.name;
  document.body.appendChild(link);
  link.click();
  document.body.removeChild(link);
};

const downloadAllFiles = () => {
  if (selectedPDF.value && selectedPDF.value.files) {
    selectedPDF.value.files.forEach((file, index) => {
      setTimeout(() => {
        downloadFile(file);
      }, index * 100); // 添加延迟，避免浏览器阻止多个下载
    });
  }
};

const refreshPreview = () => {
  if (currentFile.value && currentFile.value.url) {
    // 添加时间戳来强制刷新
    const refreshUrl = currentFile.value.url + (currentFile.value.url.includes('?') ? '&' : '?') + 't=' + new Date().getTime();
    currentFile.value.url = refreshUrl;
    
    // 重新加载当前文件的iframe内容
    const iframe = document.querySelector('.pdf-frame');
    if (iframe) {
      iframe.src = iframe.src;
    }
  }
};

const fullscreenPreview = () => {
  if (currentFile.value) {
    // 在新窗口中打开文件进行全屏预览
    window.open(currentFile.value.url, '_blank', 'fullscreen=yes');
  }
};

const handleImageLoad = () => {
  // 图片加载成功
};

const handleImageError = (e) => {
  ElMessage.error('图片加载失败');
};

// 监听预览对话框关闭事件
const handlePreviewDialogClose = () => {
  // 清理预览状态
  selectedPDF.value = null;
  currentFile.value = null;
};

// 初始化
onMounted(() => {
  loadStats()
  
  // 从本地存储加载字段设置
  const savedSettings = localStorage.getItem('notice_column_settings')
  if (savedSettings) {
    try {
      columnSettings.value = JSON.parse(savedSettings)
    } catch (error) {
      // 解析字段设置失败，忽略错误
    }
  }
})
</script>

<style scoped>
/* 页面特定样式 */
.wide-select {
  width: 400px !important;
  min-width: 400px !important;
}

.wide-select .el-select {
  width: 100% !important;
}

/* 优化下拉选项显示 */
:deep(.el-select-dropdown) {
  min-width: 400px !important;
}

:deep(.el-select-dropdown .el-select-dropdown__item) {
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
  padding: 0 20px;
  line-height: 34px;
  min-height: 34px;
}

/* 优化搜索区域样式 */
:deep(.macos-search-section) {
  background: #f8f9fa;
  border-radius: 8px;
}

:deep(.macos-search-section .el-form-item) {
  margin-bottom: 16px;
}

:deep(.macos-search-section .el-form-item__label) {
  font-weight: 500;
  color: #333;
}

:deep(.macos-search-actions) {
  display: flex;
  align-items: center;
  gap: 8px;
}

.pdf-preview-container {
  height: 600px;
}

.pdf-item {
  text-align: center;
  padding: 20px;
}

.pdf-item h3 {
  margin-bottom: 16px;
  color: #333;
}

.no-files {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 400px;
}

/* 字段设置样式 */
.column-settings {
  max-height: 500px;
}

.column-settings-header {
  display: flex;
  gap: 8px;
  margin-bottom: 16px;
}

.column-list {
  max-height: 400px;
  overflow-y: auto;
}

.column-item {
  display: flex;
  align-items: center;
  padding: 8px 12px;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  margin-bottom: 8px;
  background: #f8f9fa;
}

.column-item:hover {
  background: #e9ecef;
}

.drag-handle {
  cursor: move;
  margin-right: 8px;
  color: #909399;
}

.column-item .el-checkbox {
  flex: 1;
  margin-right: 8px;
}

.column-actions {
  display: flex;
  align-items: center;
  gap: 8px;
}

/* 批量状态修改样式 */
.batch-status-form {
  padding: 16px 0;
}

/* PDF预览对话框样式 */
.preview-dialog {
  border-radius: 12px;
  overflow: hidden;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(10px);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
}

.preview-container {
  display: flex;
  flex-direction: column;
  height: 70vh;
  min-height: 600px;
  max-height: 80vh;
  padding: 20px;
}

.preview-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding-bottom: 15px;
  margin-bottom: 15px;
  border-bottom: 1px solid #eee;
}

.header-left {
  flex: 1;
}

.notice-info {
  margin-bottom: 8px;
}

.notice-title {
  font-size: 20px;
  font-weight: bold;
  color: #333;
  margin-bottom: 5px;
}

.notice-meta {
  font-size: 14px;
  color: #666;
  display: flex;
  align-items: center;
  gap: 15px;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 5px;
}

.status-tag {
  font-size: 12px;
  font-weight: 500;
  border-radius: 8px;
  padding: 4px 8px;
}

.header-actions {
  display: flex;
  gap: 10px;
}

.preview-body {
  display: flex;
  flex: 1;
  gap: 20px;
  overflow: hidden;
}

.preview-sidebar {
  width: 280px;
  background: rgba(248, 249, 250, 0.8);
  border-radius: 8px;
  border: 1px solid rgba(0, 0, 0, 0.05);
  padding: 16px;
  overflow-y: auto;
  flex-shrink: 0;
  backdrop-filter: blur(5px);
}

.sidebar-header {
  margin-bottom: 16px;
}

.sidebar-header h3 {
  font-size: 16px;
  font-weight: 600;
  color: #333;
  margin-bottom: 8px;
}

.file-summary {
  display: flex;
  gap: 12px;
  font-size: 12px;
  color: #666;
}

.summary-item {
  display: flex;
  align-items: center;
  gap: 4px;
  padding: 4px 8px;
  background: rgba(255, 255, 255, 0.5);
  border-radius: 4px;
}

.file-list {
  max-height: calc(70vh - 120px);
  overflow-y: auto;
}

.file-section {
  margin-bottom: 16px;
}

.section-title {
  font-size: 13px;
  font-weight: 600;
  color: #333;
  margin-bottom: 8px;
  display: flex;
  align-items: center;
  gap: 6px;
}

.file-items {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.file-item {
  display: flex;
  align-items: center;
  padding: 8px 10px;
  border: 1px solid transparent;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s ease;
  background: rgba(255, 255, 255, 0.6);
}

.file-item:hover {
  background: rgba(255, 255, 255, 0.8);
  border-color: #409eff;
  transform: translateY(-1px);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.file-item.active {
  border-color: #409eff;
  background: rgba(64, 158, 255, 0.1);
  box-shadow: 0 2px 8px rgba(64, 158, 255, 0.2);
}

.file-icon {
  font-size: 16px;
  margin-right: 8px;
  flex-shrink: 0;
}

.image-icon {
  color: #409eff;
}

.pdf-icon {
  color: #67c23a;
}

.other-icon {
  color: #909399;
}

.file-info {
  flex: 1;
  min-width: 0;
}

.filename {
  font-size: 12px;
  font-weight: 500;
  color: #333;
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-size {
  font-size: 11px;
  color: #909399;
  margin-top: 2px;
}

.empty-files {
  display: flex;
  align-items: center;
  justify-content: center;
  height: 200px;
  color: #909399;
}

.preview-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: rgba(255, 255, 255, 0.9);
  border-radius: 8px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  overflow: hidden;
  backdrop-filter: blur(5px);
}

.current-file-preview {
  display: flex;
  flex-direction: column;
  height: 100%;
  padding: 16px;
}

.preview-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
  padding-bottom: 12px;
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
}

.toolbar-left {
  display: flex;
  flex-direction: column;
  gap: 4px;
  flex: 1;
  min-width: 0;
}

.current-filename {
  font-size: 14px;
  font-weight: 600;
  color: #333;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.toolbar-right {
  display: flex;
  gap: 8px;
}

.preview-area {
  flex: 1;
  display: flex;
  justify-content: center;
  align-items: center;
  background: rgba(240, 242, 245, 0.5);
  border-radius: 8px;
  overflow: hidden;
  min-height: 400px;
}

.image-preview {
  width: 100%;
  height: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 20px;
}

.preview-image {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
  border-radius: 4px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.pdf-preview {
  width: 100%;
  height: 100%;
  display: flex;
  justify-content: center;
  align-items: center;
  padding: 10px;
}

.pdf-frame {
  width: 100%;
  height: 100%;
  border: none;
  border-radius: 4px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.unsupported-preview,
.empty-preview {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  text-align: center;
  padding: 40px;
}

.unsupported-content,
.empty-content {
  max-width: 300px;
}

.unsupported-icon,
.empty-icon {
  font-size: 48px;
  color: #909399;
  margin-bottom: 16px;
}

.unsupported-content h3,
.empty-content h3 {
  font-size: 16px;
  color: #333;
  margin-bottom: 8px;
  font-weight: 600;
}

.unsupported-content p,
.empty-content p {
  font-size: 14px;
  color: #666;
  margin-bottom: 16px;
}

.preview-loading {
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
  height: 300px;
  color: #666;
}

.loading-icon {
  font-size: 32px;
  color: #409eff;
  margin-bottom: 12px;
}

.preview-loading p {
  font-size: 14px;
  color: #666;
}

/* 响应式设计 */
@media (max-width: 1024px) {
  .preview-container {
    height: 60vh;
    min-height: 500px;
  }
  
  .preview-sidebar {
    width: 240px;
  }
  
  .preview-body {
    gap: 16px;
  }
}

@media (max-width: 768px) {
  .preview-container {
    height: 70vh;
    min-height: 400px;
    padding: 16px;
  }
  
  .preview-body {
    flex-direction: column;
    gap: 16px;
  }
  
  .preview-sidebar {
    width: 100%;
    height: 200px;
    order: 2;
  }
  
  .preview-content {
    order: 1;
    min-height: 300px;
  }
  
  .notice-meta {
    flex-direction: column;
    align-items: flex-start;
    gap: 8px;
  }
  
  .header-actions {
    flex-direction: column;
    gap: 8px;
  }
}

@media (max-width: 480px) {
  .preview-container {
    padding: 12px;
  }
  
  .preview-header {
    flex-direction: column;
    align-items: flex-start;
    gap: 12px;
  }
  
  .header-actions {
    flex-direction: row;
    width: 100%;
    justify-content: space-between;
  }
  
  .notice-title {
    font-size: 16px;
  }
  
  .toolbar-right {
    flex-direction: column;
    gap: 4px;
  }
  
  .file-summary {
    flex-direction: column;
    gap: 4px;
  }
}
</style> 