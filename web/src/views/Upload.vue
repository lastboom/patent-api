<template>
  <div class="macos-page">
    <!-- 主要内容区域 - 左右布局 -->
    <div class="upload-container">
      <!-- 左侧：文件上传区域 -->
      <div class="upload-left">
        <div class="macos-card">
          <div class="macos-card-header">
            <el-icon><Upload /></el-icon>
            专利通知书文件上传
          </div>
          <div class="macos-card-body">
            <el-upload
              ref="uploadRef"
              class="macos-upload-enhanced"
              drag
              :auto-upload="false"
              :on-change="handleFileChange"
              :before-upload="beforeUpload"
              :file-list="fileList"
              accept=".zip,.rar,.7z"
              :limit="10"
              multiple
            >
              <div class="upload-content">
                <el-icon class="upload-icon"><upload-filled /></el-icon>
                <div class="upload-text">
                  将文件拖拽到此处，或<em>点击选择文件</em>
                </div>
                <div class="upload-tip">
                  支持上传 ZIP/RAR/7Z 格式的压缩文件，单个文件最大 2GB
                </div>
              </div>
            </el-upload>

            <div class="macos-actions" v-if="fileList.length > 0">
              <el-button type="primary" @click="submitUpload" :loading="uploading" size="large">
                <el-icon><Upload /></el-icon>
                开始上传
              </el-button>
              <el-button @click="clearFiles" size="large">
                <el-icon><Delete /></el-icon>
                清空文件
              </el-button>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧：上传进度和文件列表 -->
      <div class="upload-right">
        <!-- 上传进度 -->
        <div v-if="uploading" class="macos-card progress-card">
          <div class="macos-card-header">
            <el-icon><Loading /></el-icon>
            上传进度
          </div>
          <div class="macos-card-body">
            <el-progress 
              :percentage="uploadProgress" 
              :stroke-width="20"
              :text-inside="true"
              :status="uploadStatus"
              class="progress-bar"
            />
            <p class="progress-text">{{ progressText }}</p>
            <div class="upload-details" v-if="currentFile">
              <div class="detail-item">
                <span class="detail-label">正在上传:</span>
                <span class="detail-value">{{ currentFile.name }}</span>
              </div>
              <div class="detail-item">
                <span class="detail-label">文件大小:</span>
                <span class="detail-value">{{ formatFileSize(currentFile.size) }}</span>
              </div>
              <div class="detail-item">
                <span class="detail-label">上传速度:</span>
                <span class="detail-value">{{ uploadSpeed }}</span>
              </div>
              <div class="detail-item">
                <span class="detail-label">剩余时间:</span>
                <span class="detail-value">{{ remainingTime }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- 文件列表 -->
        <div class="macos-card file-list-card" v-if="fileList.length > 0">
          <div class="macos-card-header">
            <el-icon><Document /></el-icon>
            待上传文件 ({{ fileList.length }})
          </div>
          <div class="macos-card-body">
            <div class="file-list">
              <div 
                v-for="(file, index) in fileList" 
                :key="index" 
                class="file-item"
                :class="{ 'uploading': file.uploading, 'success': file.success, 'error': file.error }"
              >
                <div class="file-info">
                  <el-icon class="file-icon"><Document /></el-icon>
                  <div class="file-details">
                    <div class="file-name">{{ file.name }}</div>
                    <div class="file-size">{{ formatFileSize(file.size) }}</div>
                  </div>
                </div>
                <div class="file-status">
                  <el-icon v-if="file.uploading" class="status-icon loading"><Loading /></el-icon>
                  <el-icon v-else-if="file.success" class="status-icon success"><Check /></el-icon>
                  <el-icon v-else-if="file.error" class="status-icon error"><Close /></el-icon>
                  <el-button v-else @click="removeFile(index)" type="danger" size="small" circle>
                    <el-icon><Close /></el-icon>
                  </el-button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 上传提示 -->
        <div class="macos-card tips-card" v-if="!uploading && fileList.length === 0">
          <div class="macos-card-header">
            <el-icon><InfoFilled /></el-icon>
            上传提示
          </div>
          <div class="macos-card-body">
            <div class="tips-content">
              <div class="tip-item">
                <el-icon><Check /></el-icon>
                <span>支持批量上传多个压缩文件</span>
              </div>
              <div class="tip-item">
                <el-icon><Check /></el-icon>
                <span>自动解析压缩包内的专利通知书</span>
              </div>
              <div class="tip-item">
                <el-icon><Check /></el-icon>
                <span>智能识别通知书类型和内容</span>
              </div>
              <div class="tip-item">
                <el-icon><Check /></el-icon>
                <span>支持断点续传和错误重试</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { noticeApi } from '@/services/api'
import { 
  Upload, 
  Delete,
  Refresh, 
  View, 
  UploadFilled,
  Loading,
  Setting,
  Clock,
  Document,
  Check,
  Close,
  InfoFilled
} from '@element-plus/icons-vue'

// 数据
const uploadRef = ref()
const fileList = ref([])
const uploading = ref(false)
const uploadProgress = ref(0)
const uploadStatus = ref('')
const progressText = ref('')
const currentFile = ref(null)
const uploadSpeed = ref('0 KB/s')
const remainingTime = ref('计算中...')

// 上传相关方法
const handleFileChange = (file, files) => {
  console.log('文件变化:', file, files)
  
  // 检查文件类型
  const allowedTypes = ['application/zip', 'application/x-zip-compressed', 'application/x-rar-compressed', 'application/x-7z-compressed']
  if (!allowedTypes.includes(file.raw.type) && !file.name.match(/\.(zip|rar|7z)$/i)) {
    ElMessage.error('只支持 ZIP、RAR、7Z 格式的压缩文件')
    return false
  }
  
  // 检查文件大小（2GB）
  const maxSize = 2 * 1024 * 1024 * 1024
  if (file.size > maxSize) {
    ElMessage.error('文件大小不能超过 2GB')
    return false
  }
  
  // 更新文件列表
  fileList.value = files
}

const beforeUpload = (file) => {
  console.log('准备上传:', file.name)
  return true
}

const removeFile = (index) => {
  fileList.value.splice(index, 1)
  // 同步更新上传组件的文件列表
  uploadRef.value.clearFiles()
  fileList.value.forEach(file => {
    uploadRef.value.handleStart(file.raw)
  })
}

const clearFiles = () => {
  fileList.value = []
  uploadRef.value.clearFiles()
  ElMessage.success('已清空文件列表')
}

const submitUpload = async () => {
  if (fileList.value.length === 0) {
    ElMessage.warning('请先选择要上传的文件')
    return
  }
  
  uploading.value = true
  uploadProgress.value = 0
  uploadStatus.value = ''
  
  try {
    for (let i = 0; i < fileList.value.length; i++) {
      const file = fileList.value[i]
      currentFile.value = file
      
      // 标记当前文件为上传中
      file.uploading = true
      
      progressText.value = `正在上传 ${file.name}... (${i + 1}/${fileList.value.length})`
      
      // 创建FormData
      const formData = new FormData()
      formData.append('file', file.raw)
      
      // 上传文件
      const response = await noticeApi.uploadFile(formData, {
        onUploadProgress: (progressEvent) => {
          const percentCompleted = Math.round((progressEvent.loaded * 100) / progressEvent.total)
          uploadProgress.value = Math.round(((i / fileList.value.length) + (percentCompleted / 100 / fileList.value.length)) * 100)
          
          // 计算上传速度
          const speed = calculateUploadSpeed(progressEvent.loaded, progressEvent.total)
          uploadSpeed.value = speed
          
          // 计算剩余时间
          const remaining = calculateRemainingTime(progressEvent.loaded, progressEvent.total, speed)
          remainingTime.value = remaining
        }
      })
      
      if (response.success) {
        file.uploading = false
        file.success = true
        ElMessage.success(`${file.name} 上传成功`)
      } else {
        file.uploading = false
        file.error = true
        ElMessage.error(`${file.name} 上传失败: ${response.message}`)
      }
    }
    
    uploadProgress.value = 100
    uploadStatus.value = 'success'
    progressText.value = '上传完成！'
    
    ElMessage.success('所有文件上传完成')
    
    // 3秒后清空文件列表
    setTimeout(() => {
      clearFiles()
      uploading.value = false
    }, 3000)
    
  } catch (error) {
    console.error('上传失败:', error)
    uploadStatus.value = 'exception'
    progressText.value = '上传失败，请重试'
    ElMessage.error('上传失败: ' + error.message)
    
    // 标记所有未完成的文件为失败
    fileList.value.forEach(file => {
      if (file.uploading) {
        file.uploading = false
        file.error = true
      }
    })
  }
}

// 工具函数
const formatFileSize = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

const calculateUploadSpeed = (loaded, total) => {
  // 简化的速度计算
  return formatFileSize(loaded) + '/s'
}

const calculateRemainingTime = (loaded, total, speed) => {
  const remaining = total - loaded
  const speedBytes = parseFloat(speed.replace(/[^\d.]/g, '')) * 1024 // 假设单位是KB
  const seconds = remaining / speedBytes
  
  if (seconds < 60) {
    return Math.round(seconds) + '秒'
  } else if (seconds < 3600) {
    return Math.round(seconds / 60) + '分钟'
  } else {
    return Math.round(seconds / 3600) + '小时'
  }
}

onMounted(() => {
  console.log('Upload页面已加载')
})
</script>

<style scoped>
.macos-page {
  padding: 20px;
  background-color: #f0f2f5;
  min-height: 100vh;
}

.upload-container {
  display: flex;
  gap: 20px;
}

.upload-left, .upload-right {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.macos-card {
  background-color: #ffffff;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  padding: 20px;
  margin-bottom: 0; /* Removed margin-bottom as it's handled by flexbox */
}

.macos-card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  color: #303133;
  margin-bottom: 15px;
}

.macos-card-body {
  /* padding: 0 20px; */ /* Removed padding as it's handled by card */
}

.macos-upload {
  margin-bottom: 20px;
}

.macos-upload-enhanced {
  margin-bottom: 20px;
}

.upload-content {
  text-align: center;
  padding: 40px 0;
}

.upload-icon {
  font-size: 67px;
  color: #c0c4cc;
  margin-bottom: 16px;
  transition: color 0.3s ease;
}

.upload-text {
  color: #606266;
  font-size: 14px;
  font-weight: 500;
  margin-bottom: 10px;
}

.upload-text em {
  color: #409eff;
  font-style: normal;
  font-weight: 600;
}

.upload-tip {
  color: #909399;
  font-size: 12px;
  margin-top: 7px;
  line-height: 1.5;
}

.macos-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  margin-top: 20px;
}

