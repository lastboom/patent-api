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
    <div v-else class="macos-card">
      <div class="macos-card-header">
        <el-button @click="$router.go(-1)" :icon="ArrowLeft" circle class="back-button" />
        <el-icon><Document /></el-icon>
        <span>{{ notice.notice_type || '通知书详情' }}</span>
      </div>

      <div class="macos-card-body">
        <!-- 基本信息 -->
        <div class="info-section">
          <h3 class="section-title">
            <el-icon><InfoFilled /></el-icon>
            基本信息
          </h3>
          <el-descriptions :column="2" border class="macos-descriptions">
            <el-descriptions-item label="通知书编号">{{ notice.notice_number }}</el-descriptions-item>
            <el-descriptions-item label="通知书名称">{{ notice.notice_type }}</el-descriptions-item>
            <el-descriptions-item label="发明名称">{{ notice.invention_title }}</el-descriptions-item>
            <el-descriptions-item label="申请编号">{{ notice.application_number }}</el-descriptions-item>
            <el-descriptions-item label="发文日期">{{ formatDate(notice.issue_date) }}</el-descriptions-item>
            <el-descriptions-item label="答复日期">{{ formatDate(notice.reply_date) }}</el-descriptions-item>
            <el-descriptions-item label="通知书ID">{{ notice.tongzhisid }}</el-descriptions-item>
            <el-descriptions-item label="内部编号">{{ notice.internal_number || '-' }}</el-descriptions-item>
            <el-descriptions-item label="下载日期">{{ notice.download_date || '-' }}</el-descriptions-item>
            <el-descriptions-item label="下载次数">{{ notice.download_count || '0' }}</el-descriptions-item>
            <el-descriptions-item label="导出状态">{{ notice.export_status || '-' }}</el-descriptions-item>
            <el-descriptions-item label="状态">
              <el-tag :type="getStatusType(notice.status)" class="macos-tag">
                {{ notice.status || '待处理' }}
              </el-tag>
            </el-descriptions-item>
            <el-descriptions-item label="创建时间">{{ formatDate(notice.created_at) }}</el-descriptions-item>
            <el-descriptions-item label="更新时间">{{ formatDate(notice.updated_at) }}</el-descriptions-item>
          </el-descriptions>
        </div>

        <!-- 附件列表 -->
        <div class="attachments-section">
          <h3 class="section-title">
            <el-icon><Paperclip /></el-icon>
            附件列表 (共{{ attachments.length }}个)
          </h3>
          
          <!-- 图片文件直接预览 -->
          <div v-if="imageAttachments.length > 0" class="image-attachments-section">
            <h4 class="subsection-title">📷 图片文件预览</h4>
            <div class="attachment-images-preview">
              <div 
                v-for="(attachment, index) in imageAttachments" 
                :key="index"
                class="image-preview-item"
              >
                <img 
                  :src="attachment.previewUrl" 
                  :alt="attachment.filename"
                  class="preview-image"
                  @click="openImageModal(attachment)"
                />
                <div class="image-info">
                  <div class="filename">{{ attachment.filename }}</div>
                  <div class="file-size">{{ formatFileSize(attachment.size) }}</div>
                </div>
              </div>
            </div>
          </div>

          <!-- PDF文件预览 -->
          <div v-if="pdfAttachments.length > 0" class="pdf-attachments-section">
            <h4 class="subsection-title">📄 PDF文件预览</h4>
            <div class="pdf-preview-list">
              <div 
                v-for="(attachment, index) in pdfAttachments" 
                :key="index"
                class="pdf-preview-item"
              >
                <div class="pdf-icon">
                  <el-icon><Document /></el-icon>
                </div>
                <div class="pdf-info">
                  <div class="filename">{{ attachment.filename }}</div>
                  <div class="file-size">{{ formatFileSize(attachment.size) }}</div>
                </div>
                <div class="pdf-actions">
                  <el-button type="primary" size="small" @click="openPdfModal(attachment)">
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

          <!-- 其他文件 -->
          <div v-if="otherAttachments.length > 0" class="other-attachments-section">
            <h4 class="subsection-title">📁 其他文件</h4>
            <div class="other-files-list">
              <div 
                v-for="(attachment, index) in otherAttachments" 
                :key="index"
                class="other-file-item"
              >
                <div class="file-icon">
                  <el-icon><Document /></el-icon>
                </div>
                <div class="file-info">
                  <div class="filename">{{ attachment.filename }}</div>
                  <div class="file-size">{{ formatFileSize(attachment.size) }}</div>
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
            <el-empty description="暂无附件" />
          </div>
        </div>
      </div>
    </div>

    <!-- 图片预览模态框 -->
    <el-dialog v-model="imageModalVisible" :title="currentImage?.filename" width="80%" class="image-modal">
      <div class="modal-image-container">
        <img :src="currentImage?.previewUrl" :alt="currentImage?.filename" class="modal-image" />
      </div>
    </el-dialog>

    <!-- PDF预览模态框 -->
    <el-dialog v-model="pdfModalVisible" :title="currentPdf?.filename" width="90%" class="pdf-modal">
      <div class="modal-pdf-container">
        <iframe :src="currentPdf?.previewUrl" class="modal-pdf"></iframe>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
