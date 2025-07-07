<template>
  <div class="upload">
    <!-- 文件上传卡片 -->
    <el-card class="upload-card">
      <template #header>
        <div class="card-header">
          <el-icon><Upload /></el-icon>
          <span>专利通知书文件上传</span>
        </div>
      </template>
      
      <el-upload
        ref="uploadRef"
        class="upload-demo"
        drag
        :auto-upload="false"
        :on-change="handleFileChange"
        :before-upload="beforeUpload"
        :file-list="fileList"
        accept=".zip,.rar,.7z"
        :limit="10"
        multiple
      >
        <el-icon class="el-icon--upload"><upload-filled /></el-icon>
        <div class="el-upload__text">
          将文件拖拽到此处，或<em>点击选择文件</em>
        </div>
        <template #tip>
          <div class="el-upload__tip">
            支持上传 ZIP/RAR/7Z 格式的压缩文件，单个文件最大 2GB
          </div>
        </template>
      </el-upload>

      <div class="upload-actions" v-if="fileList.length > 0">
        <el-button type="primary" @click="submitUpload" :loading="uploading">
          <el-icon><Upload /></el-icon>
          开始上传
        </el-button>
        <el-button @click="clearFiles">
          <el-icon><Delete /></el-icon>
          清空文件
        </el-button>
      </div>
    </el-card>

    <!-- 上传进度 -->
    <el-card v-if="uploading" class="progress-card">
      <template #header>
        <span>上传进度</span>
      </template>
      <div class="progress-content">
        <el-progress 
          :percentage="uploadProgress" 
          :stroke-width="20"
          :text-inside="true"
          :status="uploadStatus"
        />
        <p class="progress-text">{{ progressText }}</p>
        <div class="upload-details" v-if="currentFile">
          <p>正在上传: {{ currentFile.name }}</p>
          <p>文件大小: {{ formatFileSize(currentFile.size) }}</p>
          <p>上传速度: {{ uploadSpeed }}</p>
          <p>剩余时间: {{ remainingTime }}</p>
        </div>
      </div>
    </el-card>

    <!-- 上传设置 -->
    <el-card class="settings-card">
      <template #header>
        <span>上传设置</span>
      </template>
      
      <el-form :model="uploadSettings" label-width="120px">
        <el-form-item label="自动解析">
          <el-switch v-model="uploadSettings.autoProcess" />
          <span class="setting-desc">上传完成后自动解析文件内容</span>
        </el-form-item>
        <el-form-item label="覆盖模式">
          <el-switch v-model="uploadSettings.overwrite" />
          <span class="setting-desc">遇到重复文件时自动覆盖</span>
        </el-form-item>
        <el-form-item label="并发上传">
          <el-switch v-model="uploadSettings.concurrent" />
          <span class="setting-desc">启用多文件并发上传（提升速度）</span>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="saveSettings">保存设置</el-button>
          <el-button @click="resetSettings">重置设置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- 上传历史 -->
    <el-card class="history-card">
      <template #header>
        <div class="card-header">
          <span>上传历史</span>
          <el-button type="text" @click="refreshHistory" :icon="Refresh">刷新</el-button>
        </div>
      </template>
      
      <el-table :data="uploadHistory" stripe v-loading="historyLoading">
        <el-table-column prop="fileName" label="文件名" />
        <el-table-column prop="fileSize" label="文件大小" width="120">
          <template #default="{ row }">
            {{ formatFileSize(row.fileSize) }}
          </template>
        </el-table-column>
        <el-table-column prop="uploadTime" label="上传时间" width="180" />
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)">
              {{ row.status }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="processedCount" label="解析数量" width="100" />
        <el-table-column label="操作" width="150">
          <template #default="{ row }">
            <el-button 
              type="text" 
              @click="viewDetails(row)"
              :icon="View"
              size="small"
            >
              查看详情
            </el-button>
            <el-button 
              type="text" 
              @click="reprocess(row)"
              :icon="Refresh"
              size="small"
            >
              重新处理
            </el-button>
          </template>
        </el-table-column>
      </el-table>
      
      <el-empty v-if="uploadHistory.length === 0 && !historyLoading" description="暂无上传记录" />
    </el-card>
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
  UploadFilled 
} from '@element-plus/icons-vue'

