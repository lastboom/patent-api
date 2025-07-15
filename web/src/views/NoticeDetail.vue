<template>
  <div class="macos-page">
    <!-- 加载状态 -->
    <div v-if="loading" class="loading-container">
      <el-card class="loading-card">
        <div class="loading-content">
          <el-icon class="loading-icon"><Loading /></el-icon>
          <p>正在加载通知书详情...</p>
        </div>
      </el-card>
    </div>
    
    <!-- 错误状态 -->
    <div v-else-if="!notice" class="error-container">
      <el-card class="error-card">
        <div class="error-content">
          <el-icon class="error-icon"><Warning /></el-icon>
          <p>未找到通知书信息</p>
          <el-button @click="$router.go(-1)" type="primary">返回列表</el-button>
        </div>
      </el-card>
    </div>
    
    <!-- 正常内容 -->
    <div v-else class="notice-detail-container">
      <!-- 头部区域 -->
      <div class="detail-header">
        <div class="header-left">
          <el-button @click="$router.go(-1)" :icon="ArrowLeft" circle class="back-button" />
          <div class="header-info">
            <h1 class="notice-title">{{ notice.notice_type || '通知书详情' }}</h1>
            <div class="notice-meta">
              <span class="meta-item">
                <el-icon><Calendar /></el-icon>
                {{ formatDate(notice.issue_date) }}
              </span>
              <span class="meta-item">
                <el-icon><Clock /></el-icon>
                {{ formatDate(notice.created_at) }}
              </span>
              <el-tag :type="getStatusType(notice.status)" class="status-tag">
                {{ notice.status || '待处理' }}
              </el-tag>
            </div>
          </div>
        </div>
        <div class="header-actions">
          <el-button type="primary" :icon="View" size="small" @click="openPreview">预览</el-button>
          <el-button type="success" :icon="Edit" size="small">编辑</el-button>
          <el-button type="info" :icon="Download" size="small">导出</el-button>
        </div>
      </div>

      <!-- 主要内容区域 -->
      <div class="detail-content">
        <!-- 基本信息卡片 -->
        <div class="info-card">
          <div class="card-header">
            <el-icon class="card-icon"><InfoFilled /></el-icon>
            <span class="card-title">基本信息</span>
          </div>
          <div class="info-grid">
            <div class="info-item">
              <label>通知书编号</label>
              <span class="info-value">{{ notice.notice_number || '-' }}</span>
            </div>
            <div class="info-item">
              <label>申请编号</label>
              <span class="info-value">{{ notice.application_number || '-' }}</span>
            </div>
            <div class="info-item">
              <label>发明名称</label>
              <span class="info-value invention-title">{{ notice.invention_title || '-' }}</span>
            </div>
            <div class="info-item">
              <label>通知书类型</label>
              <span class="info-value">{{ notice.notice_type || '-' }}</span>
            </div>
            <div class="info-item">
              <label>发文日期</label>
              <span class="info-value">{{ formatDate(notice.issue_date) }}</span>
            </div>
            <div class="info-item">
              <label>答复日期</label>
              <span class="info-value">{{ formatDate(notice.reply_date) }}</span>
            </div>
            <div class="info-item">
              <label>通知书ID</label>
              <span class="info-value">{{ notice.tongzhisid || '-' }}</span>
            </div>
            <div class="info-item">
              <label>内部编号</label>
              <span class="info-value">{{ notice.internal_number || '-' }}</span>
            </div>
            <div class="info-item">
              <label>下载次数</label>
              <span class="info-value">{{ notice.download_count || '0' }}</span>
            </div>
            <div class="info-item">
              <label>导出状态</label>
              <span class="info-value">{{ notice.export_status || '-' }}</span>
            </div>
            <div class="info-item">
              <label>更新时间</label>
              <span class="info-value">{{ formatDate(notice.updated_at) }}</span>
            </div>
          </div>
        </div>

        <!-- 附件信息卡片 -->
        <div class="attachments-card">
          <div class="card-header">
            <div class="card-header-left">
              <el-icon class="card-icon"><Paperclip /></el-icon>
              <span class="card-title">附件列表</span>
            </div>
            <div class="card-header-right">
              <div class="attachment-summary">
                <span class="summary-item">
                  <el-icon><Picture /></el-icon>
                  {{ imageAttachments.length }}
                </span>
                <span class="summary-item">
                  <el-icon><Document /></el-icon>
                  {{ pdfAttachments.length }}
                </span>
                <span class="summary-item">
                  <el-icon><Folder /></el-icon>
                  {{ otherAttachments.length }}
                </span>
              </div>
              <el-button 
                v-if="attachments.length > 0" 
                type="primary" 
                size="small" 
                :icon="View" 
                @click="openPreview"
              >
                预览全部
              </el-button>
            </div>
          </div>
          
          <!-- 附件内容 -->
          <div class="attachments-content">
            <!-- 图片文件预览 -->
            <div v-if="imageAttachments.length > 0" class="attachment-section">
              <h4 class="section-subtitle">
                <el-icon><Picture /></el-icon>
                图片文件 ({{ imageAttachments.length }})
              </h4>
              <div class="image-gallery">
                <div 
                  v-for="(attachment, index) in imageAttachments" 
                  :key="index"
                  class="image-item"
                  @click="openImageModal(attachment)"
                >
                  <div class="image-wrapper">
                    <img 
                      :src="attachment.previewUrl" 
                      :alt="attachment.filename"
                      class="preview-image"
                    />
                    <div class="image-overlay">
                      <el-icon class="preview-icon"><View /></el-icon>
                    </div>
                  </div>
                  <div class="image-info">
                    <span class="filename">{{ attachment.filename }}</span>
                    <span class="file-size">{{ formatFileSize(attachment.size) }}</span>
                  </div>
                </div>
              </div>
            </div>

            <!-- PDF文件列表 -->
            <div v-if="pdfAttachments.length > 0" class="attachment-section">
              <h4 class="section-subtitle">
                <el-icon><Document /></el-icon>
                PDF文件 ({{ pdfAttachments.length }})
              </h4>
              <div class="file-list">
                <div 
                  v-for="(attachment, index) in pdfAttachments" 
                  :key="index"
                  class="file-item"
                >
                  <div class="file-icon pdf-icon">
                    <el-icon><Document /></el-icon>
                  </div>
                  <div class="file-info">
                    <span class="filename">{{ attachment.filename }}</span>
                    <span class="file-size">{{ formatFileSize(attachment.size) }}</span>
                  </div>
                  <div class="file-actions">
                    <el-button type="primary" size="small" @click="openPreview">
                      <el-icon><View /></el-icon>
                      预览
                    </el-button>
                    <el-button size="small" @click="downloadFile(attachment)">
                      <el-icon><Download /></el-icon>
                      下载
                    </el-button>
                  </div>
                </div>
              </div>
            </div>

            <!-- 其他文件列表 -->
            <div v-if="otherAttachments.length > 0" class="attachment-section">
              <h4 class="section-subtitle">
                <el-icon><Folder /></el-icon>
                其他文件 ({{ otherAttachments.length }})
              </h4>
              <div class="file-list">
                <div 
                  v-for="(attachment, index) in otherAttachments" 
                  :key="index"
                  class="file-item"
                >
                  <div class="file-icon other-icon">
                    <el-icon><Document /></el-icon>
                  </div>
                  <div class="file-info">
                    <span class="filename">{{ attachment.filename }}</span>
                    <span class="file-size">{{ formatFileSize(attachment.size) }}</span>
                  </div>
                  <div class="file-actions">
                    <el-button size="small" @click="downloadFile(attachment)">
                      <el-icon><Download /></el-icon>
                      下载
                    </el-button>
                  </div>
                </div>
              </div>
            </div>

            <!-- 无附件状态 -->
            <div v-if="attachments.length === 0" class="empty-attachments">
              <el-empty description="暂无附件">
                <template #image>
                  <el-icon class="empty-icon"><Document /></el-icon>
                </template>
              </el-empty>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 图片预览模态框 -->
    <el-dialog 
      v-model="imageModalVisible" 
      :title="currentImage?.filename" 
      width="80%" 
      class="image-modal"
      :show-close="true"
    >
      <div class="modal-image-container">
        <img :src="currentImage?.previewUrl" :alt="currentImage?.filename" class="modal-image" />
      </div>
    </el-dialog>

    <!-- PDF预览模态框 -->
    <el-dialog 
      v-model="pdfModalVisible" 
      :title="currentPdf?.filename" 
      width="90%" 
      class="pdf-modal"
      :show-close="true"
    >
      <div class="modal-pdf-container">
        <iframe :src="currentPdf?.previewUrl" class="modal-pdf"></iframe>
      </div>
    </el-dialog>

    <!-- 通知书预览组件 -->
    <NoticePreview 
      v-model:visible="previewVisible" 
      :preview-data="previewData" 
      @closed="handlePreviewClosed"
    />
  </div>
