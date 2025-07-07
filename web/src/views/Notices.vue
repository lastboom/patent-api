<template>
  <div class="notices">
    <!-- 搜索区域 -->
    <el-card class="search-card">
      <el-form ref="searchForm" :model="searchParams" inline>
        <el-form-item label="通知书编号">
          <el-input 
            v-model="searchParams.tongzhisbh" 
            placeholder="请输入通知书编号"
            clearable
          />
        </el-form-item>
        <el-form-item label="申请编号">
          <el-input 
            v-model="searchParams.shenqingBH" 
            placeholder="请输入申请编号"
            clearable
          />
        </el-form-item>
        <el-form-item label="通知书类型">
          <el-select 
            v-model="searchParams.tongzhismc" 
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
            <el-option label="印花税缴费通知书" value="印花税缴费通知书" />
            
            <!-- 程序相关 -->
            <el-option label="受理通知书" value="受理通知书" />
            <el-option label="初步审查合格通知书" value="初步审查合格通知书" />
            <el-option label="公布及进入实质审查阶段通知书" value="公布及进入实质审查阶段通知书" />
            <el-option label="进入实质审查阶段通知书" value="进入实质审查阶段通知书" />
            <el-option label="专利申请公布通知书" value="专利申请公布通知书" />
            
            <!-- 手续相关 -->
            <el-option label="手续补正通知书" value="手续补正通知书" />
            <el-option label="优先权恢复通知书" value="优先权恢复通知书" />
            <el-option label="恢复权利请求审批通知书" value="恢复权利请求审批通知书" />
            <el-option label="视为未提出通知书" value="视为未提出通知书" />
            
            <!-- 其他 -->
            <el-option label="分案申请通知书" value="分案申请通知书" />
            <el-option label="转换通知书" value="转换通知书" />
            <el-option label="更正通知书" value="更正通知书" />
            <el-option label="办理登记手续通知书" value="办理登记手续通知书" />
          </el-select>
        </el-form-item>
        <el-form-item label="发文日期">
          <el-date-picker
            v-model="dateRange"
            type="daterange"
            range-separator="至"
            start-placeholder="开始日期"
            end-placeholder="结束日期"
            value-format="YYYY-MM-DD"
          />
        </el-form-item>
        <el-form-item label="费用提醒时间" v-if="isPatentRelated">
          <el-date-picker
            v-model="searchParams.feeReminderDate"
            type="date"
            placeholder="选择费用提醒日期"
            value-format="YYYY-MM-DD"
            clearable
          />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch" :icon="Search">搜索</el-button>
          <el-button @click="handleReset" :icon="Refresh">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 操作栏 -->
    <el-card class="toolbar-card">
      <div class="toolbar">
        <div class="toolbar-left">
          <el-button 
            type="primary" 
            @click="$router.push('/upload')"
            :icon="Upload"
          >
            上传文件
          </el-button>
          <el-button 
            type="danger" 
            @click="handleBatchDelete"
            :disabled="!selectedRows.length"
            :icon="Delete"
          >
            批量删除
          </el-button>
          <el-button 
            type="default" 
            @click="columnSelectorVisible = true"
            :icon="Setting"
          >
            字段设置
          </el-button>
        </div>
        <div class="toolbar-right">
          <span class="total-count">共 {{ total }} 条记录</span>
        </div>
      </div>
    </el-card>

    <!-- 数据表格 -->
    <el-card class="table-card">
      <el-table 
        v-loading="loading"
        :data="notices" 
        stripe
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        
        <!-- 动态生成的字段列 -->
        <el-table-column 
          v-for="column in visibleColumns" 
          :key="column.key"
          :prop="column.key"
          :label="column.label"
          :width="column.width"
          :min-width="column.minWidth"
        >
          <template #default="{ row }">
            <!-- 特殊字段处理 -->
            <span v-if="column.key === 'issue_date' || column.key === 'reply_date' || column.key === 'created_at' || column.key === 'updated_at'">
              {{ row[column.key] ? formatDate(row[column.key]) : '-' }}
            </span>
            <span v-else-if="column.key === 'download_date'">
              {{ row[column.key] ? formatDate(row[column.key]) : '-' }}
            </span>
            <span v-else-if="column.key === 'download_count'">
              {{ row[column.key] || '0' }}
            </span>
            <span v-else-if="column.key === 'export_status'">
              {{ row[column.key] || '-' }}
            </span>
            <el-tag 
              v-else-if="column.key === 'status'"
              :type="getStatusType(row.status)"
              size="small"
            >
              {{ row.status || '待处理' }}
            </el-tag>
            <span v-else>
              {{ row[column.key] || '-' }}
            </span>
          </template>
        </el-table-column>
        
        <el-table-column label="操作" width="160" fixed="right">
          <template #default="{ row }">
            <el-button 
              type="text" 
              @click="viewDetail(row)"
              :icon="View"
              size="small"
            >
              查看
            </el-button>
            <el-button 
              type="text" 
              @click="previewNotice(row)"
              :icon="DocumentChecked"
              size="small"
            >
              预览
            </el-button>
            <el-button 
              type="text" 
              @click="updateStatus(row)"
              :icon="Edit"
              size="small"
            >
              更新状态
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handlePageChange"
        />
      </div>
    </el-card>

    <!-- 状态更新对话框 -->
    <el-dialog v-model="statusDialogVisible" title="更新状态" width="400px">
      <el-form :model="statusForm" label-width="80px">
        <el-form-item label="状态">
          <el-select v-model="statusForm.status" placeholder="请选择状态">
            <el-option label="待处理" value="待处理" />
            <el-option label="处理中" value="处理中" />
            <el-option label="已完成" value="已完成" />
            <el-option label="已驳回" value="已驳回" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注">
          <el-input 
            v-model="statusForm.remark" 
            type="textarea" 
            placeholder="请输入备注"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="statusDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmUpdateStatus">确定</el-button>
      </template>
    </el-dialog>

    <!-- 字段选择对话框 -->
    <el-dialog v-model="columnSelectorVisible" title="字段显示设置" width="500px">
      <div class="column-selector">
        <div class="column-selector-header">
          <span>选择要显示的字段：</span>
          <div class="column-selector-actions">
            <el-button size="small" @click="selectAllColumns">全选</el-button>
            <el-button size="small" @click="deselectAllColumns">全不选</el-button>
            <el-button size="small" @click="resetDefaultColumns">恢复默认</el-button>
          </div>
        </div>
        <div class="column-selector-content">
          <el-checkbox-group v-model="selectedColumnKeys" @change="updateColumnVisibility">
            <div class="column-selector-grid">
              <el-checkbox 
                v-for="column in availableColumns" 
                :key="column.key"
                :value="column.key"
                :label="column.label"
                class="column-selector-item"
              />
            </div>
          </el-checkbox-group>
        </div>
      </div>
      <template #footer>
        <el-button @click="columnSelectorVisible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- 全屏预览覆盖层 -->
    <div v-if="previewDialogVisible" class="fullscreen-preview-overlay" @click="previewDialogVisible = false">
      <div class="fullscreen-preview-container" @click.stop>
        <!-- 关闭和下载按钮 -->
        <div class="preview-controls">
          <el-button 
            type="primary" 
            size="small"
            @click="downloadCurrentFile"
            :icon="Download"
          >
            下载
          </el-button>
          <el-button 
            size="small"
            @click="previewDialogVisible = false"
            :icon="Close"
          >
            关闭
          </el-button>
        </div>

        <!-- TIF图片文件直接预览 -->
        <div v-if="previewContent.imageFiles && previewContent.imageFiles.length > 0" class="fullscreen-image-preview">
          <!-- 单个图片预览 -->
          <div v-if="previewContent.imageFiles.length === 1" class="fullscreen-single-image">
            <img 
              :src="getFilePreviewUrl(previewContent.imageFiles[0])" 
              :alt="previewContent.imageFiles[0].name"
              @error="handleImageError"
              class="fullscreen-image"
            />
          </div>
          
          <!-- 多个图片滑动预览 -->
          <div v-else class="fullscreen-multiple-images">
            <el-carousel 
              :interval="0" 
              height="80vh" 
              indicator-position="outside"
              arrow="always"
              type="card"
            >
              <el-carousel-item 
                v-for="(file, index) in previewContent.imageFiles" 
                :key="index"
                class="carousel-item"
              >
                <div class="fullscreen-carousel-container">
                  <img 
                    :src="getFilePreviewUrl(file)" 
                    :alt="file.name"
                    @error="handleImageError"
                    class="fullscreen-carousel-image"
                  />
                </div>
              </el-carousel-item>
            </el-carousel>
          </div>
        </div>

        <!-- PDF文件直接预览 -->
        <div v-else-if="previewContent.pdfFiles && previewContent.pdfFiles.length > 0" class="fullscreen-pdf-preview">
          <!-- 单个PDF预览 -->
          <div v-if="previewContent.pdfFiles.length === 1" class="fullscreen-single-pdf">
            <iframe 
              :src="getFilePreviewUrl(previewContent.pdfFiles[0])" 
              width="100%" 
              height="80vh"
              style="border: none; background: white;"
            />
          </div>
          
          <!-- 多个PDF滑动预览 -->
          <div v-else class="fullscreen-multiple-pdfs">
            <el-carousel 
              :interval="0" 
              height="80vh" 
              indicator-position="outside"
              arrow="always"
              type="card"
            >
              <el-carousel-item 
                v-for="(file, index) in previewContent.pdfFiles" 
                :key="index"
                class="carousel-item"
              >
                <div class="fullscreen-carousel-container">
                  <iframe 
                    :src="getFilePreviewUrl(file)" 
                    width="100%" 
                    height="75vh"
                    style="border: none;"
                  />
                </div>
              </el-carousel-item>
            </el-carousel>
          </div>
        </div>

        <!-- 其他文件列表 -->
        <div v-else-if="previewContent.otherFiles && previewContent.otherFiles.length > 0" class="fullscreen-other-files">
          <div class="fullscreen-file-list">
            <div 
              v-for="(file, index) in previewContent.otherFiles" 
              :key="index" 
              class="fullscreen-file-item"
            >
              <el-icon size="60"><Document /></el-icon>
              <span>{{ file.name || `文件${index + 1}` }}</span>
            </div>
          </div>
        </div>

        <!-- 空状态 -->
        <div v-else class="fullscreen-empty-state">
          <el-empty description="暂无可预览的文件" />
        </div>
      </div>
    </div>

    <!-- 预览对话框 -->
    <el-dialog 
      v-model="pdfDialogVisible" 
      title="PDF预览" 
      width="90%" 
      style="max-height: 90vh;"
    >
      <div v-if="selectedPDF" class="pdf-dialog">
        <iframe 
          :src="getFilePreviewUrl(selectedPDF)" 
          width="100%" 
          height="600px"
          style="border: none;"
        />
        <div class="pdf-actions">
          <el-button type="primary" @click="downloadFile(selectedPDF)">
            下载PDF
          </el-button>
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed, watch } from 'vue'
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
  Setting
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

