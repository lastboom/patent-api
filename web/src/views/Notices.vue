<template>
  <div class="macos-page">
    <!-- 统计卡片区域 -->
    <el-row :gutter="20" style="margin-bottom: 24px;">
      <el-col :xs="24" :sm="12" :md="8" :lg="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Document /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.total || 0) }}</div>
          <div class="macos-stat-label">总通知书数</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="8" :lg="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Calendar /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.today || 0) }}</div>
          <div class="macos-stat-label">今日通知书</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="8" :lg="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Warning /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.expired || 0) }}</div>
          <div class="macos-stat-label">即将到期</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="8" :lg="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Check /></el-icon>
          </div>
          <div class="macos-stat-number">{{ processedPercentage }}%</div>
          <div class="macos-stat-label">处理进度</div>
        </div>
      </el-col>
    </el-row>

    <!-- 搜索区域 -->
    <div class="macos-card" style="margin-bottom: 24px;">
      <div class="macos-card-header">
        <el-icon><Search /></el-icon>
        搜索筛选
      </div>
      <div class="macos-card-body">
        <el-form ref="searchForm" :model="searchParams" inline class="macos-form">
          <el-form-item label="通知书编号">
            <el-input 
              v-model="searchParams.notice_number" 
              placeholder="请输入通知书编号"
              clearable
            />
          </el-form-item>
          <el-form-item label="申请编号">
            <el-input 
              v-model="searchParams.application_number" 
              placeholder="请输入申请编号"
              clearable
            />
          </el-form-item>
          <el-form-item label="通知书类型">
            <el-select 
              v-model="searchParams.notice_type" 
              placeholder="请选择通知书类型"
              clearable
            >
              <!-- 审查相关 -->
              <el-option label="第一次审查意见通知书" value="第一次审查意见通知书" />
              <el-option label="第二次审查意见通知书" value="第二次审查意见通知书" />
              <el-option label="第三次审查意见通知书" value="第三次审查意见通知书" />
              <el-option label="第N次审查意见通知书" value="第N次审查意见通知书" />
              <el-option label="补正通知书" value="补正通知书" />
              <el-option label="审查意见通知书" value="审查意见通知书" />
              
              <!-- 决定相关 -->
              <el-option label="授权通知书" value="授权通知书" />
              <el-option label="驳回决定" value="驳回决定" />
              <el-option label="视为撤回通知书" value="视为撤回通知书" />
              <el-option label="终止审查通知书" value="终止审查通知书" />
              
              <!-- 费用相关 -->
              <el-option label="缴费通知书" value="缴费通知书" />
              <el-option label="年费缴费通知书" value="年费缴费通知书" />
              <el-option label="登记费缴费通知书" value="登记费缴费通知书" />
              <el-option label="滞纳金缴费通知书" value="滞纳金缴费通知书" />
            </el-select>
          </el-form-item>
          <el-form-item label="状态">
            <el-select 
              v-model="searchParams.status" 
              placeholder="请选择状态"
              clearable
            >
              <el-option label="未处理" value="未处理" />
              <el-option label="处理中" value="处理中" />
              <el-option label="已完成" value="已完成" />
              <el-option label="已过期" value="已过期" />
              <el-option label="已驳回" value="已驳回" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <div class="macos-actions">
              <el-button type="primary" @click="handleSearch">
                <el-icon><Search /></el-icon>
                搜索
              </el-button>
              <el-button @click="handleReset">
                <el-icon><Refresh /></el-icon>
                重置
              </el-button>
            </div>
          </el-form-item>
        </el-form>
      </div>
    </div>

    <!-- 数据表格 -->
    <div class="macos-card">
      <div class="macos-card-header">
        <el-icon><Document /></el-icon>
        通知书列表
        <div style="margin-left: auto;">
          <el-button type="primary" @click="handleBatchDelete" :disabled="selectedRows.length === 0">
            <el-icon><Delete /></el-icon>
            批量删除
          </el-button>
        </div>
      </div>
      <div class="macos-card-body">
        <div class="macos-table">
          <el-table 
            :data="notices" 
            style="width: 100%"
            @selection-change="handleSelectionChange"
            v-loading="loading"
          >
            <el-table-column type="selection" width="55" />
            <el-table-column prop="notice_number" label="通知书编号" width="150" />
            <el-table-column prop="application_number" label="申请编号" width="150" />
            <el-table-column prop="notice_type" label="通知书类型" width="180">
              <template #default="scope">
                <span class="macos-tag info">{{ scope.row.notice_type }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="invention_title" label="发明名称" min-width="200" show-overflow-tooltip />
            <el-table-column prop="issue_date" label="发文日期" width="120">
              <template #default="scope">
                {{ formatDate(scope.row.issue_date) }}
              </template>
            </el-table-column>
            <el-table-column prop="reply_date" label="答复日期" width="120">
              <template #default="scope">
                {{ formatDate(scope.row.reply_date) }}
              </template>
            </el-table-column>
            <el-table-column label="状态" width="100">
              <template #default="scope">
                <span :class="getStatusClass(scope.row)">
                  {{ getStatusText(scope.row) }}
                </span>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="200" fixed="right">
              <template #default="scope">
                <div class="table-actions">
                  <el-button type="primary" size="small" @click="viewDetail(scope.row)">
                    查看
                  </el-button>
                  <el-button type="warning" size="small" @click="editNotice(scope.row)">
                    编辑
                  </el-button>
                  <el-button type="danger" size="small" @click="deleteNotice(scope.row)">
                    删除
                  </el-button>
                </div>
              </template>
            </el-table-column>
          </el-table>
        </div>
        
        <!-- 分页 -->
        <div class="macos-pagination">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="total"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed, watch, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { noticeApi } from '@/services/api'
import { formatDateTime, formatDate } from '@/utils/format'
import { 
  Search, 
  Refresh, 
  Upload, 
  Delete, 
  View, 
  DocumentChecked, 
  Edit,
  Document,
  Download,
  Close,
  Setting,
  Calendar,
  Warning,
  Check
} from '@element-plus/icons-vue'

const router = useRouter()

// 数据
const loading = ref(false)
const notices = ref([])
const selectedRows = ref([])
const total = ref(0)
const statusDialogVisible = ref(false)
const previewDialogVisible = ref(false)
const previewContent = ref(null)
const columnSelectorVisible = ref(false)
const stats = ref({})

// 分页变量
const currentPage = ref(1)
const pageSize = ref(20)

// 新增的预览相关变量
const pdfDialogVisible = ref(false)
const selectedPDF = ref(null)

// PDF预览高度计算
const pdfViewerHeight = ref('80vh')
const pdfCarouselHeight = ref('75vh')

// 计算PDF预览的合适高度
const calculatePdfHeight = () => {
  const windowHeight = window.innerHeight
  const controlsHeight = 80 // 预览控制按钮的高度
  const padding = 40 // 上下边距
  
  // 计算可用的高度
  const availableHeight = windowHeight - controlsHeight - padding
  
  // 设置PDF预览高度（最小600px，最大不超过可用高度）
  const pdfHeight = Math.max(600, Math.min(availableHeight, windowHeight * 0.85))
  const carouselHeight = Math.max(550, Math.min(availableHeight - 50, windowHeight * 0.8))
  
  pdfViewerHeight.value = `${pdfHeight}px`
  pdfCarouselHeight.value = `${carouselHeight}px`
}

// 字段配置
const availableColumns = ref([
  { key: 'notice_number', label: '通知书编号', width: 150, visible: true },
  { key: 'notice_type', label: '通知书名称', minWidth: 200, visible: true },
  { key: 'invention_title', label: '发明名称', minWidth: 200, visible: true },
  { key: 'application_number', label: '申请编号', width: 150, visible: true },
  { key: 'issue_date', label: '发文日期', width: 120, visible: true },
  { key: 'reply_date', label: '答复日期', width: 120, visible: true },
  { key: 'status', label: '状态', width: 100, visible: true },
  { key: 'applicant_name', label: '申请人姓名', width: 150, visible: false },
  { key: 'agent_name', label: '代理人姓名', width: 150, visible: false },
  { key: 'agency_name', label: '代理机构', width: 150, visible: false },
  { key: 'tongzhisid', label: '通知书ID', width: 150, visible: false },
  { key: 'download_date', label: '下载日期', width: 120, visible: false },
  { key: 'download_count', label: '下载次数', width: 100, visible: false },
  { key: 'export_status', label: '导出状态', width: 100, visible: false },
  { key: 'created_at', label: '创建时间', width: 160, visible: false },
  { key: 'updated_at', label: '更新时间', width: 160, visible: false },
  { key: 'zip_file_path', label: 'ZIP文件路径', minWidth: 200, visible: false }
])

// 计算属性：可见的字段
const visibleColumns = computed(() => {
  return availableColumns.value.filter(col => col.visible)
})

// 字段选择器相关数据
const selectedColumnKeys = ref([])

// 初始化选中的字段
const initSelectedColumns = () => {
  selectedColumnKeys.value = availableColumns.value.filter(col => col.visible).map(col => col.key)
}

// 搜索参数
const searchParams = reactive({
  notice_number: '',
  application_number: '',
  notice_type: '',
  keyword: '',
  feeReminderDate: '',
  status: '' // 新增状态搜索参数
})

const dateRange = ref([])

// 分页参数已通过currentPage和pageSize处理

// 状态表单
const statusForm = reactive({
  id: null,
  status: '',
  remark: ''
})

// 搜索参数计算属性
const queryParams = computed(() => {
  const params = {
    page: currentPage.value,
    pageSize: pageSize.value,
    ...searchParams
  }
  
  if (dateRange.value && dateRange.value.length === 2) {
    params.startDate = dateRange.value[0]
    params.endDate = dateRange.value[1]
  }
  
  return params
})

// 检查是否有任何文件可以预览
const hasAnyFiles = computed(() => {
  if (!previewContent.value) return false
  
  const { imageFiles = [], pdfFiles = [], otherFiles = [] } = previewContent.value
  return imageFiles.length > 0 || pdfFiles.length > 0 || otherFiles.length > 0
})

// 统一文件列表 - 合并所有类型的文件
const allPreviewFiles = computed(() => {
  if (!previewContent.value) return []
  
  const { imageFiles = [], pdfFiles = [], otherFiles = [] } = previewContent.value
  return [...imageFiles, ...pdfFiles, ...otherFiles]
})

// 判断是否为专利相关的通知书类型（需要显示费用提醒）
const isPatentRelated = computed(() => {
  const patentTypes = [
    '年费缴费通知书',
    '登记费缴费通知书', 
    '滞纳金缴费通知书',
    '印花税缴费通知书',
    '缴费通知书',
    '授权通知书',
    '办理登记手续通知书'
  ]
  return patentTypes.includes(searchParams.notice_type)
})

// 统计数据相关计算属性
const processedPercentage = computed(() => {
  if (!stats.value.total || stats.value.total === 0) return 0
  const processed = notices.value.filter(notice => 
    notice.status === '已完成' || notice.status === '已处理'
  ).length
  return Math.round((processed / stats.value.total) * 100)
})

// 格式化数字显示
const formatNumber = (num) => {
  if (num >= 10000) {
    return (num / 10000).toFixed(1) + 'w'
  } else if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'k'
  }
  return num.toString()
}