</template>

<script setup>
console.log('=== NoticeDetail.vue 组件开始加载 ===')

import { ref, onMounted, computed, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { noticeApi } from '@/services/api'
import { ArrowLeft, View, Download, Document, InfoFilled, FolderOpened, Paperclip, Loading, Warning, Calendar, Clock, Edit, Picture, Folder } from '@element-plus/icons-vue'
import { NoticePreview } from '@/components'
import { useNoticePreview } from '@/composables/useNoticePreview'

console.log('=== NoticeDetail.vue imports完成 ===')

const route = useRoute()
console.log('=== NoticeDetail.vue route对象:', route)

// 使用预览组合式函数
const { 
  visible: previewVisible, 
  previewData, 
  openPreviewFromAttachments,
  handleDialogClose: handlePreviewClosed
} = useNoticePreview()

const loading = ref(false)
const notice = ref(null)
const attachments = ref([])
const previewUrl = ref('')
const dialogPreviewHeight = ref('600px')
const imageModalVisible = ref(false)
const currentImage = ref(null)

// 计算预览对话框的合适高度
const calculateDialogHeight = () => {
  const windowHeight = window.innerHeight
  const dialogPadding = 120 // 对话框标题栏、边距等
  const buttonHeight = 60 // 底部按钮区域
  
  // 计算可用的高度
  const availableHeight = windowHeight - dialogPadding - buttonHeight
  
  // 设置预览高度（最小400px，最大不超过可用高度的80%）
  const previewHeight = Math.max(400, Math.min(availableHeight * 0.8, windowHeight * 0.7))
  
  dialogPreviewHeight.value = `${previewHeight}px`
}

// 计算属性：筛选图片附件
const imageAttachments = computed(() => {
  if (!attachments.value || !Array.isArray(attachments.value)) {
    return []
  }
  return attachments.value.filter(attachment => {
    if (!attachment || !attachment.file_type) {
      return false
    }
    let ext = (attachment.file_type || '').toLowerCase()
    
    // 如果没有点号，添加点号
    if (ext && !ext.startsWith('.')) {
      ext = '.' + ext
    }
    
    return ['.tif', '.tiff', '.jpg', '.jpeg', '.png', '.gif', '.bmp'].includes(ext)
  })
})

// 计算属性：筛选PDF附件
const pdfAttachments = computed(() => {
  if (!attachments.value || !Array.isArray(attachments.value)) {
    return []
  }
  return attachments.value.filter(attachment => {
    if (!attachment || !attachment.file_type) {
      return false
    }
    let ext = (attachment.file_type || '').toLowerCase()
    
    // 如果没有点号，添加点号
    if (ext && !ext.startsWith('.')) {
      ext = '.' + ext
    }
    
    return ext === '.pdf'
  })
})

// 计算属性：筛选其他附件
const otherAttachments = computed(() => {
  if (!attachments.value || !Array.isArray(attachments.value)) {
    return []
  }
  return attachments.value.filter(attachment => {
    if (!attachment || !attachment.file_type) {
      return false
    }
    let ext = (attachment.file_type || '').toLowerCase()
    
    // 如果没有点号，添加点号
    if (ext && !ext.startsWith('.')) {
      ext = '.' + ext
    }
    
    const imageExts = ['.tif', '.tiff', '.jpg', '.jpeg', '.png', '.gif', '.bmp']
    const pdfExts = ['.pdf']
    
    return !imageExts.includes(ext) && !pdfExts.includes(ext)
  })
})

// 获取通知书详情
const getNoticeDetail = async () => {
  console.log('开始获取通知书详情, 路由参数:', route.params.id)
  
  // 清空之前的数据
  notice.value = null
  attachments.value = []
  
  loading.value = true
  try {
    const response = await noticeApi.getNoticeDetail(route.params.id)
    console.log('详情API完整响应:', response) // 调试日志
    
    // 处理不同的响应格式
    let data = response
    if (response.data) {
      data = response.data
    }
    
    console.log('处理后的data:', data) // 调试日志
    
    // 确保正确获取通知书和附件数据
    if (data.notice) {
      notice.value = data.notice
      console.log('通知书数据:', notice.value)
    } else {
      console.warn('未找到notice字段，使用原始数据')
      notice.value = data
    }
    
    if (data.attachments) {
      // 标准化附件数据格式
      attachments.value = data.attachments.map(attachment => ({
        ...attachment,
        filename: attachment.file_name || attachment.filename,
        size: attachment.file_size || attachment.size,
        previewUrl: getAttachmentPreviewUrl(attachment)
      }))
      console.log('附件数据:', attachments.value)
    } else {
      console.warn('未找到attachments字段')
      attachments.value = []
    }
    
    // 验证关键字段
    console.log('关键字段检查:', {
      notice_number: notice.value?.notice_number,
      notice_type: notice.value?.notice_type,
      invention_title: notice.value?.invention_title,
      attachments_count: attachments.value?.length
    })
    
  } catch (error) {
    console.error('获取通知书详情失败:', error)
    ElMessage.error('获取通知书详情失败')
    
    // 确保在出错时也有一些显示内容
    notice.value = {
      notice_number: '加载失败',
      notice_type: '数据加载失败',
      invention_title: '请刷新页面重试',
      error: true
    }
  } finally {
    loading.value = false
  }
}

// 预览文件
const previewFile = (attachment) => {
  console.log('预览文件:', attachment)
  
  const filePath = attachment.file_path || attachment.relative_path
  if (!filePath) {
    console.error('文件路径不存在:', attachment)
    ElMessage.warning('文件路径不存在')
    return
  }
  
  // 处理文件类型：可能是 "PDF" 或 ".pdf" 格式
  let ext = (attachment.file_type || '').toLowerCase()
  
  // 如果没有点号，添加点号
  if (ext && !ext.startsWith('.')) {
    ext = '.' + ext
  }
  
  console.log('文件扩展名:', ext, '原始类型:', attachment.file_type, '文件路径:', filePath)
  
  // 构建预览URL
  if (ext === '.tif' || ext === '.tiff') {
    // TIF文件转换为PNG预览
    previewUrl.value = `/api/notice/file/?path=${encodeURIComponent(filePath)}&convert=png`
    console.log('TIF文件预览URL:', previewUrl.value)
  } else if (ext === '.pdf') {
    // PDF文件直接预览
    previewUrl.value = `/api/notice/file/?path=${encodeURIComponent(filePath)}`
    console.log('PDF文件预览URL:', previewUrl.value)
  } else if (['.jpg', '.jpeg', '.png', '.gif', '.bmp'].includes(ext)) {
    // 图片文件直接预览
    previewUrl.value = `/api/notice/file/?path=${encodeURIComponent(filePath)}`
    console.log('图片文件预览URL:', previewUrl.value)
  } else {
    // 对于其他文件类型，也尝试直接预览
    console.warn('未知文件类型，尝试直接预览:', ext)
    previewUrl.value = `/api/notice/file/?path=${encodeURIComponent(filePath)}`
    console.log('其他文件预览URL:', previewUrl.value)
  }
  
  previewVisible.value = true
  
  // 重新计算预览高度
  setTimeout(() => {
    calculateDialogHeight()
  }, 100)
}

// 下载文件
const downloadFile = (attachment) => {
  const filePath = attachment.file_path || attachment.relative_path
  if (!filePath) {
    ElMessage.warning('文件路径不存在')
    return
  }
  
  // 创建下载链接
  const link = document.createElement('a')
  link.href = `/api/notice/file/?path=${encodeURIComponent(filePath)}&disposition=attachment`
  link.download = attachment.filename || attachment.file_name || 'download'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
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

// 打开图片模态框
const openImageModal = (attachment) => {
  currentImage.value = {
    filename: attachment.filename || attachment.file_name,
    previewUrl: attachment.previewUrl || getAttachmentPreviewUrl(attachment)
  }
  imageModalVisible.value = true
}

// 统一的预览方法
const openPreview = () => {
  if (!notice.value || !attachments.value || attachments.value.length === 0) {
    ElMessage.warning('暂无附件可预览')
    return
  }
  
  // 使用openPreviewFromAttachments方法
  openPreviewFromAttachments(notice.value, attachments.value)
}

// 格式化文件大小
const formatFileSize = (size) => {
  if (!size || size === 0) return '0 B'
  
  const units = ['B', 'KB', 'MB', 'GB']
  let index = 0
  let fileSize = parseInt(size)
  
  while (fileSize >= 1024 && index < units.length - 1) {
    fileSize /= 1024
    index++
  }
  
  return `${fileSize.toFixed(1)} ${units[index]}`
}

// 格式化日期
const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  
  try {
    const date = new Date(dateStr)
    if (isNaN(date.getTime())) return dateStr // 如果无法解析，返回原字符串
    
    return date.toLocaleDateString('zh-CN', {
      year: 'numeric',
      month: '2-digit',
      day: '2-digit'
    })
  } catch (error) {
    return dateStr
  }
}

// 获取附件预览URL
const getAttachmentPreviewUrl = (attachment) => {
  const filePath = attachment.file_path || attachment.relative_path
  if (!filePath) {
    return ''
  }
  
  // 处理文件类型
  let ext = (attachment.file_type || '').toLowerCase()
  if (ext && !ext.startsWith('.')) {
    ext = '.' + ext
  }
  
  // 构建预览URL - 使用正确的后端路由
  const baseUrl = `/api/notice/file/?path=${encodeURIComponent(filePath)}`
  
  // 对于TIF文件，添加转换参数
  if (ext === '.tif' || ext === '.tiff') {
    return `${baseUrl}&convert=png`
  }
  
  return baseUrl
}

// 处理图片加载错误
const handleImageError = (event) => {
  console.error('图片加载失败:', event.target.src)
  event.target.style.display = 'none'
}

// 处理预览错误
const handlePreviewError = (event) => {
  console.error('预览失败:', event.target.src)
  ElMessage.error('文件预览失败，请尝试下载后查看')
}

onMounted(() => {
  console.log('=== NoticeDetail onMounted ===')
  console.log('route.params:', route.params)
  console.log('route.params.id:', route.params.id)
  console.log('route.fullPath:', route.fullPath)
  
  if (route.params.id) {
    getNoticeDetail()
  } else {
    console.error('路由参数 id 不存在!')
  }
  
  // 初始化预览高度
  calculateDialogHeight()
  
  // 监听窗口大小变化
  window.addEventListener('resize', calculateDialogHeight)
})

// 监听路由参数变化，当从一个详情页跳转到另一个详情页时重新加载数据
watch(() => route.params.id, (newId, oldId) => {
  if (newId && newId !== oldId) {
    console.log('路由参数变化:', { newId, oldId })
    getNoticeDetail()
  }
}, { immediate: false })

// 也监听整个路由对象的变化，确保能捕获到所有路由变化
watch(() => route.fullPath, (newPath, oldPath) => {
  if (newPath !== oldPath && newPath.includes('/notices/')) {
    console.log('路由路径变化:', { newPath, oldPath })
    // 确保路由参数存在
    if (route.params.id) {
      getNoticeDetail()
    }
  }
}, { immediate: false })

// 在组件卸载时清理事件监听器
onUnmounted(() => {
  window.removeEventListener('resize', calculateDialogHeight)
})
</script>

<style scoped>
/* macOS风格样式 */
.macos-page {
  padding: 16px;
  background: #f5f7fa;
  min-height: 100vh;
}

.loading-container,
.error-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 400px;
}

