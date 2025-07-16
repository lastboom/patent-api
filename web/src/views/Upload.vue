<template>
  <div class="macos-page upload-page">
    <!-- 顶部欢迎区域 -->
    <div class="welcome-section" v-if="fileList.length === 0 && !uploading">
      <div class="welcome-card">
        <div class="welcome-icon">
          <el-icon><Upload /></el-icon>
        </div>
        <h2 class="welcome-title">专利通知书智能上传</h2>
        <p class="welcome-subtitle">拖拽或选择压缩文件，系统将自动解析其中的专利通知书</p>
        <div class="feature-badges">
          <span class="badge"><el-icon><Check /></el-icon>智能解析</span>
          <span class="badge"><el-icon><Check /></el-icon>批量处理</span>
          <span class="badge"><el-icon><Check /></el-icon>断点续传</span>
        </div>
      </div>
    </div>

    <!-- 主要内容区域 -->
    <div class="upload-container" :class="{ 'has-files': fileList.length > 0 || uploading }">
      <!-- 左侧：文件上传区域 -->
      <div class="upload-left">
        <div class="macos-card upload-card">
          <div class="macos-card-header">
            <el-icon><Upload /></el-icon>
            <span>文件上传</span>
            <div class="header-info" v-if="fileList.length > 0">
              <span class="file-count">{{ fileList.length }} 个文件</span>
            </div>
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
              <div class="upload-content" :class="{ 'compact': fileList.length > 0 }">
                <el-icon class="upload-icon" :class="{ 'animate': isHovering }">
                  <upload-filled />
                </el-icon>
                <div class="upload-text">
                  <span v-if="fileList.length === 0">将文件拖拽到此处，或</span>
                  <span v-else>继续添加文件，或</span>
                  <em>点击选择文件</em>
                </div>
                <div class="upload-tip">
                  支持 ZIP/RAR/7Z 格式，单个文件最大 2GB
                </div>
              </div>
            </el-upload>

            <!-- 操作按钮 -->
            <div class="macos-actions" v-if="fileList.length > 0">
              <el-button 
                type="primary" 
                @click="submitUpload" 
                :loading="uploading" 
                size="large"
                class="upload-btn"
              >
                <el-icon><Upload /></el-icon>
                <span v-if="!uploading">开始上传</span>
                <span v-else>上传中...</span>
              </el-button>
              <el-button @click="clearFiles" size="large" class="clear-btn">
                <el-icon><Delete /></el-icon>
                清空文件
              </el-button>
            </div>

            <!-- 快速操作提示 -->
            <div class="quick-tips" v-if="fileList.length === 0">
              <div class="tip-row">
                <div class="tip-item">
                  <el-icon><Document /></el-icon>
                  <span>支持多格式</span>
                </div>
                <div class="tip-item">
                  <el-icon><Setting /></el-icon>
                  <span>自动解析</span>
                </div>
                <div class="tip-item">
                  <el-icon><Check /></el-icon>
                  <span>安全可靠</span>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧：状态展示区域 -->
      <div class="upload-right">
        <!-- 上传进度 -->
        <div v-if="uploading" class="macos-card progress-card">
          <div class="macos-card-header">
            <el-icon class="loading-icon"><Loading /></el-icon>
            <span>上传进度</span>
            <div class="progress-percent">{{ uploadProgress }}%</div>
          </div>
          <div class="macos-card-body">
            <el-progress 
              :percentage="uploadProgress" 
              :stroke-width="16"
              :text-inside="false"
              :status="uploadStatus"
              class="progress-bar"
            />
            <div class="progress-info">
              <span class="progress-text">{{ progressText }}</span>
              <span class="progress-speed">{{ uploadSpeed }}</span>
            </div>
            
            <div class="upload-details" v-if="currentFile">
              <div class="current-file">
                <div class="file-icon-large">
                  <el-icon><Document /></el-icon>
                </div>
                <div class="file-info-detailed">
                  <div class="file-name-large">{{ currentFile.name }}</div>
                  <div class="file-meta">
                    <span class="file-size">{{ formatFileSize(currentFile.size) }}</span>
                    <span class="separator">•</span>
                    <span class="remaining-time">剩余 {{ remainingTime }}</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 文件列表 -->
        <div class="macos-card file-list-card" v-if="fileList.length > 0">
          <div class="macos-card-header">
            <el-icon><Document /></el-icon>
            <span>文件列表</span>
            <div class="list-stats">
              <span class="total-files">{{ fileList.length }} 个文件</span>
              <span class="total-size">{{ getTotalSize() }}</span>
            </div>
          </div>
          <div class="macos-card-body">
            <div class="file-list">
              <div 
                v-for="(file, index) in fileList" 
                :key="index" 
                class="file-item"
                :class="{ 
                  'uploading': file.uploading, 
                  'success': file.success, 
                  'error': file.error,
                  'current': currentFile && currentFile.name === file.name
                }"
              >
                <div class="file-info">
                  <div class="file-icon-wrapper">
                    <el-icon class="file-icon"><Document /></el-icon>
                    <div class="file-type-badge">{{ getFileExtension(file.name) }}</div>
                  </div>
                  <div class="file-details">
                    <div class="file-name">{{ file.name }}</div>
                    <div class="file-meta-small">
                      <span class="file-size">{{ formatFileSize(file.size) }}</span>
                      <span v-if="file.success" class="upload-time">已完成</span>
                      <span v-else-if="file.error" class="error-text">上传失败</span>
                      <span v-else-if="file.uploading" class="uploading-text">上传中...</span>
                      <span v-else class="waiting-text">等待上传</span>
                    </div>
                  </div>
                </div>
                <div class="file-actions">
                  <el-icon v-if="file.uploading" class="status-icon loading"><Loading /></el-icon>
                  <el-icon v-else-if="file.success" class="status-icon success"><Check /></el-icon>
                  <el-icon v-else-if="file.error" class="status-icon error"><Close /></el-icon>
                  <el-button v-else @click="removeFile(index)" type="danger" size="small" circle class="remove-btn">
                    <el-icon><Close /></el-icon>
                  </el-button>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- 上传提示/帮助区域 -->
        <div class="macos-card help-card" v-if="!uploading">
          <div class="macos-card-header">
            <el-icon><InfoFilled /></el-icon>
            <span>使用说明</span>
          </div>
          <div class="macos-card-body">
            <div class="help-content">
              <div class="help-section">
                <h4>支持的文件格式</h4>
                <div class="format-list">
                  <span class="format-tag">ZIP</span>
                  <span class="format-tag">RAR</span>
                  <span class="format-tag">7Z</span>
                </div>
              </div>
              
              <div class="help-section">
                <h4>文件要求</h4>
                <ul class="requirements-list">
                  <li>单个文件不超过 2GB</li>
                  <li>压缩包内应包含PDF格式的通知书</li>
                  <li>建议按通知书类型分类压缩</li>
                </ul>
              </div>

              <div class="help-section" v-if="fileList.length === 0">
                <h4>操作提示</h4>
                <div class="operation-tips">
                  <div class="tip-step">
                    <span class="step-number">1</span>
                    <span class="step-text">选择或拖拽压缩文件</span>
                  </div>
                  <div class="tip-step">
                    <span class="step-number">2</span>
                    <span class="step-text">确认文件列表</span>
                  </div>
                  <div class="tip-step">
                    <span class="step-number">3</span>
                    <span class="step-text">点击开始上传</span>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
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
const isHovering = ref(false)

