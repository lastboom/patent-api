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
          <el-option label="第一次审查意见通知书" value="第一次审查意见通知书" />
          <el-option label="第二次审查意见通知书" value="第二次审查意见通知书" />
          <el-option label="第三次审查意见通知书" value="第三次审查意见通知书" />
          <el-option label="第N次审查意见通知书" value="第N次审查意见通知书" />
          <el-option label="补正通知书" value="补正通知书" />
          <el-option label="审查意见通知书" value="审查意见通知书" />
          <el-option label="授权通知书" value="授权通知书" />
          <el-option label="驳回决定" value="驳回决定" />
          <el-option label="视为撤回通知书" value="视为撤回通知书" />
          <el-option label="终止审查通知书" value="终止审查通知书" />
          <el-option label="缴费通知书" value="缴费通知书" />
          <el-option label="年费缴费通知书" value="年费缴费通知书" />
          <el-option label="登记费缴费通知书" value="登记费缴费通知书" />
          <el-option label="滞纳金缴费通知书" value="滞纳金缴费通知书" />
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
      <el-form-item label="答复日期" prop="reply_date">
        <el-date-picker
          v-model="formData.reply_date"
          type="date"
          placeholder="请选择答复日期"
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
  <el-dialog
    v-model="pdfDialogVisible"
    title="PDF预览"
    width="80%"
    :show-close="true"
  >
    <div v-if="selectedPDF" class="pdf-preview-container">
      <el-carousel
        :height="pdfCarouselHeight"
        indicator-position="outside"
        arrow="always"
        v-if="selectedPDF.files && selectedPDF.files.length > 0"
      >
        <el-carousel-item v-for="(file, index) in selectedPDF.files" :key="index">
          <div class="pdf-item">
            <h3>{{ file.name }}</h3>
            <iframe
              :src="file.url"
              width="100%"
              :height="pdfCarouselHeight"
              frameborder="0"
            />
          </div>
        </el-carousel-item>
      </el-carousel>
      <div v-else class="no-files">
        <el-empty description="暂无PDF文件" />
      </div>
    </div>
  </el-dialog>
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
  Rank
} from '@element-plus/icons-vue'
import { ListPageTemplate, StatCard } from '@/components'
import { useTable } from '@/composables/useTable'
import { useCRUD } from '@/composables/useCRUD'
import { noticeApi } from '@/services/api'
import { formatDate } from '@/utils/common'
import draggable from 'vuedraggable'

const router = useRouter()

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

