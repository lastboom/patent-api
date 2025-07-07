<template>
  <div class="notice-detail" v-loading="loading">
    <el-card v-if="notice" class="detail-card">
      <template #header>
        <div class="detail-header">
          <el-button @click="$router.go(-1)" :icon="ArrowLeft" circle />
          <h2>{{ notice.notice_type || '通知书详情' }}</h2>
        </div>
      </template>

      <!-- 基本信息 -->
      <el-descriptions title="基本信息" :column="2" border>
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
          <el-tag :type="getStatusType(notice.status)">
            {{ notice.status || '待处理' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ formatDate(notice.created_at) }}</el-descriptions-item>
        <el-descriptions-item label="更新时间">{{ formatDate(notice.updated_at) }}</el-descriptions-item>
      </el-descriptions>

      <!-- 文件路径信息 -->
      <el-descriptions title="文件路径信息" :column="1" border style="margin-top: 20px;">
        <el-descriptions-item label="ZIP文件路径">{{ notice.zip_file_path || '-' }}</el-descriptions-item>
        <el-descriptions-item label="列表XML路径">{{ notice.list_xml_path || '-' }}</el-descriptions-item>
        <el-descriptions-item label="详情XML路径">{{ notice.detail_xml_path || '-' }}</el-descriptions-item>
        <el-descriptions-item label="签名文件路径">{{ notice.signature_file_path || '-' }}</el-descriptions-item>
      </el-descriptions>

      <!-- 附件列表 -->
      <div class="attachments-section">
        <h3>附件列表 (共{{ attachments.length }}个)</h3>
        
        <!-- 图片文件直接预览 -->
        <div v-if="imageAttachments.length > 0" class="image-attachments-section">
          <h4>📷 图片文件预览</h4>
          <div class="attachment-images-preview">
            <div 
              v-for="(attachment, index) in imageAttachments" 
              :key="index"
              class="attachment-image-container"
            >
              <img 
                :src="getAttachmentPreviewUrl(attachment)" 
                :alt="attachment.file_name"
                @error="handleImageError"
                class="attachment-preview-image"
              />
              <div class="attachment-image-info">
                <span>{{ attachment.file_name }}</span>
                <el-button 
                  type="primary" 
                  size="small" 
                  @click="downloadFile(attachment)"
                >
                  下载
                </el-button>
              </div>
            </div>
          </div>
        </div>

        <!-- 完整附件表格 -->
        <el-table :data="attachments" stripe v-if="attachments.length > 0" style="margin-top: 20px;">
          <el-table-column prop="file_name" label="附件名称" />
          <el-table-column prop="file_type" label="文件类型" width="100" />
          <el-table-column prop="file_size" label="文件大小" width="120">
            <template #default="{ row }">
              {{ formatFileSize(row.file_size) }}
            </template>
          </el-table-column>
          <el-table-column prop="document_type" label="文档类型" width="120" />
          <el-table-column label="操作" width="200">
            <template #default="{ row }">
              <el-button 
                type="text" 
                @click="previewFile(row)" 
                :icon="View"
                size="small"
              >
                预览
              </el-button>
              <el-button 
                type="text" 
                @click="downloadFile(row)" 
                :icon="Download"
                size="small"
              >
                下载
              </el-button>
            </template>
          </el-table-column>
        </el-table>
        <el-empty v-else description="暂无附件" />
      </div>
    </el-card>

    <!-- 预览对话框 -->
    <el-dialog v-model="previewVisible" title="文件预览" width="80%">
      <div class="preview-container">
        <iframe 
          v-if="previewUrl" 
          :src="previewUrl" 
          width="100%" 
          height="600px"
          frameborder="0"
          style="border: none; background: white;"
        />
        <div v-else class="preview-error">
          <el-alert
            title="预览失败"
            description="该文件类型暂不支持在线预览，请下载后查看"
            type="warning"
            show-icon
          />
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { noticeApi } from '@/services/api'
import { ArrowLeft, View, Download } from '@element-plus/icons-vue'

