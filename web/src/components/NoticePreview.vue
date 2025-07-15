<template>
  <el-dialog 
    v-model="dialogVisible" 
    :title="previewData?.noticeTitle || '通知书预览'"
    :width="'95%'"
    :top="'2vh'"
    :before-close="handleClose"
    class="notice-preview-dialog"
    destroy-on-close>
    
    <div class="preview-container">
      <!-- 左侧文件列表 - 简化版 -->
      <div class="file-sidebar">
        <div class="file-header">
          <span class="file-count">{{ fileStats.total }} 个文件</span>
          <el-button 
            @click="downloadAll" 
            type="primary" 
            size="small"
            :icon="Download">
            全部下载
          </el-button>
        </div>
        
        <div class="file-list">
          <div 
            v-for="(file, index) in (previewData?.files || [])" 
            :key="index"
            :class="['file-item', { 'active': currentFileIndex === index }]"
            @click="selectFile(index)">
            <div class="file-icon">
              <el-icon v-if="isImageFile(file.name)" style="color: #409eff;"><Picture /></el-icon>
              <el-icon v-else-if="isPdfFile(file.name)" style="color: #67c23a;"><DocumentChecked /></el-icon>
              <el-icon v-else style="color: #909399;"><Document /></el-icon>
            </div>
            <div class="file-info">
              <div class="file-name">{{ file.name }}</div>
              <div class="file-size">{{ formatFileSize(file.size) }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- 右侧预览区域 -->
      <div class="preview-area">
        <div class="preview-toolbar">
          <div class="toolbar-left">
            <span v-if="currentFile" class="current-file">{{ currentFile.name }}</span>
          </div>
          <div class="toolbar-right">
            <el-button 
              v-if="currentFile"
              @click="downloadFile(currentFile)" 
              :icon="Download" 
              size="small">
              下载
            </el-button>
            <el-button 
              @click="openFullscreen" 
              :icon="FullScreen" 
              size="small">
              全屏
            </el-button>
          </div>
        </div>

        <div class="preview-content">
          <!-- 图片预览 -->
          <div v-if="currentFile && isImageFile(currentFile.name)" class="image-preview">
            <!-- 图片导航按钮 -->
            <div v-if="imageFiles.length > 1" class="image-nav">
              <button 
                @click="prevImage" 
                :disabled="currentImageIndex === 0"
                class="nav-button prev">
                <el-icon><ArrowLeft /></el-icon>
              </button>
              <button 
                @click="nextImage" 
                :disabled="currentImageIndex === imageFiles.length - 1"
                class="nav-button next">
                <el-icon><ArrowRight /></el-icon>
              </button>
            </div>
            
            <!-- 图片控制工具栏 -->
            <div class="image-toolbar">
              <div class="zoom-controls">
                <button @click="zoomOut" class="zoom-btn">
                  <el-icon><Minus /></el-icon>
                </button>
                <span class="zoom-level">{{ Math.round(zoomLevel * 100) }}%</span>
                <button @click="zoomIn" class="zoom-btn">
                  <el-icon><Plus /></el-icon>
                </button>
                <button @click="resetZoom" class="zoom-btn">
                  <el-icon><Refresh /></el-icon>
                </button>
              </div>
              
              <div v-if="imageFiles.length > 1" class="image-counter">
                {{ currentImageIndex + 1 }} / {{ imageFiles.length }}
              </div>
            </div>
            
            <!-- 图片容器 -->
            <div 
              class="image-container"
              @mousedown="startDrag"
              @wheel="handleWheel"
              ref="imageContainer">
              <img 
                :src="currentFile.url" 
                :alt="currentFile.name"
                ref="imageElement"
                :style="{
                  transform: `scale(${zoomLevel}) translate(${dragOffset.x}px, ${dragOffset.y}px)`,
                  cursor: isDragging ? 'grabbing' : 'grab'
                }"
                @load="onImageLoad"
                @error="onImageError">
            </div>
            
            <!-- 缩略图导航 -->
            <div v-if="imageFiles.length > 1" class="image-thumbnails">
              <div 
                v-for="(image, index) in imageFiles" 
                :key="index"
                :class="['thumbnail', { active: currentImageIndex === index }]"
                @click="selectImage(index)">
                <img :src="image.url" :alt="image.name">
              </div>
            </div>
          </div>

          <!-- PDF预览 -->
          <div v-else-if="currentFile && isPdfFile(currentFile.name)" class="pdf-preview">
            <iframe 
              :src="currentFile.url" 
              frameborder="0" 
              width="100%" 
              height="100%">
            </iframe>
          </div>

          <!-- 其他文件类型 -->
          <div v-else-if="currentFile" class="other-preview">
            <div class="download-prompt">
              <el-icon size="64" style="color: #909399;"><Document /></el-icon>
              <p>{{ currentFile.name }}</p>
              <p class="file-size">{{ formatFileSize(currentFile.size) }}</p>
              <el-button 
                @click="downloadFile(currentFile)" 
                type="primary" 
                :icon="Download">
                下载文件
              </el-button>
            </div>
          </div>

          <!-- 无文件状态 -->
          <div v-else class="no-file">
            <el-icon size="64" style="color: #c0c4cc;"><Document /></el-icon>
            <p>请选择要预览的文件</p>
          </div>
        </div>
      </div>
    </div>
  </el-dialog>