.loading-card,
.error-card {
  width: 400px;
  text-align: center;
  padding: 40px 20px;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.loading-content,
.error-content {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 15px;
}

.loading-icon,
.error-icon {
  font-size: 48px;
  color: #667eea;
}

.loading-content p,
.error-content p {
  color: #2c3e50;
  font-size: 16px;
}

/* 详情页容器 */
.notice-detail-container {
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

.notice-detail-container:hover {
  transform: translateY(-2px);
  box-shadow: 0 12px 48px rgba(0, 0, 0, 0.15);
}

/* 头部区域 */
.detail-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px;
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.8) 0%, rgba(248, 249, 250, 0.8) 100%);
  font-weight: 600;
  color: #2c3e50;
  font-size: 16px;
}

.header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}

.header-info {
  display: flex;
  flex-direction: column;
}

.notice-title {
  font-size: 24px;
  font-weight: 700;
  color: #2c3e50;
  margin: 0 0 8px 0;
  line-height: 1.2;
}

.notice-meta {
  display: flex;
  align-items: center;
  gap: 16px;
  font-size: 14px;
  color: #7f8c8d;
}

.meta-item {
  display: flex;
  align-items: center;
  gap: 4px;
}

.status-tag {
  border-radius: 8px;
  font-weight: 500;
  padding: 4px 12px;
}