const route = useRoute()
const loading = ref(false)
const notice = ref(null)
const attachments = ref([])
const previewVisible = ref(false)
const previewUrl = ref('')

// 计算属性：筛选图片附件
const imageAttachments = computed(() => {
  return attachments.value.filter(attachment => {
    const ext = (attachment.file_type || '').toLowerCase()
    return ['.tif', '.tiff', '.jpg', '.jpeg', '.png', '.gif', '.bmp'].includes(ext)
  })
})

// 获取通知书详情
const getNoticeDetail = async () => {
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
      attachments.value = data.attachments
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
  } finally {
    loading.value = false
  }
}

// 预览文件
const previewFile = (attachment) => {
  const filePath = attachment.file_path || attachment.relative_path
  if (!filePath) {
    ElMessage.warning('文件路径不存在')
    return
  }
  
  const ext = (attachment.file_type || '').toLowerCase()
  
  // 构建预览URL
  if (ext === '.tif' || ext === '.tiff') {
    // TIF文件转换为PNG预览
    previewUrl.value = `/api/files/serve?path=${encodeURIComponent(filePath)}&convert=png`
  } else if (ext === '.pdf') {
    // PDF文件直接预览
    previewUrl.value = `/api/files/serve?path=${encodeURIComponent(filePath)}`
  } else if (['.jpg', '.jpeg', '.png', '.gif', '.bmp'].includes(ext)) {
    // 图片文件直接预览
    previewUrl.value = `/api/files/serve?path=${encodeURIComponent(filePath)}`
  } else {
    previewUrl.value = ''
  }
  
  previewVisible.value = true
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
  link.download = attachment.file_name || 'download'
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

// 格式化文件大小
const formatFileSize = (sizeStr) => {
  if (!sizeStr) return '0 B'
  
  // 如果是字符串，尝试转换为数字
  const bytes = typeof sizeStr === 'string' ? parseInt(sizeStr) : sizeStr
  if (isNaN(bytes) || bytes === 0) return '0 B'
  
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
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
  if (!filePath) return ''
  
  const ext = (attachment.file_type || '').toLowerCase()
  if (ext === '.tif' || ext === '.tiff') {
    return `/api/files/serve?path=${encodeURIComponent(filePath)}&convert=png`
  } else {
    return `/api/files/serve?path=${encodeURIComponent(filePath)}`
  }
}

// 处理图片加载错误
const handleImageError = (event) => {
  console.error('图片加载失败:', event.target.src)
  event.target.style.display = 'none'
}

onMounted(() => {
  getNoticeDetail()
})
</script>

<style scoped>
.notice-detail {
  padding: 0;
}

.detail-header {
  display: flex;
  align-items: center;
  gap: 16px;
}

.detail-header h2 {
  margin: 0;
  color: #303133;
}

.attachments-section {
  margin-top: 30px;
}

.attachments-section h3 {
  margin-bottom: 16px;
  color: #303133;
}

/* 图片附件预览样式 */
.image-attachments-section {
  margin-bottom: 30px;
}

.image-attachments-section h4 {
  margin: 0 0 15px 0;
  color: #333;
  border-bottom: 2px solid #e1e1e1;
  padding-bottom: 8px;
}

.attachment-images-preview {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 20px;
  margin-top: 20px;
}

.attachment-image-container {
  text-align: center;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  transition: transform 0.3s ease;
}

.attachment-image-container:hover {
  transform: translateY(-3px);
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
}

.attachment-preview-image {
  width: 80%;
  height: auto;
  max-height: 400px;
  object-fit: contain;
  border-radius: 8px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
  transition: transform 0.3s ease;
}

.attachment-preview-image:hover {
  transform: scale(1.05);
}

.attachment-image-info {
  margin-top: 15px;
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 10px;
  color: #333;
  font-weight: 500;
}

.preview-container {
  text-align: center;
}

.preview-error {
  padding: 40px;
}
</style> 