// 获取统计数据
const getStats = async () => {
  try {
    const response = await noticeApi.getStats()
    stats.value = response.data || response
    console.log('统计数据:', stats.value)
  } catch (error) {
    console.error('获取统计数据失败:', error)
  }
}

// 获取通知书列表
const getNotices = async () => {
  loading.value = true
  try {
    console.log('请求参数:', queryParams.value) // 详细调试日志
    console.log('分页信息:', {
      当前页: currentPage.value,
      页大小: pageSize.value,
      计算属性: queryParams.value
    })
    
    const response = await noticeApi.getNotices(queryParams.value)
    console.log('API响应:', response) // 调试日志
    
    // 处理响应数据 - 修复数据解析逻辑
    // API返回格式: { code: 200, data: [...], total: 2810, page: 1, pageSize: 20 }
    if (response.success && Array.isArray(response.data)) {
      notices.value = response.data
      total.value = response.total || 0
      currentPage.value = response.page || 1
      pageSize.value = response.pageSize || 20
    } else {
      // 兼容其他格式
      notices.value = []
      total.value = 0
    }
    
    console.log('解析后的数据:', {
      列表长度: notices.value.length,
      总数: total.value,
      当前页: currentPage.value,
      页大小: pageSize.value,
      API页数: response.page,
      API总数: response.total,
      第一条数据: notices.value[0]
    })
  } catch (error) {
    console.error('获取通知书列表失败:', error)
    ElMessage.error('获取通知书列表失败')
    notices.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

// 搜索
const handleSearch = () => {
  currentPage.value = 1
  console.log('搜索 - 重置页码为1')
  getNotices()
}

// 重置
const handleReset = () => {
  Object.keys(searchParams).forEach(key => {
    searchParams[key] = ''
  })
  dateRange.value = []
  currentPage.value = 1
  console.log('重置 - 清空搜索条件，重置页码为1')
  getNotices()
}

// 分页变化
const handleCurrentChange = (newPage) => {
  console.log('页码变化:', currentPage.value, '->', newPage)
  currentPage.value = newPage
  getNotices()
}

const handleSizeChange = (newSize) => {
  console.log('页大小变化:', pageSize.value, '->', newSize)
  pageSize.value = newSize
  currentPage.value = 1
  getNotices()
}

// 选择变化
const handleSelectionChange = (selection) => {
  selectedRows.value = selection
}

// 查看详情
const viewDetail = (row) => {
  router.push(`/notice/${row.id}`)
}

// 编辑通知书
const editNotice = (row) => {
  ElMessage.info('编辑功能开发中...')
}

// 获取状态样式类
const getStatusClass = (row) => {
  const replyDate = row.reply_date
  if (!replyDate) return 'macos-tag warning'
  
  const now = new Date()
  const reply = new Date(replyDate)
  const diffDays = Math.ceil((reply - now) / (1000 * 60 * 60 * 24))
  
  if (diffDays <= 0) return 'macos-tag danger'
  if (diffDays <= 7) return 'macos-tag warning'
  return 'macos-tag success'
}

// 获取状态文本
const getStatusText = (row) => {
  const replyDate = row.reply_date
  if (!replyDate) return '待处理'
  
  const now = new Date()
  const reply = new Date(replyDate)
  const diffDays = Math.ceil((reply - now) / (1000 * 60 * 60 * 24))
  
  if (diffDays <= 0) return '已到期'
  if (diffDays <= 7) return `${diffDays}天后到期`
  return '正常'
}

// 预览通知书
const previewNotice = async (row) => {
  try {
    console.log('开始预览通知书:', row.id)
    const response = await noticeApi.previewNotice({ id: row.id })
    console.log('预览API完整响应:', response)
    
    // 处理不同的响应格式
    let data = response
    if (response.data) {
      data = response.data
    }
    
    console.log('处理后的预览数据:', data)
    console.log('图片文件列表:', data.imageFiles)
    console.log('PDF文件列表:', data.pdfFiles)
    console.log('其他文件列表:', data.otherFiles)
    
    previewContent.value = data
    previewDialogVisible.value = true
    
    // 重新计算PDF预览高度
    setTimeout(() => {
      calculatePdfHeight()
    }, 100)
    
    // 验证预览内容
    console.log('预览内容设置完成:', {
      imageFiles_count: data.imageFiles?.length || 0,
      pdfFiles_count: data.pdfFiles?.length || 0,
      otherFiles_count: data.otherFiles?.length || 0,
      totalFiles: data.totalFiles
    })
    
  } catch (error) {
    console.error('预览失败:', error)
    ElMessage.error('预览失败')
  }
}

// 更新状态
const updateStatus = (row) => {
  statusForm.id = row.id
  statusForm.status = row.status || ''
  statusForm.remark = ''
  statusDialogVisible.value = true
}

// 确认更新状态
const confirmUpdateStatus = async () => {
  try {
    await noticeApi.updateStatus({
      id: statusForm.id,
      status: statusForm.status,
      remark: statusForm.remark
    })
    ElMessage.success('状态更新成功')
    statusDialogVisible.value = false
    getNotices()
  } catch (error) {
    console.error('状态更新失败:', error)
    ElMessage.error('状态更新失败')
  }
}

// 删除通知书
const deleteNotice = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除通知书 "${row.notice_number}" 吗？`,
      '确认删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await noticeApi.deleteNotice({ id: row.id })
    ElMessage.success('删除成功')
    getNotices()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除失败:', error)
      ElMessage.error('删除失败')
    }
  }
}

// 批量删除
const handleBatchDelete = async () => {
  try {
    await ElMessageBox.confirm(
      `确定要删除选中的 ${selectedRows.value.length} 条记录吗？`,
      '确认批量删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    const ids = selectedRows.value.map(row => row.id)
    await noticeApi.deleteNotice({ ids })
    ElMessage.success('批量删除成功')
    getNotices()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('批量删除失败:', error)
      ElMessage.error('批量删除失败')
    }
  }
}

// 获取状态类型
const getStatusType = (status) => {
  const statusMap = {
    '待处理': 'info',
    '处理中': 'warning', 
    '已完成': 'success',
    '已驳回': 'danger'
  }
  return statusMap[status] || 'info'
}

// 获取文件预览URL
const getFilePreviewUrl = (file) => {
  if (!file) return ''
  
  // 优先使用预设的预览URL
  if (file.previewUrl) {
    return file.previewUrl
  }
  
  // 根据文件路径生成预览URL
  const filePath = file.file_path || file.path || file.FilePath
  if (!filePath) return ''
  
  // 检查文件类型
  const ext = filePath.toLowerCase().split('.').pop()
  if (ext === 'tif' || ext === 'tiff') {
    // TIF文件转换为PNG预览
    return `/api/files/serve?path=${encodeURIComponent(filePath)}&convert=png`
  } else if (ext === 'pdf') {
    // PDF文件直接预览
    return `/api/files/serve?path=${encodeURIComponent(filePath)}`
  } else {
    // 其他文件直接返回
    return `/api/files/serve?path=${encodeURIComponent(filePath)}`
  }
}

// 获取文件下载URL
const getFileDownloadUrl = (file) => {
  if (!file) return ''
  
  // 优先使用预设的下载URL
  if (file.downloadUrl) {
    return file.downloadUrl
  }
  
  // 根据文件路径生成下载URL
  const filePath = file.file_path || file.path || file.FilePath
  if (!filePath) return ''
  
  return `/api/files/serve?path=${encodeURIComponent(filePath)}&disposition=attachment`
}

// 下载当前预览文件
const downloadCurrentFile = () => {
  if (!previewContent.value) return
  
  // 找到当前预览的第一个文件
  let currentFile = null
  if (previewContent.value.imageFiles && previewContent.value.imageFiles.length > 0) {
    currentFile = previewContent.value.imageFiles[0]
  } else if (previewContent.value.pdfFiles && previewContent.value.pdfFiles.length > 0) {
    currentFile = previewContent.value.pdfFiles[0]
  } else if (previewContent.value.otherFiles && previewContent.value.otherFiles.length > 0) {
    currentFile = previewContent.value.otherFiles[0]
  }
  
  if (currentFile) {
    downloadFile(currentFile)
  }
}

// 下载文件
const downloadFile = (file) => {
  const downloadUrl = getFileDownloadUrl(file)
  if (downloadUrl) {
    const link = document.createElement('a')
    link.href = downloadUrl
    link.download = file.fujianmc || file.name || 'download'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
  } else {
    ElMessage.error('无法获取文件下载链接')
  }
}

// 处理图片加载错误
const handleImageError = (event) => {
  console.error('图片加载失败:', event.target.src)
  event.target.src = '/placeholder-image.png' // 可以设置一个占位图片
}

// 检查文件类型
const isImageFile = (file) => {
  const ext = file.name.toLowerCase().split('.').pop()
  return ext === 'jpg' || ext === 'jpeg' || ext === 'png' || ext === 'gif'
}

const isPdfFile = (file) => {
  const ext = file.name.toLowerCase().split('.').pop()
  return ext === 'pdf'
}

// 字段选择器方法
const updateColumnVisibility = () => {
  availableColumns.value.forEach(col => {
    col.visible = selectedColumnKeys.value.includes(col.key)
  })
}

const selectAllColumns = () => {
  selectedColumnKeys.value = availableColumns.value.map(col => col.key)
  updateColumnVisibility()
}

const deselectAllColumns = () => {
  selectedColumnKeys.value = []
  updateColumnVisibility()
}

const resetDefaultColumns = () => {
  // 恢复默认显示状态
  const defaultVisibleColumns = [
    'notice_number', 'notice_type', 'invention_title', 'application_number', 
    'issue_date', 'reply_date', 'status'
  ]
  availableColumns.value.forEach(col => {
    col.visible = defaultVisibleColumns.includes(col.key)
  })
  initSelectedColumns()
}

// 初始化
onMounted(() => {
  initSelectedColumns()
  getNotices()
  getStats()
  
  // 初始化PDF预览高度
  calculatePdfHeight()
  
  // 监听窗口大小变化
  window.addEventListener('resize', calculatePdfHeight)
})

// 在组件卸载时清理事件监听器
onUnmounted(() => {
  window.removeEventListener('resize', calculatePdfHeight)
})
</script>

<style scoped>
/* macOS风格样式 */
.macos-page {
  padding: 20px;
  background: #f5f7fa;
  min-height: 100vh;
}

.macos-stat-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 24px;
  text-align: center;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
  position: relative;
  overflow: hidden;
}

.macos-stat-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.1) 0%, rgba(255, 255, 255, 0.05) 100%);
  opacity: 0;
  transition: opacity 0.3s ease;
}

.macos-stat-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 12px 48px rgba(0, 0, 0, 0.15);
  background: rgba(255, 255, 255, 0.98);
}

.macos-stat-card:hover::before {
  opacity: 1;
}

.macos-stat-icon {
  width: 64px;
  height: 64px;
  border-radius: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28px;
  color: #ffffff;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  margin-bottom: 16px;
  box-shadow: 0 4px 16px rgba(102, 126, 234, 0.3);
  position: relative;
  z-index: 1;
}

.macos-stat-number {
  font-size: 32px;
  font-weight: 700;
  color: #2c3e50;
  margin-bottom: 8px;
  position: relative;
  z-index: 1;
}

.macos-stat-label {
  font-size: 14px;
  color: #7f8c8d;
  font-weight: 500;
  position: relative;
  z-index: 1;
}

.macos-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
}

.macos-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 12px 48px rgba(0, 0, 0, 0.15);
}

.macos-card-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 20px 24px;
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.8) 0%, rgba(248, 249, 250, 0.8) 100%);
  font-weight: 600;
  color: #2c3e50;
  font-size: 16px;
}

.macos-card-header .el-icon {
  color: #667eea;
  font-size: 20px;
}

.macos-card-body {
  padding: 24px;
  flex-grow: 1;
  background: rgba(255, 255, 255, 0.6);
}

.macos-form {
  display: flex;
  flex-wrap: wrap;
  gap: 20px;
  align-items: flex-end;
}

.macos-form .el-form-item {
  margin-bottom: 0;
  flex: 1;
  min-width: 200px;
}

.macos-form .el-form-item__label {
  color: #2c3e50;
  font-weight: 500;
  font-size: 14px;
}

/* 统一Element Plus组件的macOS风格 */
.el-input__wrapper {
  background: rgba(255, 255, 255, 0.9);
  backdrop-filter: blur(10px);
  border: 1px solid rgba(0, 0, 0, 0.1);
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
}

.el-input__wrapper:hover {
  border-color: rgba(102, 126, 234, 0.3);
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.1);
}

.el-input__wrapper.is-focus {
  border-color: #667eea;
  box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
}

.el-select .el-input__wrapper {
  background: rgba(255, 255, 255, 0.9);
  backdrop-filter: blur(10px);
  border-radius: 12px;
}

.el-button {
  border-radius: 12px;
  font-weight: 500;
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
  backdrop-filter: blur(10px);
  position: relative;
  overflow: hidden;
}

.el-button::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.2) 0%, rgba(255, 255, 255, 0.1) 100%);
  opacity: 0;
  transition: opacity 0.3s ease;
}

.el-button:hover::before {
  opacity: 1;
}

.el-button--primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border: none;
  color: white;
  box-shadow: 0 4px 16px rgba(102, 126, 234, 0.3);
}

.el-button--primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 24px rgba(102, 126, 234, 0.4);
}

.el-button--default {
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid rgba(0, 0, 0, 0.1);
  color: #2c3e50;
  backdrop-filter: blur(10px);
}

.el-button--default:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.el-table {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.05);
}

.el-table__header {
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.9) 0%, rgba(248, 249, 250, 0.9) 100%);
}

.el-table th {
  background: transparent;
  color: #2c3e50;
  font-weight: 600;
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
}

.el-table td {
  border-bottom: 1px solid rgba(0, 0, 0, 0.03);
}

.el-table__row:hover {
  background: rgba(102, 126, 234, 0.05);
}

.el-pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 8px;
  margin-top: 24px;
}

.el-pagination .el-pager li {
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid rgba(0, 0, 0, 0.1);
  border-radius: 8px;
  backdrop-filter: blur(10px);
  transition: all 0.3s ease;
}

.el-pagination .el-pager li:hover {
  transform: translateY(-1px);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.el-pagination .el-pager li.is-active {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
}

/* 玻璃效果工具类 */
.glass-effect {
  background: rgba(255, 255, 255, 0.9);
  backdrop-filter: blur(20px);
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.hover-lift {
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
}

.hover-lift:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 25px rgba(0, 0, 0, 0.15);
}

/* 渐变背景 */
.gradient-primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.gradient-success {
  background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%);
}

.gradient-warning {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
}

.gradient-danger {
  background: linear-gradient(135deg, #ff9a9e 0%, #fecfef 100%);
}

/* 统一圆角 */
.rounded-xl {
  border-radius: 16px;
}

.rounded-lg {
  border-radius: 12px;
}

.rounded-md {
  border-radius: 8px;
}

/* 统一阴影 */
.shadow-sm {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.shadow-md {
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
}

.shadow-lg {
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.15);
}

/* 动画效果 */
.animate-fade-in {
  animation: fadeIn 0.5s ease-in-out;
}

@keyframes fadeIn {
  from { opacity: 0; transform: translateY(20px); }
  to { opacity: 1; transform: translateY(0); }
}

.animate-slide-up {
  animation: slideUp 0.3s ease-out;
}

@keyframes slideUp {
  from { transform: translateY(10px); opacity: 0; }
  to { transform: translateY(0); opacity: 1; }
}

.notices {
  padding: 0;
}

.search-card {
  margin-bottom: 20px;
}

.toolbar-card {
  margin-bottom: 20px;
}

.toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.toolbar-left {
  display: flex;
  gap: 8px;
}

.total-count {
  color: #606266;
  font-size: 14px;
}

.table-card {
  margin-bottom: 20px;
}

.pagination {
  display: flex;
  justify-content: flex-end;
  margin-top: 20px;
}

.preview-content {
  text-align: left;
}

/* 预览内容样式 */
.notice-info {
  background: #f8f9fa;
  padding: 20px;
  border-radius: 8px;
  margin-bottom: 20px;
}

.notice-info h3 {
  margin: 0 0 10px 0;
  color: #333;
}

.notice-info p {
  margin: 5px 0;
  color: #666;
}

.file-section {
  margin-bottom: 30px;
}

.file-section h4 {
  margin: 0 0 15px 0;
  color: #333;
  border-bottom: 2px solid #e1e1e1;
  padding-bottom: 8px;
}

/* 统一预览样式 */
.pdf-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.pdf-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 15px;
  background: #f8f9fa;
  border-radius: 8px;
  border: 1px solid #e1e1e1;
}

.pdf-info {
  display: flex;
  align-items: center;
  gap: 10px;
  flex: 1;
}

.pdf-info span {
  color: #333;
  font-weight: 500;
}

.pdf-actions {
  display: flex;
  gap: 8px;
}

/* 其他文件列表样式 */
.other-files-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.file-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  background: #f8f9fa;
  border-radius: 6px;
  border: 1px solid #e1e1e1;
}

.file-item span {
  color: #333;
}

/* 空状态样式 */
.empty-state {
  text-align: center;
  padding: 40px;
  color: #999;
}

/* 对话框内部样式 */
.image-dialog {
  text-align: center;
}

.image-actions,
.pdf-actions {
  margin-top: 15px;
  text-align: center;
}

.pdf-dialog {
  text-align: center;
}

.el-form--inline .el-form-item {
  margin-right: 16px;
}

/* 字段选择器样式 */
.column-selector {
  padding: 20px 0;
}

.column-selector-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
  padding-bottom: 15px;
  border-bottom: 1px solid #ebeef5;
}

.column-selector-header span {
  font-weight: 600;
  color: #303133;
}

.column-selector-actions {
  display: flex;
  gap: 8px;
}

.column-selector-content {
  max-height: 400px;
  overflow-y: auto;
}

.column-selector-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 12px;
}

.column-selector-item {
  margin: 0;
  padding: 8px 12px;
  background: #f8f9fa;
  border-radius: 6px;
  border: 1px solid #e9ecef;
  transition: all 0.2s ease;
}

.column-selector-item:hover {
  background: #e9ecef;
}

.column-selector-item.is-checked {
  background: #ecf5ff;
  border-color: #409eff;
  color: #409eff;
}

/* 直接预览样式 */
.direct-image-preview {
  margin-bottom: 20px;
}

.single-image-container {
  text-align: center;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

.direct-preview-image {
  width: 80%;
  height: auto;
  max-height: 600px;
  object-fit: contain;
  border-radius: 8px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  transition: transform 0.3s ease;
}

.direct-preview-image:hover {
  transform: scale(1.02);
}

.image-actions {
  margin-top: 15px;
  display: flex;
  justify-content: center;
  align-items: center;
}

.image-name {
  color: #333;
  font-weight: 500;
}

.multiple-images-container {
  margin-top: 20px;
}

.carousel-item {
  display: flex;
  justify-content: center;
  align-items: center;
  background: #f8f9fa;
  border-radius: 12px;
  overflow: hidden;
}

.carousel-image-container {
  text-align: center;
  padding: 20px;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
}

.carousel-preview-image {
  width: 80%;
  height: auto;
  max-height: 450px;
  object-fit: contain;
  border-radius: 8px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
  transition: transform 0.3s ease;
}

.carousel-preview-image:hover {
  transform: scale(1.05);
}

.carousel-image-actions {
  margin-top: 15px;
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 10px;
  color: #333;
  font-weight: 500;
}

/* PDF预览样式 */
.direct-pdf-preview {
  margin-bottom: 20px;
}

.single-pdf-container {
  text-align: center;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
}

.pdf-actions {
  margin-top: 15px;
  display: flex;
  justify-content: center;
  align-items: center;
}

.pdf-name {
  color: #333;
  font-weight: 500;
}

.multiple-pdfs-container {
  margin-top: 20px;
}

.carousel-pdf-container {
  text-align: center;
  padding: 20px;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: center;
  align-items: center;
}

.carousel-pdf-actions {
  margin-top: 15px;
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 10px;
  color: #333;
  font-weight: 500;
}

/* 其他文件样式 */
.other-files-preview {
  padding: 20px;
}

.other-files-list {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.file-item {
  display: flex;
  align-items: center;
  gap: 15px;
  padding: 15px;
  background: #f8f9fa;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.file-item span {
  flex: 1;
  color: #333;
  font-weight: 500;
}

.empty-state {
  padding: 40px;
  text-align: center;
}

/* 全屏预览样式 */
.fullscreen-preview-overlay {
  position: fixed;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.9);
  z-index: 9999;
  display: flex;
  align-items: center;
  justify-content: center;
}

.fullscreen-preview-container {
  position: relative;
  width: 95%;
  height: 95%;
  display: flex;
  flex-direction: column;
}

.preview-controls {
  position: absolute;
  top: 20px;
  right: 20px;
  z-index: 10000;
  display: flex;
  gap: 10px;
}

.fullscreen-image-preview,
.fullscreen-pdf-preview {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

.fullscreen-single-image {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.fullscreen-image {
  max-width: 90%;
  max-height: 85vh;
  object-fit: contain;
  border-radius: 8px;
  box-shadow: 0 4px 30px rgba(255, 255, 255, 0.1);
}

.fullscreen-single-pdf {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 10px;
  box-sizing: border-box;
}

.fullscreen-single-pdf iframe {
  border-radius: 8px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.3);
}

.fullscreen-multiple-images,
.fullscreen-multiple-pdfs {
  width: 100%;
  height: 100%;
}

.fullscreen-carousel-container {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.fullscreen-carousel-image {
  max-width: 90%;
  max-height: 75vh;
  object-fit: contain;
  border-radius: 8px;
  box-shadow: 0 4px 30px rgba(255, 255, 255, 0.1);
}

.fullscreen-other-files {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

.fullscreen-file-list {
  display: flex;
  flex-direction: column;
  gap: 20px;
  align-items: center;
}

.fullscreen-file-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 10px;
  color: white;
  font-size: 18px;
}

.fullscreen-empty-state {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  height: 120px;
}

.stat-content {
  display: flex;
  align-items: center;
  height: 100%;
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 20px;
  font-size: 24px;
  color: #fff;
}

.stat-icon.total {
  background: linear-gradient(45deg, #409eff, #66d9ef);
}

.stat-icon.today {
  background: linear-gradient(45deg, #67c23a, #95d475);
}

.stat-icon.expired {
  background: linear-gradient(45deg, #f56c6c, #ff7875);
}

.stat-icon.processed {
  background: linear-gradient(45deg, #e6a23c, #f7ba2a);
}

.stat-info h3 {
  margin: 0 0 8px 0;
  font-size: 28px;
  font-weight: bold;
  color: #303133;
}

.stat-info p {
  margin: 0;
  color: #606266;
  font-size: 14px;
}
</style> 