</template>

<script setup>
import { ref, computed, watch, nextTick, onMounted, onUnmounted } from 'vue'
import { ElMessage } from 'element-plus'
import { 
  Download, 
  FullScreen, 
  Picture, 
  Document, 
  Files,
  ArrowLeft,
  ArrowRight,
  ZoomIn,
  ZoomOut,
  Refresh,
  Minus,
  Plus,
  DocumentChecked
} from '@element-plus/icons-vue'

// Props
const props = defineProps({
  visible: {
    type: Boolean,
    default: false
  },
  previewData: {
    type: Object,
    default: () => ({
      noticeTitle: '',
      files: []
    })
  }
})

// Emits
const emit = defineEmits(['update:visible', 'closed'])

// 响应式数据
const dialogVisible = ref(false)
const currentFileIndex = ref(0)
const currentImageIndex = ref(0)
const isFullscreen = ref(false)
const zoomLevel = ref(1)
const dragOffset = ref({ x: 0, y: 0 })
const isDragging = ref(false)
const dragStart = ref({ x: 0, y: 0 })

// 计算属性
const currentFile = computed(() => {
  return props.previewData?.files?.[currentFileIndex.value] || null
})

const imageFiles = computed(() => {
  return props.previewData?.files?.filter(file => isImageFile(file.name)) || []
})

const currentImageFile = computed(() => {
  return imageFiles.value[currentImageIndex.value]
})

const fileStats = computed(() => {
  const files = props.previewData?.files || []
  return {
    total: files.length,
    images: files.filter(f => isImageFile(f.name)).length,
    pdfs: files.filter(f => isPdfFile(f.name)).length,
    others: files.filter(f => !isImageFile(f.name) && !isPdfFile(f.name)).length
  }
})

// 监听 visible 变化
watch(() => props.visible, (newValue) => {
  dialogVisible.value = newValue
  if (newValue) {
    // 默认选择第一个文件
    currentFileIndex.value = 0
    initializeImagePreview()
  }
})

// 监听 dialogVisible 变化
watch(dialogVisible, (newValue) => {
  emit('update:visible', newValue)
})

// 监听文件选择变化
watch(currentFileIndex, (newIndex) => {
  if (currentFile.value && isImageFile(currentFile.value.name)) {
    // 找到当前文件在图片列表中的索引
    const imageIndex = imageFiles.value.findIndex(img => img.name === currentFile.value.name)
    if (imageIndex !== -1) {
      currentImageIndex.value = imageIndex
    }
  }
  resetImageView()
})

// 初始化图片预览
const initializeImagePreview = () => {
  if (currentFile.value && isImageFile(currentFile.value.name)) {
    const imageIndex = imageFiles.value.findIndex(img => img.name === currentFile.value.name)
    if (imageIndex !== -1) {
      currentImageIndex.value = imageIndex
    }
  }
  resetImageView()
}