// 计算属性
const getTotalSize = () => {
  const total = fileList.value.reduce((sum, file) => sum + file.size, 0)
  return formatFileSize(total)
}

const getFileExtension = (filename) => {
  return filename.split('.').pop().toUpperCase()
}

// 上传相关方法
const handleFileChange = (file, files) => {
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
  
  fileList.value = files
  ElMessage.success(`已添加文件: ${file.name}`)
}

const beforeUpload = (file) => {
  return true
}

const removeFile = (index) => {
  fileList.value.splice(index, 1)
  ElMessage.info('文件已移除')
}

const clearFiles = (showMessage = true) => {
  fileList.value = []
  uploadRef.value.clearFiles()
  
  // 重置上传状态
  uploadProgress.value = 0
  uploadStatus.value = ''
  progressText.value = ''
  uploadSpeed.value = '0 KB/s'
  remainingTime.value = '计算中...'
  uploadStartTime = 0
  
  if (showMessage) {
    ElMessage.info('已清空所有文件')
  }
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
      file.uploading = true
      
      // 重置上传开始时间
      uploadStartTime = 0
      
      progressText.value = `正在上传第 ${i + 1} 个文件，共 ${fileList.value.length} 个`
      
      const formData = new FormData()
      formData.append('file', file.raw)
      
      // 使用实际的上传API
      await noticeApi.uploadFile(formData, (progressEvent) => {
        // 计算当前文件的上传进度
        const currentFileProgress = Math.round((progressEvent.loaded * 100) / progressEvent.total)
        // 计算总体进度
        const totalProgress = Math.round(((i / fileList.value.length) + (currentFileProgress / 100 / fileList.value.length)) * 100)
        uploadProgress.value = totalProgress
        
        // 更新上传速度和剩余时间
        updateUploadStats(progressEvent)
      })
      
      file.uploading = false
      file.success = true
    }
    
    uploadStatus.value = 'success'
    progressText.value = '所有文件上传完成！'
    ElMessage.success('文件上传成功！')
    
    // 延迟清空文件列表，让用户看到成功状态
    setTimeout(() => {
      clearFiles(false)
    }, 2000)
    
  } catch (error) {
    uploadStatus.value = 'exception'
    progressText.value = '上传失败，请重试'
    ElMessage.error('上传失败: ' + (error.response?.data?.message || error.message))
    
    if (currentFile.value) {
      currentFile.value.uploading = false
      currentFile.value.error = true
    }
  } finally {
    uploading.value = false
    currentFile.value = null
  }
}