// 字段设置相关
const columnSettingsVisible = ref(false)
const columnSettings = ref([
  // { prop: 'notice_number', label: '通知书编号', visible: true, fixed: true, width: 150, hasWidth: true },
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
      } else if (col.prop === 'issue_date' || col.prop === 'reply_date' || col.prop === 'fee_reminder_date') {
        column.type = 'date'
        column.formatter = (value) => formatDate(value)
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

// 搜索筛选器配置
const searchFilters = [
  {
    key: 'notice_number',
    label: '通知书编号',
    type: 'input',
    placeholder: '请输入通知书编号'
  },
  {
    key: 'application_number',
    label: '申请编号',
    type: 'input',
    placeholder: '请输入申请编号'
  },
  {
    key: 'notice_type',
    label: '通知书类型',
    type: 'select',
    placeholder: '请选择通知书类型',
    class: 'wide-select',
    options: [
      { label: '第一次审查意见通知书', value: '第一次审查意见通知书' },
      { label: '第二次审查意见通知书', value: '第二次审查意见通知书' },
      { label: '第三次审查意见通知书', value: '第三次审查意见通知书' },
      { label: '第N次审查意见通知书', value: '第N次审查意见通知书' },
      { label: '补正通知书', value: '补正通知书' },
      { label: '审查意见通知书', value: '审查意见通知书' },
      { label: '授权通知书', value: '授权通知书' },
      { label: '驳回决定', value: '驳回决定' },
      { label: '视为撤回通知书', value: '视为撤回通知书' },
      { label: '终止审查通知书', value: '终止审查通知书' },
      { label: '缴费通知书', value: '缴费通知书' },
      { label: '年费缴费通知书', value: '年费缴费通知书' },
      { label: '登记费缴费通知书', value: '登记费缴费通知书' },
      { label: '滞纳金缴费通知书', value: '滞纳金缴费通知书' }
    ]
  },
  {
    key: 'status',
    label: '状态',
    type: 'select',
    placeholder: '请选择状态',
    class: 'wide-select',
    options: [
      { label: '未处理', value: '未处理' },
      { label: '处理中', value: '处理中' },
      { label: '已完成', value: '已完成' },
      { label: '已过期', value: '已过期' },
      { label: '已驳回', value: '已驳回' }
    ]
  },
  {
    key: 'issue_date',
    label: '发文日期',
    type: 'daterange',
    placeholder: '请选择发文日期范围'
  },
  {
    key: 'invention_title',
    label: '发明名称',
    type: 'input',
    placeholder: '请输入发明名称',
    advanced: true
  }
]

// 操作按钮配置
const actions = [
  {
    label: '批量删除',
    type: 'danger',
    icon: Delete,
    action: 'batch-delete',
    requireSelection: true
  },
  {
    label: '刷新',
    type: 'primary',
    icon: Refresh,
    action: 'refresh'
  },
  {
    label: '导出',
    type: 'success',
    icon: Download,
    action: 'export'
  }
]

// 字段设置相关方法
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
  columnSettings.value = [
    { prop: 'notice_number', label: '通知书编号', visible: true, fixed: true, width: 150, hasWidth: true },
    { prop: 'application_number', label: '申请编号', visible: true, fixed: false, width: 150, hasWidth: true },
    { prop: 'notice_type', label: '通知书类型', visible: true, fixed: false, width: 180, hasWidth: true },
    { prop: 'invention_title', label: '发明名称', visible: true, fixed: false, minWidth: 200, hasWidth: false },
    { prop: 'issue_date', label: '发文日期', visible: true, fixed: false, width: 120, hasWidth: true },
    { prop: 'reply_date', label: '答复日期', visible: true, fixed: false, width: 120, hasWidth: true },
    { prop: 'status', label: '状态', visible: true, fixed: false, width: 100, hasWidth: true },
    { prop: 'created_at', label: '创建时间', visible: false, fixed: false, width: 150, hasWidth: true },
    { prop: 'updated_at', label: '更新时间', visible: false, fixed: false, width: 150, hasWidth: true },
    { prop: 'tongzhisid', label: '通知书ID', visible: false, fixed: false, width: 120, hasWidth: true },
  ]
  updateVisibleColumns()
}

const updateVisibleColumns = () => {
  // 触发响应式更新
  columnSettings.value = [...columnSettings.value]
}

const handleColumnSort = () => {
  updateVisibleColumns()
}

const saveColumnSettings = () => {
  // 保存到本地存储
  localStorage.setItem('notice_column_settings', JSON.stringify(columnSettings.value))
  columnSettingsVisible.value = false
  ElMessage.success('字段设置已保存')
}

// 批量状态修改相关方法
const handleBatchStatusUpdate = () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请选择要修改的通知书')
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
  
  try {
    batchStatusLoading.value = true
    
    // 使用批量更新API
    await noticeApi.batchUpdateStatus({
      ids: selectedRows.value.map(row => row.id),
      status: batchStatusForm.value.status,
      remark: batchStatusForm.value.remark
    })
    
    ElMessage.success(`成功修改 ${selectedRows.value.length} 条记录的状态`)
    batchStatusVisible.value = false
    handleRefresh()
    loadStats()
    
    // 清空选择
    selectedRows.value = []
  } catch (error) {
    console.error('批量修改状态失败:', error)
    ElMessage.error('批量修改状态失败')
  } finally {
    batchStatusLoading.value = false
  }
}

// 选择变化处理
const handleSelectionChange = (selection) => {
  selectedRows.value = selection
}