.progress-card {
  margin-bottom: 0; /* Removed margin-bottom as it's handled by flexbox */
}

.progress-bar {
  margin-bottom: 16px;
}

.progress-text {
  margin-top: 15px;
  color: #606266;
  font-weight: 500;
}

.upload-details {
  margin-top: 20px;
  padding: 15px;
  background: #f5f7fa;
  border-radius: 8px;
  text-align: left;
}

.upload-details .detail-item {
  margin-bottom: 5px;
}

.upload-details .detail-label {
  font-weight: 500;
  color: #303133;
  margin-right: 10px;
}

.upload-details .detail-value {
  color: #606266;
  font-size: 14px;
}

.file-list-card {
  margin-bottom: 0; /* Removed margin-bottom as it's handled by flexbox */
}

.file-list {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.file-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 15px;
  background-color: #f5f7fa;
  border-radius: 6px;
  border: 1px solid #ebeef5;
  transition: background-color 0.3s ease;
}

.file-item:hover {
  background-color: #ecf5ff;
}

.file-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.file-icon {
  font-size: 24px;
  color: #409eff;
}

.file-details {
  display: flex;
  flex-direction: column;
}

.file-name {
  font-weight: 500;
  color: #303133;
  font-size: 14px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
  max-width: 200px;
}