// 上传开始时间
let uploadStartTime = 0

// 更新上传统计信息
const updateUploadStats = (progressEvent) => {
  if (uploadStartTime === 0) {
    uploadStartTime = Date.now()
  }
  
  const currentTime = Date.now()
  const elapsedTime = (currentTime - uploadStartTime) / 1000 // 秒
  
  if (elapsedTime > 0) {
    const speed = progressEvent.loaded / elapsedTime // bytes per second
    uploadSpeed.value = formatSpeed(speed)
    
    // 估算剩余时间
    const remainingBytes = progressEvent.total - progressEvent.loaded
    const estimatedSeconds = remainingBytes / speed
    remainingTime.value = formatTime(estimatedSeconds)
  }
}

// 格式化速度
const formatSpeed = (bytesPerSecond) => {
  if (bytesPerSecond < 1024) return `${bytesPerSecond.toFixed(0)} B/s`
  if (bytesPerSecond < 1024 * 1024) return `${(bytesPerSecond / 1024).toFixed(1)} KB/s`
  return `${(bytesPerSecond / (1024 * 1024)).toFixed(1)} MB/s`
}

// 格式化时间
const formatTime = (seconds) => {
  if (seconds < 60) return `${seconds.toFixed(0)}秒`
  if (seconds < 3600) return `${(seconds / 60).toFixed(0)}分钟`
  return `${(seconds / 3600).toFixed(1)}小时`
}

// 工具方法
const formatFileSize = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

onMounted(() => {
  // 组件已挂载
})
</script>

<style scoped>
.upload-page {
  padding: 8px;
  background: #f5f7fa;
  min-height: 100vh;
}

/* 欢迎区域 */
.welcome-section {
  margin-bottom: 20px;
  display: flex;
  justify-content: center;
}

.welcome-card {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 40px;
  border-radius: 20px;
  text-align: center;
  box-shadow: 0 10px 30px rgba(0, 0, 0, 0.1);
  max-width: 600px;
  width: 100%;
}

.welcome-icon {
  font-size: 60px;
  margin-bottom: 20px;
  opacity: 0.9;
}

.welcome-title {
  font-size: 28px;
  font-weight: 600;
  margin-bottom: 12px;
  margin-top: 0;
}

.welcome-subtitle {
  font-size: 16px;
  opacity: 0.9;
  margin-bottom: 30px;
  line-height: 1.5;
}

.feature-badges {
  display: flex;
  justify-content: center;
  gap: 15px;
  flex-wrap: wrap;
}