// 获取状态标签类型
const getStatusTagType = (status) => {
  const statusMap = {
    '未处理': 'warning',
    '处理中': 'primary',
    '已完成': 'success',
    '已过期': 'danger',
    '已驳回': 'info'
  }
  return statusMap[status] || 'default'
}

// 加载统计数据
const loadStats = async () => {
  try {
    const response = await noticeApi.getStats()
    stats.value = response.data || response
  } catch (error) {
    console.error('加载统计数据失败:', error)
  }
}

// 处理操作
const handleAction = (action) => {
  switch (action.action) {
    case 'batch-delete':
      handleBatchDelete()
      break
    case 'refresh':
      handleRefresh()
      loadStats()
      break
    case 'export':
      handleExport()
      break
  }
}

// 查看详情
const handleViewDetail = (row) => {
  console.log('=== handleViewDetail 被调用 ===')
  console.log('row:', row)
  console.log('row.id:', row.id)
  console.log('准备跳转到:', `/notices/${row.id}`)
  
  router.push(`/notices/${row.id}`)
    .then(() => {
      console.log('路由跳转成功')
    })
    .catch(error => {
      console.error('路由跳转失败:', error)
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
  console.log('=== handleActionClick 被调用 ===')
  console.log('row:', row)
  console.log('action:', action)
  console.log('action.key:', action.key)
  
  switch (action.key) {
    case 'view':
      console.log('执行查看操作')
      handleViewDetail(row)
      break
    case 'preview':
      console.log('执行预览操作')
      handlePDFPreview(row)
      break
    case 'status':
      console.log('执行状态修改操作')
      handleUpdateStatus(row)
      break
    default:
      console.log('未知操作:', action.key)
  }
}

// 修改状态
const handleUpdateStatus = async (row) => {
  const statusMap = {
    '未处理': 'warning',
    '处理中': 'primary', 
    '已完成': 'success',
    '已过期': 'danger',
    '已驳回': 'info'
  }
  
  const statusOptions = Object.keys(statusMap)
  
  try {
    // 创建状态选择的HTML
    const statusHTML = statusOptions.map(status => 
      `<label style="display: block; margin: 8px 0;">
        <input type="radio" name="status" value="${status}" ${status === row.status ? 'checked' : ''}> 
        ${status}
      </label>`
    ).join('')
    
    const { value } = await ElMessageBox.confirm(
      `<div>
        <p>当前状态：<span style="color: ${statusMap[row.status] === 'success' ? '#67c23a' : '#f56c6c'}">${row.status}</span></p>
        <p>选择新状态：</p>
        ${statusHTML}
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
                  console.error('修改状态失败:', error)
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
      console.error('操作失败:', error)
    }
  }
}

// PDF预览
const handlePDFPreview = (row) => {
  // 实现PDF预览逻辑
  if (row && row.attachments && row.attachments.length > 0) {
    selectedPDF.value = {
      files: row.attachments.map(attachment => ({
        name: attachment.file_name,
        url: `/api/files/serve?path=${attachment.file_path}`
      }))
    }
    pdfDialogVisible.value = true
  } else {
    // 如果没有附件数据，尝试从API获取
    fetchNoticePreview(row.id)
  }
}

// 获取通知书预览数据
const fetchNoticePreview = async (noticeId) => {
  try {
    const response = await noticeApi.getNoticePreview(noticeId)
    if (response.data && response.data.pdfFiles && response.data.pdfFiles.length > 0) {
      selectedPDF.value = {
        files: response.data.pdfFiles.map(file => ({
          name: file.name,
          url: `/api/files/serve?path=${file.path}`
        }))
      }
      pdfDialogVisible.value = true
    } else {
      ElMessage.warning('该通知书暂无PDF文件')
    }
  } catch (error) {
    console.error('获取预览数据失败:', error)
    ElMessage.error('获取预览数据失败')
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

// 初始化
onMounted(() => {
  loadStats()
  
  // 从本地存储加载字段设置
  const savedSettings = localStorage.getItem('notice_column_settings')
  if (savedSettings) {
    try {
      columnSettings.value = JSON.parse(savedSettings)
    } catch (error) {
      console.error('解析字段设置失败:', error)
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
</style> 