// 新增的预览相关变量
const pdfDialogVisible = ref(false)
const selectedPDF = ref(null)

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
  tongzhisbh: '',
  shenqingBH: '',
  tongzhismc: '',
  keyword: '',
  feeReminderDate: ''
})

const dateRange = ref([])

// 分页参数
const pagination = reactive({
  page: 1,
  pageSize: 20
})

// 状态表单
const statusForm = reactive({
  id: null,
  status: '',
  remark: ''
})

// 搜索参数计算属性
const queryParams = computed(() => {
  const params = {
    page: pagination.page,
    pageSize: pagination.pageSize,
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
  return patentTypes.includes(searchParams.tongzhismc)
})

// 获取通知书列表
const getNotices = async () => {
  loading.value = true
  try {
    console.log('请求参数:', queryParams.value) // 详细调试日志
    console.log('分页信息:', {
      当前页: pagination.page,
      页大小: pagination.pageSize,
      计算属性: queryParams.value
    })
    
    const response = await noticeApi.getNotices(queryParams.value)
    console.log('API响应:', response) // 调试日志
    
    // 处理响应数据 - 修复数据解析逻辑
    let data = response
    if (response.data) {
      data = response.data
    }
    
    // 确保正确解析分页数据结构
    if (Array.isArray(data)) {
      // 如果data直接是数组，说明是旧格式
      notices.value = data
      total.value = response.total || data.length
    } else if (data.list || data.items) {
      // 如果有list或items字段
      notices.value = data.list || data.items
      total.value = data.total || notices.value.length
    } else {
      // 其他情况
      notices.value = []
      total.value = 0
    }
    
    // 同步分页信息
    if (response.page) {
      pagination.page = response.page
    }
    if (response.pageSize) {
      pagination.pageSize = response.pageSize
    }
    if (response.total) {
      total.value = response.total
    }
    
    console.log('解析后的数据:', {
      列表长度: notices.value.length,
      总数: total.value,
      当前页: pagination.page,
      页大小: pagination.pageSize,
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
  pagination.page = 1
  console.log('搜索 - 重置页码为1')
  getNotices()
}

// 重置
const handleReset = () => {
  Object.keys(searchParams).forEach(key => {
    searchParams[key] = ''
  })
  dateRange.value = []
  pagination.page = 1
  console.log('重置 - 清空搜索条件，重置页码为1')
  getNotices()
}

// 分页变化
const handlePageChange = (newPage) => {
  console.log('页码变化:', pagination.page, '->', newPage)
  pagination.page = newPage
  getNotices()
}

const handleSizeChange = (newSize) => {
  console.log('页大小变化:', pagination.pageSize, '->', newSize)
  pagination.pageSize = newSize
  pagination.page = 1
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
})
</script>

<style scoped>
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
</style> 