.header-actions {
  display: flex;
  gap: 12px;
}

.back-button {
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.back-button:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

/* 主要内容区域 */
.detail-content {
  padding: 24px;
  background: rgba(255, 255, 255, 0.6);
  flex-grow: 1;
}

/* 卡片样式 */
.info-card,
.attachments-card {
  background: rgba(255, 255, 255, 0.9);
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
  margin-bottom: 24px;
  border: 1px solid rgba(0, 0, 0, 0.05);
}

.card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 16px 20px;
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
  background: linear-gradient(135deg, rgba(102, 126, 234, 0.1) 0%, rgba(118, 75, 162, 0.1) 100%);
  color: #2c3e50;
  font-size: 16px;
  font-weight: 600;
}

.card-header-left {
  display: flex;
  align-items: center;
  gap: 8px;
}

.card-header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.card-icon {
  color: #667eea;
  font-size: 18px;
  margin-right: 8px;
}

.card-title {
  flex: 1;
}

.attachment-summary {
  display: flex;
  gap: 16px;
  font-size: 14px;
  color: #7f8c8d;
}

.summary-item {
  display: flex;
  align-items: center;
  gap: 4px;
}

/* 基本信息网格 */
.info-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(280px, 1fr));
  gap: 20px;
  padding: 20px;
}