console.log('=== NoticeDetail.vue 组件开始加载 ===')

import { ref, onMounted, computed, onUnmounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { noticeApi } from '@/services/api'
import { ArrowLeft, View, Download, Document, InfoFilled, FolderOpened, Paperclip, Loading, Warning } from '@element-plus/icons-vue'

console.log('=== NoticeDetail.vue imports完成 ===')

const route = useRoute()
console.log('=== NoticeDetail.vue route对象:', route)

const loading = ref(false)
const notice = ref(null)
const attachments = ref([])
const previewVisible = ref(false)
const previewUrl = ref('')
const dialogPreviewHeight = ref('600px')
const imageModalVisible = ref(false)
const pdfModalVisible = ref(false)
const currentImage = ref(null)
const currentPdf = ref(null)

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
    previewUrl.value = `/api/files/serve?path=${encodeURIComponent(filePath)}&convert=png`
    console.log('TIF文件预览URL:', previewUrl.value)
  } else if (ext === '.pdf') {
    // PDF文件直接预览
    previewUrl.value = `/api/files/serve?path=${encodeURIComponent(filePath)}`
    console.log('PDF文件预览URL:', previewUrl.value)
  } else if (['.jpg', '.jpeg', '.png', '.gif', '.bmp'].includes(ext)) {
    // 图片文件直接预览
    previewUrl.value = `/api/files/serve?path=${encodeURIComponent(filePath)}`
    console.log('图片文件预览URL:', previewUrl.value)
  } else {
    // 对于其他文件类型，也尝试直接预览
    console.warn('未知文件类型，尝试直接预览:', ext)
    previewUrl.value = `/api/files/serve?path=${encodeURIComponent(filePath)}`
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
  link.href = `/api/files/serve?path=${encodeURIComponent(filePath)}&disposition=attachment`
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

// 打开PDF模态框
const openPdfModal = (attachment) => {
  currentPdf.value = {
    filename: attachment.filename || attachment.file_name,
    previewUrl: attachment.previewUrl || getAttachmentPreviewUrl(attachment)
  }
  pdfModalVisible.value = true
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
  
  // 构建预览URL - 使用统一的文件服务接口
  const baseUrl = `/api/files/serve?path=${encodeURIComponent(filePath)}`
  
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
  padding: 20px;
  background: #f5f7fa;
  min-height: 100vh;
}

.loading-container,
.error-container {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 300px; /* 确保有足够的空间显示卡片 */
}

.loading-card,
.error-card {
  width: 400px; /* 固定卡片宽度 */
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

.back-button {
  margin-right: 8px;
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.back-button:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.info-section {
  margin-bottom: 32px;
}

.section-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0 0 16px 0;
  padding: 12px 16px;
  background: linear-gradient(135deg, rgba(102, 126, 234, 0.1) 0%, rgba(118, 75, 162, 0.1) 100%);
  border-radius: 12px;
  color: #2c3e50;
  font-size: 16px;
  font-weight: 600;
}

.section-title .el-icon {
  color: #667eea;
  font-size: 18px;
}

.subsection-title {
  margin: 0 0 16px 0;
  padding: 8px 12px;
  background: rgba(248, 249, 250, 0.8);
  border-radius: 8px;
  color: #2c3e50;
  font-size: 14px;
  font-weight: 500;
}

.macos-descriptions {
  background: rgba(255, 255, 255, 0.9);
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
}

.macos-tag {
  border-radius: 8px;
  font-weight: 500;
  padding: 4px 12px;
}

.attachments-section {
  margin-top: 32px;
}

.image-attachments-section {
  margin-bottom: 24px;
}

.attachment-images-preview {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
  margin-top: 16px;
}

.image-preview-item {
  background: rgba(255, 255, 255, 0.9);
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.image-preview-item:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.15);
}

.preview-image {
  width: 100%;
  height: 150px;
  object-fit: cover;
  cursor: pointer;
  transition: transform 0.3s ease;
}

.preview-image:hover {
  transform: scale(1.05);
}

.image-info {
  padding: 12px;
}

.filename {
  font-size: 14px;
  font-weight: 500;
  color: #2c3e50;
  margin-bottom: 4px;
  word-break: break-all;
}

.file-size {
  font-size: 12px;
  color: #7f8c8d;
}

.pdf-attachments-section,
.other-attachments-section {
  margin-bottom: 24px;
}

.pdf-preview-list,
.other-files-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
  margin-top: 16px;
}

.pdf-preview-item,
.other-file-item {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 16px;
  background: rgba(255, 255, 255, 0.9);
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
  transition: all 0.3s ease;
}

.pdf-preview-item:hover,
.other-file-item:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
}

.pdf-icon,
.file-icon {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  font-size: 20px;
}

.pdf-info,
.file-info {
  flex: 1;
}

.pdf-actions,
.file-actions {
  display: flex;
  gap: 8px;
}

.empty-attachments {
  text-align: center;
  padding: 40px;
  color: #7f8c8d;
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
</style> 