.badge {
  background: rgba(255, 255, 255, 0.2);
  padding: 8px 16px;
  border-radius: 20px;
  font-size: 14px;
  display: flex;
  align-items: center;
  gap: 6px;
  backdrop-filter: blur(10px);
}

/* 主容器 */
.upload-container {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  transition: all 0.3s ease;
}

.upload-container.has-files {
  grid-template-columns: 1fr 1fr;
}

/* 上传卡片 */
.upload-card {
  transition: all 0.3s ease;
}

.macos-card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  position: relative;
}

.header-info {
  margin-left: auto;
  font-size: 12px;
  color: #909399;
}

.file-count {
  background: #409eff;
  color: white;
  padding: 2px 8px;
  border-radius: 10px;
  font-size: 11px;
}

/* 上传区域 */
.macos-upload-enhanced {
  width: 100%;
}

.upload-content {
  padding: 40px 20px;
  text-align: center;
  transition: all 0.3s ease;
}

.upload-content.compact {
  padding: 20px;
}

.upload-icon {
  font-size: 48px;
  color: #c0c4cc;
  margin-bottom: 16px;
  transition: all 0.3s ease;
}

.upload-icon.animate {
  transform: scale(1.1);
  color: #409eff;
}

.upload-text {
  font-size: 14px;
  font-weight: 500;
  margin-bottom: 8px;
  color: #606266;
}

.upload-text em {
  color: #409eff;
  font-style: normal;
  font-weight: 600;
}

.upload-tip {
  color: #909399;
  font-size: 12px;
  line-height: 1.5;
}

/* 操作按钮 */
.macos-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  margin-top: 20px;
}

.upload-btn {
  background: linear-gradient(135deg, #409eff, #1890ff);
  border: none;
  box-shadow: 0 4px 12px rgba(64, 158, 255, 0.3);
}

.clear-btn {
  background: #f5f7fa;
  color: #909399;
}

/* 快速提示 */
.quick-tips {
  margin-top: 20px;
  padding: 16px;
  background: #f8f9fa;
  border-radius: 8px;
}

.tip-row {
  display: flex;
  justify-content: space-around;
  gap: 16px;
}

.tip-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 6px;
  font-size: 12px;
  color: #606266;
}

.tip-item .el-icon {
  font-size: 20px;
  color: #409eff;
}

/* 进度卡片 */
.progress-card {
  margin-bottom: 20px;
}