// 数据
const uploadRef = ref()
const fileList = ref([])
const uploading = ref(false)
const uploadProgress = ref(0)
const uploadStatus = ref('')
const progressText = ref('')
const uploadHistory = ref([])
const historyLoading = ref(false)
const currentFile = ref(null)
const uploadSpeed = ref('0 KB/s')
const remainingTime = ref('--')

// 上传设置
const uploadSettings = reactive({
  autoProcess: true,
  overwrite: false,
  concurrent: false
})

// 上传统计
let uploadStartTime = 0
let uploadedBytes = 0

// 文件变化处理
const handleFileChange = (file, fileListParam) => {
  fileList.value = fileListParam
}

// 上传前检查
const beforeUpload = (file) => {
  // 检查文件类型
  const isValidType = ['application/zip', 'application/x-rar-compressed', 'application/x-7z-compressed'].includes(file.type) ||
                     ['.zip', '.rar', '.7z'].some(ext => file.name.toLowerCase().endsWith(ext))
  
  if (!isValidType) {
    ElMessage.error('只能上传 ZIP/RAR/7Z 文件!')
    return false
  }
  
  // 检查文件大小 (2GB = 2 * 1024 * 1024 * 1024 bytes)
  const isLt2G = file.size / 1024 / 1024 / 1024 < 2
  if (!isLt2G) {
    ElMessage.error('上传文件大小不能超过 2GB!')
    return false
  }
  
  return true
}

// 手动提交上传
const submitUpload = async () => {
  if (!fileList.value.length) {
    ElMessage.warning('请先选择文件')
    return
  }

  // 验证所有文件
  for (const fileItem of fileList.value) {
    if (!beforeUpload(fileItem.raw)) {
      return
    }
  }

  try {
    uploading.value = true
    uploadProgress.value = 0
    uploadStatus.value = ''
    uploadStartTime = Date.now()
    uploadedBytes = 0

    if (uploadSettings.concurrent && fileList.value.length > 1) {
      // 并发上传多个文件
      await uploadFilesConcurrently()
    } else {
      // 顺序上传文件
      await uploadFilesSequentially()
    }
    
    uploading.value = false
    uploadProgress.value = 100
    uploadStatus.value = 'success'
    progressText.value = '上传完成!'
    
    ElMessage.success('所有文件上传成功!')
    refreshHistory()
    clearFiles()
    
    // 3秒后隐藏进度条
    setTimeout(() => {
      uploadProgress.value = 0
      progressText.value = ''
    }, 3000)
    
  } catch (error) {
    uploading.value = false
    uploadStatus.value = 'exception'
    console.error('上传失败:', error)
    ElMessage.error('上传失败，请重试')
  }
}

// 顺序上传文件
const uploadFilesSequentially = async () => {
  const totalFiles = fileList.value.length
  let completedFiles = 0
  
  for (const fileItem of fileList.value) {
    currentFile.value = fileItem.raw
    progressText.value = `正在上传 ${fileItem.name} (${completedFiles + 1}/${totalFiles})`
    
    const formData = new FormData()
    formData.append('file', fileItem.raw)
    
    // 添加设置参数
    formData.append('autoProcess', uploadSettings.autoProcess)
    formData.append('overwrite', uploadSettings.overwrite)
    
    await noticeApi.uploadFile(formData, (progressEvent) => {
      const fileProgress = Math.round((progressEvent.loaded * 100) / progressEvent.total)
      const totalProgress = Math.round(((completedFiles + fileProgress / 100) * 100) / totalFiles)
      uploadProgress.value = totalProgress
      
      // 计算上传速度和剩余时间
      updateUploadStats(progressEvent.loaded)
    })
    
    completedFiles++
  }
}