// 重置图片视图
const resetImageView = () => {
  zoomLevel.value = 1
  dragOffset.value = { x: 0, y: 0 }
  isDragging.value = false
}

// 方法
const handleClose = () => {
  dialogVisible.value = false
  emit('closed')
}

const selectFile = (index) => {
  currentFileIndex.value = index
}

const selectImage = (index) => {
  currentImageIndex.value = index
  // 同时更新文件选择
  const imageFile = imageFiles.value[index]
  const fileIndex = props.previewData.files?.findIndex(f => f.name === imageFile.name)
  if (fileIndex !== -1) {
    currentFileIndex.value = fileIndex
  }
}

const previousImage = () => {
  if (currentImageIndex.value > 0) {
    selectImage(currentImageIndex.value - 1)
  }
}

const prevImage = () => {
  if (currentImageIndex.value > 0) {
    selectImage(currentImageIndex.value - 1)
  }
}

const nextImage = () => {
  if (currentImageIndex.value < imageFiles.value.length - 1) {
    selectImage(currentImageIndex.value + 1)
  }
}

// 缩放控制
const zoomIn = () => {
  zoomLevel.value = Math.min(zoomLevel.value * 1.2, 3)
}

const zoomOut = () => {
  zoomLevel.value = Math.max(zoomLevel.value / 1.2, 0.5)
}

const resetZoom = () => {
  resetImageView()
}

// 滚轮缩放
const handleWheel = (event) => {
  event.preventDefault()
  const delta = event.deltaY
  if (delta < 0) {
    zoomIn()
  } else {
    zoomOut()
  }
}

// 下载文件
const downloadFile = (file) => {
  const link = document.createElement('a')
  link.href = file.url
  link.download = file.name
  link.click()
}



// 全屏预览
const openFullscreen = () => {
  const element = document.querySelector('.preview-content')
  if (element) {
    if (element.requestFullscreen) {
      element.requestFullscreen()
    } else if (element.webkitRequestFullscreen) {
      element.webkitRequestFullscreen()
    } else if (element.msRequestFullscreen) {
      element.msRequestFullscreen()
    }
  }
}

// 拖拽功能
const startDrag = (event) => {
  isDragging.value = true
  dragStart.value = {
    x: event.clientX - dragOffset.value.x,
    y: event.clientY - dragOffset.value.y
  }
  
  const handleMouseMove = (e) => {
    if (!isDragging.value) return
    dragOffset.value = {
      x: e.clientX - dragStart.value.x,
      y: e.clientY - dragStart.value.y
    }
  }
  
  const handleMouseUp = () => {
    isDragging.value = false
    document.removeEventListener('mousemove', handleMouseMove)
    document.removeEventListener('mouseup', handleMouseUp)
  }
  
  document.addEventListener('mousemove', handleMouseMove)
  document.addEventListener('mouseup', handleMouseUp)
}



// 键盘控制
const handleKeyDown = (event) => {
  if (!currentFile.value || !isImageFile(currentFile.value.name)) return
  
  switch (event.key) {
    case 'ArrowLeft':
      event.preventDefault()
      previousImage()
      break
    case 'ArrowRight':
      event.preventDefault()
      nextImage()
      break
    case '+':
    case '=':
      event.preventDefault()
      zoomIn()
      break
    case '-':
      event.preventDefault()
      zoomOut()
      break
    case '0':
      event.preventDefault()
      resetZoom()
      break
  }
}

const downloadCurrentFile = () => {
  if (!currentFile.value) {
    ElMessage.warning('请先选择要下载的文件')
    return
  }
  
  const link = document.createElement('a')
  link.href = currentFile.value.url
  link.download = currentFile.value.name
  link.target = '_blank'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
}

const downloadAll = () => {
  const files = props.previewData.files || []
  if (files.length === 0) {
    ElMessage.warning('没有可下载的文件')
    return
  }
  
  files.forEach(file => {
    const link = document.createElement('a')
    link.href = file.url
    link.download = file.name
    link.target = '_blank'
    document.body.appendChild(link)
    link.click()
    document.body.removeChild(link)
  })
  
  ElMessage.success(`开始下载 ${files.length} 个文件`)
}