.info-item {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.info-item label {
  font-size: 13px;
  color: #7f8c8d;
  font-weight: 500;
}

.info-value {
  font-size: 15px;
  font-weight: 500;
  color: #2c3e50;
  word-break: break-all;
  line-height: 1.4;
}

.invention-title {
  font-style: italic;
  color: #34495e;
  font-weight: 600;
}

/* 附件内容 */
.attachments-content {
  padding: 20px;
}

.attachment-section {
  margin-bottom: 32px;
}

.attachment-section:last-child {
  margin-bottom: 0;
}

.section-subtitle {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 16px 0;
  padding: 8px 12px;
  background: rgba(248, 249, 250, 0.8);
  border-radius: 8px;
  color: #2c3e50;
  font-size: 14px;
  font-weight: 500;
}

/* 图片画廊 */
.image-gallery {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(160px, 1fr));
  gap: 16px;
}

.image-item {
  position: relative;
  cursor: pointer;
  border-radius: 12px;
  overflow: hidden;
  background: rgba(255, 255, 255, 0.9);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.image-item:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.15);
}

.image-wrapper {
  position: relative;
  width: 100%;
  height: 120px;
  overflow: hidden;
}

.preview-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: transform 0.3s ease;
}

.image-item:hover .preview-image {
  transform: scale(1.05);
}