.file-size {
  font-size: 12px;
  color: #909399;
}

.file-status {
  display: flex;
  align-items: center;
  gap: 8px;
}

.status-icon {
  font-size: 18px;
  color: #67c23a; /* Success */
}

.status-icon.loading {
  color: #409eff; /* Primary */
}

.status-icon.error {
  color: #f56c6c; /* Danger */
}

.tips-card {
  margin-bottom: 0; /* Removed margin-bottom as it's handled by flexbox */
}

.tips-content {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.tip-item {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #606266;
  font-size: 13px;
}

.tip-item .el-icon {
  font-size: 16px;
  color: #409eff; /* Primary */
}

.el-upload-dragger {
  width: 100%;
  border: 2px dashed #d9d9d9;
  border-radius: 8px;
  background: #fafafa;
  transition: all 0.3s ease;
}

.el-upload-dragger:hover {
  border-color: #409eff;
  background: #f0f9ff;
}

.el-icon--upload {
  font-size: 67px;
  color: #c0c4cc;
  margin-bottom: 16px;
  transition: color 0.3s ease;
}

.el-upload-dragger:hover .el-icon--upload {
  color: #409eff;
}

.el-upload__text {
  color: #606266;
  font-size: 14px;
  font-weight: 500;
}

.el-upload__text em {
  color: #409eff;
  font-style: normal;
  font-weight: 600;
}

.el-upload__tip {
  color: #909399;
  font-size: 12px;
  margin-top: 7px;
  line-height: 1.5;
}
</style> 