const toggleFullscreen = () => {
  if (!document.fullscreenElement) {
    const element = document.querySelector('.preview-content')
    if (element.requestFullscreen) {
      element.requestFullscreen()
      isFullscreen.value = true
    }
  } else {
    if (document.exitFullscreen) {
      document.exitFullscreen()
      isFullscreen.value = false
    }
  }
}

// 文件类型判断
const isImageFile = (filename) => {
  return /\.(jpg|jpeg|png|gif|bmp|webp|svg|tif|tiff)$/i.test(filename)
}

const isPdfFile = (filename) => {
  return /\.pdf$/i.test(filename)
}

// 格式化文件大小
const formatFileSize = (size) => {
  if (!size) return '0 B'
  const units = ['B', 'KB', 'MB', 'GB']
  let index = 0
  while (size >= 1024 && index < units.length - 1) {
    size /= 1024
    index++
  }
  return `${size.toFixed(1)} ${units[index]}`
}

// 图片加载事件
const onImageLoad = () => {
  console.log('图片加载成功')
}

const onImageError = () => {
  console.log('图片加载失败')
  ElMessage.error('图片加载失败')
}

// 挂载时添加键盘事件监听
onMounted(() => {
  document.addEventListener('keydown', handleKeyDown)
})

onUnmounted(() => {
  document.removeEventListener('keydown', handleKeyDown)
})
</script>

<style scoped>
.notice-preview-dialog {
  --preview-bg: #f8f9fa;
  --sidebar-width: 280px;
  --border-color: #e1e5e9;
  --text-primary: #2c3e50;
  --text-secondary: #6c757d;
}

.notice-preview-dialog :deep(.el-dialog__body) {
  padding: 0;
  height: 90vh;
}

.preview-container {
  display: flex;
  height: 100%;
  background: var(--preview-bg);
}

/* 左侧文件列表 - 简化版 */
.file-sidebar {
  width: var(--sidebar-width);
  background: white;
  border-right: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
}