.image-overlay {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  opacity: 0;
  transition: opacity 0.3s ease;
}

.image-item:hover .image-overlay {
  opacity: 1;
}

.preview-icon {
  font-size: 36px;
  color: white;
}

.image-info {
  padding: 12px;
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: rgba(0, 0, 0, 0.6);
  color: white;
  position: absolute;
  bottom: 0;
  left: 0;
  width: 100%;
  box-sizing: border-box;
}

.filename {
  font-size: 13px;
  font-weight: 500;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

.file-size {
  font-size: 11px;
  font-weight: 400;
  color: rgba(255, 255, 255, 0.8);
}

/* 文件列表 */
.file-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}

.file-item {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 16px;
  background: rgba(255, 255, 255, 0.9);
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
  transition: all 0.3s ease;
  border: 1px solid rgba(0, 0, 0, 0.05);
}

.file-item:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
}

.file-icon {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: white;
  font-size: 20px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.pdf-icon {
  background: linear-gradient(135deg, #45b649 0%, #3498db 100%);
}

.other-icon {
  background: linear-gradient(135deg, #e74c3c 0%, #c0392b 100%);
}

.file-info {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.file-info .filename {
  font-size: 14px;
  font-weight: 500;
  color: #2c3e50;
  word-break: break-all;
}

.file-info .file-size {
  font-size: 12px;
  color: #7f8c8d;
}

.file-actions {
  display: flex;
  gap: 8px;
}

/* 空状态 */
.empty-attachments {
  text-align: center;
  padding: 40px;
  color: #7f8c8d;
}

.empty-icon {
  font-size: 60px;
  color: #bdc3c7;
}

/* 模态框样式 */
.image-modal .el-dialog__body {
  padding: 0;
}

.modal-image-container {
  display: flex;
  justify-content: center;
  align-items: center;
  background: #f5f7fa;
  border-radius: 8px;
  padding: 20px;
  min-height: 400px;
}

.modal-image {
  max-width: 100%;
  max-height: 70vh;
  object-fit: contain;
  border-radius: 8px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.1);
}

.pdf-modal .el-dialog__body {
  padding: 0;
}

.modal-pdf-container {
  height: 70vh;
  border-radius: 8px;
  overflow: hidden;
}

.modal-pdf {
  width: 100%;
  height: 100%;
  border: none;
  border-radius: 8px;
}

/* 按钮样式 */
.el-button {
  border-radius: 8px;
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
  transform: translateY(-1px);
  box-shadow: 0 6px 20px rgba(102, 126, 234, 0.4);
}

.el-button--success {
  background: linear-gradient(135deg, #45b649 0%, #3498db 100%);
  border: none;
  color: white;
  box-shadow: 0 4px 16px rgba(69, 182, 73, 0.3);
}

.el-button--success:hover {
  transform: translateY(-1px);
  box-shadow: 0 6px 20px rgba(69, 182, 73, 0.4);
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

/* 响应式设计 */
@media (max-width: 1024px) {
  .info-grid {
    grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
    gap: 16px;
  }
  
  .image-gallery {
    grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
    gap: 12px;
  }
}

@media (max-width: 768px) {
  .macos-page {
    padding: 12px;
  }
  
  .detail-header {
    flex-direction: column;
    gap: 16px;
    padding: 16px;
  }
  
  .header-left {
    width: 100%;
    justify-content: flex-start;
  }
  
  .header-actions {
    width: 100%;
    justify-content: center;
  }
  
  .notice-title {
    font-size: 20px;
  }
  
  .notice-meta {
    flex-direction: column;
    gap: 8px;
    align-items: flex-start;
  }
  
  .detail-content {
    padding: 16px;
  }
  
  .info-grid {
    grid-template-columns: 1fr;
    gap: 12px;
  }
  
  .image-gallery {
    grid-template-columns: repeat(auto-fill, minmax(120px, 1fr));
    gap: 8px;
  }
  
  .file-item {
    padding: 12px;
  }
  
  .file-icon {
    width: 40px;
    height: 40px;
    font-size: 18px;
  }
}

@media (max-width: 480px) {
  .attachment-summary {
    flex-direction: column;
    gap: 8px;
    align-items: flex-start;
  }
  
  .file-actions {
    flex-direction: column;
    gap: 4px;
  }
  
  .file-actions .el-button {
    width: 100%;
  }
}
</style> 