// 并发上传文件
const uploadFilesConcurrently = async () => {
  const uploadPromises = fileList.value.map(async (fileItem, index) => {
    const formData = new FormData()
    formData.append('file', fileItem.raw)
    formData.append('autoProcess', uploadSettings.autoProcess)
    formData.append('overwrite', uploadSettings.overwrite)
    
    return noticeApi.uploadFile(formData, (progressEvent) => {
      // 并发上传时的进度计算比较复杂，这里简化处理
      const progress = Math.round((progressEvent.loaded * 100) / progressEvent.total)
      progressText.value = `正在上传 ${fileItem.name}: ${progress}%`
    })
  })
  
  // 等待所有上传完成
  await Promise.all(uploadPromises)
}

// 更新上传统计
const updateUploadStats = (loadedBytes) => {
  const currentTime = Date.now()
  const elapsedTime = (currentTime - uploadStartTime) / 1000 // 秒
  
  if (elapsedTime > 0) {
    const speed = loadedBytes / elapsedTime // bytes per second
    uploadSpeed.value = formatSpeed(speed)
    
    // 估算剩余时间
    const totalSize = fileList.value.reduce((sum, file) => sum + file.raw.size, 0)
    const remainingBytes = totalSize - loadedBytes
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

// 清空文件
const clearFiles = () => {
  fileList.value = []
  uploadRef.value?.clearFiles()
  currentFile.value = null
}

// 刷新上传历史
const refreshHistory = async () => {
  try {
    historyLoading.value = true
    // 这里应该调用获取上传历史的API
    // const response = await noticeApi.getUploadHistory()
    // uploadHistory.value = response.data || []
    
    // 模拟数据
    uploadHistory.value = [
      {
        id: 1,
        fileName: 'patents_2024.zip',
        fileSize: 15728640,
        uploadTime: '2024-07-06 15:30:00',
        status: '成功',
        processedCount: 150
      },
      {
        id: 2,
        fileName: 'notices_batch_1.zip',
        fileSize: 8388608,
        uploadTime: '2024-07-06 14:20:00',
        status: '处理中',
        processedCount: 0
      }
    ]
  } catch (error) {
    console.error('获取上传历史失败:', error)
  } finally {
    historyLoading.value = false
  }
}

// 查看详情
const viewDetails = (row) => {
  ElMessage.info(`查看 ${row.fileName} 的详情`)
}

// 重新处理
const reprocess = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要重新处理文件 ${row.fileName} 吗？`,
      '确认重新处理',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    
    ElMessage.success(`正在重新处理 ${row.fileName}`)
    refreshHistory()
  } catch (error) {
    // 用户取消
  }
}

// 保存设置
const saveSettings = () => {
  localStorage.setItem('uploadSettings', JSON.stringify(uploadSettings))
  ElMessage.success('设置已保存')
}

// 重置设置
const resetSettings = () => {
  uploadSettings.autoProcess = true
  uploadSettings.overwrite = false
  uploadSettings.concurrent = false
  ElMessage.success('设置已重置')
}

// 格式化文件大小
const formatFileSize = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

// 获取状态类型
const getStatusType = (status) => {
  const statusMap = {
    '成功': 'success',
    '失败': 'danger',
    '处理中': 'warning',
    '等待': 'info'
  }
  return statusMap[status] || 'info'
}

// 初始化
onMounted(() => {
  // 加载设置
  const savedSettings = localStorage.getItem('uploadSettings')
  if (savedSettings) {
    Object.assign(uploadSettings, JSON.parse(savedSettings))
  }
  
  refreshHistory()
})
</script>

<style scoped>
.upload {
  padding: 0;
}

.upload-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
  color: #303133;
}

.upload-demo {
  margin-bottom: 20px;
}

.upload-actions {
  display: flex;
  gap: 12px;
  justify-content: center;
  margin-top: 20px;
}

.progress-card {
  margin-bottom: 20px;
}

.progress-content {
  text-align: center;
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

.upload-details p {
  margin: 5px 0;
  color: #606266;
  font-size: 14px;
}

.settings-card {
  margin-bottom: 20px;
}

.setting-desc {
  margin-left: 10px;
  color: #909399;
  font-size: 12px;
}

.history-card {
  margin-bottom: 20px;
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