.file-header {
  padding: 16px;
  border-bottom: 1px solid var(--border-color);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.file-count {
  font-size: 14px;
  color: var(--text-primary);
  font-weight: 500;
}

.file-list {
  flex: 1;
  overflow-y: auto;
  padding: 8px;
}

.file-item {
  display: flex;
  align-items: center;
  padding: 8px 12px;
  border-radius: 6px;
  cursor: pointer;
  transition: all 0.2s;
  margin-bottom: 4px;
}

.file-item:hover {
  background: #f8f9fa;
}

.file-item.active {
  background: #e3f2fd;
  border-left: 3px solid #1976d2;
}

.file-icon {
  margin-right: 12px;
  font-size: 20px;
}

.file-info {
  flex: 1;
  min-width: 0;
}

.file-name {
  font-size: 13px;
  color: var(--text-primary);
  margin-bottom: 4px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.file-size {
  font-size: 12px;
  color: var(--text-secondary);
}

/* 右侧预览区域 - 核心部分 */
.preview-area {
  flex: 1;
  display: flex;
  flex-direction: column;
  background: white;
  min-height: 0; /* 允许flex子元素缩小 */
}

.preview-toolbar {
  padding: 12px 16px;
  border-bottom: 1px solid var(--border-color);
  display: flex;
  justify-content: space-between;
  align-items: center;
  background: white;
  flex-shrink: 0; /* 防止工具栏被压缩 */
}

.toolbar-left {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 16px;
}

.current-file {
  font-size: 14px;
  color: var(--text-primary);
  font-weight: 500;
}

.image-nav-info {
  font-size: 12px;
  color: var(--text-secondary);
  background: #f0f2f5;
  padding: 2px 8px;
  border-radius: 4px;
}

.toolbar-right {
  display: flex;
  gap: 8px;
  align-items: center;
}

.zoom-level {
  font-size: 12px;
  color: var(--text-secondary);
  margin: 0 4px;
  min-width: 40px;
  text-align: center;
}

/* 预览内容区域 - 主要部分 */
.preview-content {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  position: relative;
  outline: none;
  min-height: 0; /* 允许flex子元素缩小 */
}

/* PDF预览 - 最大化高度 */
.pdf-preview {
  width: 100%;
  height: 100%;
  position: relative;
  display: flex;
  flex-direction: column;
}

.pdf-preview iframe {
  width: 100%;
  height: 100%;
  border: none;
  background: white;
  flex: 1;
}

/* 图片预览 */
.image-preview {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  background: #f8f9fa;
  position: relative;
}

.image-nav {
  position: absolute;
  top: 50%;
  left: 0;
  right: 0;
  z-index: 10;
  display: flex;
  justify-content: space-between;
  padding: 0 20px;
  transform: translateY(-50%);
  pointer-events: none;
}

.nav-button {
  pointer-events: auto;
  width: 48px;
  height: 48px;
  border-radius: 50%;
  background: rgba(0, 0, 0, 0.6);
  border: none;
  color: white;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  transition: all 0.3s;
}

.nav-button:hover {
  background: rgba(0, 0, 0, 0.8);
  transform: scale(1.1);
}

.nav-button:disabled {
  background: rgba(0, 0, 0, 0.3);
  cursor: not-allowed;
  transform: none;
}

.image-toolbar {
  position: absolute;
  top: 20px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 10;
  background: rgba(0, 0, 0, 0.7);
  border-radius: 20px;
  padding: 8px 16px;
  display: flex;
  align-items: center;
  gap: 16px;
}

.zoom-controls {
  display: flex;
  align-items: center;
  gap: 8px;
}

.zoom-btn {
  width: 32px;
  height: 32px;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.2);
  border: none;
  color: white;
  cursor: pointer;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 16px;
  transition: all 0.3s;
}

.zoom-btn:hover {
  background: rgba(255, 255, 255, 0.3);
}

.zoom-level {
  color: white;
  font-size: 14px;
  min-width: 50px;
  text-align: center;
}

.image-counter {
  color: white;
  font-size: 14px;
  background: rgba(255, 255, 255, 0.1);
  padding: 4px 8px;
  border-radius: 12px;
}

.image-container {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  position: relative;
}

.image-container img {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
  transition: transform 0.3s;
}

.image-thumbnails {
  position: absolute;
  bottom: 20px;
  left: 50%;
  transform: translateX(-50%);
  display: flex;
  gap: 8px;
  background: rgba(0, 0, 0, 0.7);
  padding: 8px;
  border-radius: 8px;
  max-width: 90%;
  overflow-x: auto;
}

.thumbnail {
  width: 50px;
  height: 50px;
  border-radius: 4px;
  overflow: hidden;
  cursor: pointer;
  border: 2px solid transparent;
  transition: all 0.3s;
}

.thumbnail.active {
  border-color: #1976d2;
}

.thumbnail img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.thumbnail:hover {
  transform: scale(1.1);
}

/* 其他文件预览 */
.other-preview {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}

.download-prompt {
  text-align: center;
  padding: 40px;
}

.download-prompt p {
  margin: 16px 0;
  color: var(--text-primary);
}

.download-prompt .file-size {
  color: var(--text-secondary);
  font-size: 14px;
}

/* 无文件状态 */
.no-file {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
}

.no-file p {
  margin-top: 16px;
  font-size: 16px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .notice-preview-dialog {
    --sidebar-width: 250px;
  }
  
  .preview-container {
    flex-direction: column;
  }
  
  .file-sidebar {
    width: 100%;
    height: 200px;
    border-right: none;
    border-bottom: 1px solid var(--border-color);
  }
  
  .file-list {
    flex-direction: row;
    overflow-x: auto;
  }
  
  .file-item {
    min-width: 200px;
  }
  
  .image-nav {
    padding: 0 10px;
  }
  
  .nav-button {
    width: 40px;
    height: 40px;
  }
}
</style> 