.progress-card .macos-card-header {
  background: linear-gradient(135deg, #409eff, #1890ff);
  color: white;
  border-radius: 16px 16px 0 0;
}

.loading-icon {
  animation: rotate 1s linear infinite;
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.progress-percent {
  margin-left: auto;
  font-weight: 600;
  font-size: 14px;
}

.progress-bar {
  margin-bottom: 16px;
}

.progress-info {
  display: flex;
  justify-content: space-between;
  margin-bottom: 16px;
  font-size: 13px;
}

.progress-text {
  color: #606266;
  font-weight: 500;
}

.progress-speed {
  color: #409eff;
  font-weight: 500;
}

/* 当前文件详情 */
.current-file {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px;
  background: #f0f9ff;
  border-radius: 8px;
  border-left: 4px solid #409eff;
}

.file-icon-large {
  font-size: 32px;
  color: #409eff;
}

.file-info-detailed {
  flex: 1;
}

.file-name-large {
  font-weight: 600;
  color: #303133;
  margin-bottom: 4px;
  font-size: 14px;
}

.file-meta {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 12px;
  color: #909399;
}

.separator {
  color: #dcdfe6;
}

/* 文件列表 */
.list-stats {
  margin-left: auto;
  display: flex;
  flex-direction: column;
  align-items: flex-end;
  font-size: 12px;
  color: #909399;
}

.total-files {
  color: #409eff;
  font-weight: 500;
}

.file-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.file-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px;
  background: #fafafa;
  border-radius: 8px;
  border: 1px solid #ebeef5;
  transition: all 0.3s ease;
}

.file-item:hover {
  background: #ecf5ff;
  border-color: #b3d8ff;
}

.file-item.current {
  background: linear-gradient(135deg, #e6f3ff, #f0f9ff);
  border-color: #409eff;
  box-shadow: 0 2px 8px rgba(64, 158, 255, 0.1);
}

.file-item.success {
  background: linear-gradient(135deg, #f0f9ff, #e6fffa);
  border-color: #67c23a;
}

.file-item.error {
  background: linear-gradient(135deg, #fef0f0, #fef0f0);
  border-color: #f56c6c;
}

.file-info {
  display: flex;
  align-items: center;
  gap: 12px;
  flex: 1;
}

.file-icon-wrapper {
  position: relative;
}

.file-icon {
  font-size: 24px;
  color: #409eff;
}

.file-type-badge {
  position: absolute;
  bottom: -4px;
  right: -4px;
  background: #409eff;
  color: white;
  font-size: 8px;
  padding: 1px 4px;
  border-radius: 4px;
  font-weight: 600;
}

.file-details {
  flex: 1;
}

.file-name {
  font-weight: 500;
  color: #303133;
  font-size: 13px;
  margin-bottom: 2px;
}

.file-meta-small {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 11px;
}

.file-size {
  color: #909399;
}

.upload-time {
  color: #67c23a;
  font-weight: 500;
}

.error-text {
  color: #f56c6c;
  font-weight: 500;
}

.uploading-text {
  color: #409eff;
  font-weight: 500;
}

.waiting-text {
  color: #909399;
}

.file-actions {
  display: flex;
  align-items: center;
}

.status-icon {
  font-size: 18px;
}

.status-icon.success {
  color: #67c23a;
}

.status-icon.loading {
  color: #409eff;
  animation: rotate 1s linear infinite;
}

.status-icon.error {
  color: #f56c6c;
}

.remove-btn {
  opacity: 0.7;
  transition: opacity 0.3s ease;
}

.remove-btn:hover {
  opacity: 1;
}

/* 帮助卡片 */
.help-card {
  margin-top: 20px;
}

.help-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.help-section h4 {
  margin: 0 0 8px 0;
  font-size: 13px;
  font-weight: 600;
  color: #303133;
}

.format-list {
  display: flex;
  gap: 8px;
  flex-wrap: wrap;
}

.format-tag {
  background: #409eff;
  color: white;
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 11px;
  font-weight: 500;
}

.requirements-list {
  margin: 0;
  padding-left: 16px;
  font-size: 12px;
  color: #606266;
  line-height: 1.6;
}

.operation-tips {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.tip-step {
  display: flex;
  align-items: center;
  gap: 12px;
  font-size: 12px;
  color: #606266;
}

.step-number {
  width: 20px;
  height: 20px;
  background: #409eff;
  color: white;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 11px;
  font-weight: 600;
  flex-shrink: 0;
}

/* 响应式设计 */
@media (max-width: 1024px) {
  .upload-container {
    grid-template-columns: 1fr;
    gap: 16px;
  }
  
  .welcome-card {
    padding: 30px 20px;
  }
  
  .welcome-title {
    font-size: 24px;
  }
  
  .feature-badges {
    flex-direction: column;
    align-items: center;
  }
}

@media (max-width: 768px) {
  .upload-page {
    padding: 4px;
  }
  
  .welcome-card {
    padding: 20px;
  }
  
  .welcome-title {
    font-size: 20px;
  }
  
  .welcome-subtitle {
    font-size: 14px;
  }
  
  .upload-content {
    padding: 30px 15px;
  }
  
  .upload-content.compact {
    padding: 15px;
  }
  
  .macos-actions {
    flex-direction: column;
  }
  
  .tip-row {
    flex-direction: column;
    gap: 12px;
  }
}

/* 拖拽样式覆盖 */
:deep(.el-upload-dragger) {
  border: 2px dashed #d9d9d9;
  border-radius: 12px;
  background: #fafafa;
  transition: all 0.3s ease;
  width: 100%;
}

:deep(.el-upload-dragger:hover) {
  border-color: #409eff;
  background: #f0f9ff;
}

:deep(.el-upload-dragger.is-dragover) {
  border-color: #409eff;
  background: #f0f9ff;
  transform: scale(1.02);
}
</style> 