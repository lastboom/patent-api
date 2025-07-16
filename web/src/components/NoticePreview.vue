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
                class="nav-button prev"
                title="上一张 (←)">
                <el-icon><ArrowLeft /></el-icon>
              </button>
              <button 
                @click="nextImage" 
                :disabled="currentImageIndex === imageFiles.length - 1"
                class="nav-button next"
                title="下一张 (→)">
                <el-icon><ArrowRight /></el-icon>
              </button>
            </div>
            
            <!-- 图片控制工具栏 -->
            <div class="image-toolbar">
              <div class="zoom-controls">
                <button @click="zoomOut" class="zoom-btn" title="缩小 (-)">
                  <el-icon><Minus /></el-icon>
                </button>
                <span class="zoom-level">{{ Math.round(zoomLevel * 100) }}%</span>
                <button @click="zoomIn" class="zoom-btn" title="放大 (+)">
                  <el-icon><Plus /></el-icon>
                </button>
                <button @click="resetZoom" class="zoom-btn" title="重置 (0)">
                  <el-icon><Refresh /></el-icon>
                </button>
                <button @click="fitToScreen" class="zoom-btn" title="适应屏幕 (F)">
                  <el-icon><FullScreen /></el-icon>
                </button>
              </div>
              
              <div class="image-info">
                <div v-if="imageFiles.length > 1" class="image-counter">
                  {{ currentImageIndex + 1 }} / {{ imageFiles.length }}
                </div>
                <div v-if="isImageLoaded" class="image-size">
                  {{ originalImageSize.width }} × {{ originalImageSize.height }}
                </div>
              </div>
            </div>
            
            <!-- 图片容器 -->
            <div 
              class="image-container"
              @mousedown="startDrag"
              @wheel="handleWheel"
              ref="imageContainer">
              <img 
                :src="getImagePreviewUrl(currentImageFile || currentFile)" 
                :alt="currentImageFile?.name || currentFile?.name"
                ref="imageElement"
                :style="{
                  transform: `scale(${zoomLevel}) translate(${dragOffset.x}px, ${dragOffset.y}px)`,
                  cursor: isDragging ? 'grabbing' : (zoomLevel > 1 ? 'grab' : 'default')
                }"
                @load="onImageLoad"
                @error="onImageError"
                @dblclick="handleImageDoubleClick">
              
              <!-- 加载中指示器 -->
              <div v-if="!isImageLoaded" class="image-loading">
                <el-icon class="loading-icon"><Loading /></el-icon>
                <span>加载中...</span>
              </div>
            </div>
            
            <!-- 缩略图导航 -->
            <div v-if="imageFiles.length > 1" class="image-thumbnails">
              <div class="thumbnail-scroll">
                <div 
                  v-for="(image, index) in imageFiles" 
                  :key="index"
                  :class="['thumbnail', { active: currentImageIndex === index }]"
                  @click="selectImage(index)">
                  <img :src="image.url" :alt="image.name">
                  <div class="thumbnail-overlay">
                    <span class="thumbnail-number">{{ index + 1 }}</span>
                  </div>
                </div>
              </div>
            </div>
            
            <!-- 快捷键提示 -->
            <div class="keyboard-shortcuts">
              <div class="shortcut-item">
                <kbd>←</kbd> <kbd>→</kbd> 切换图片
              </div>
              <div class="shortcut-item">
                <kbd>+</kbd> <kbd>-</kbd> 缩放
              </div>
              <div class="shortcut-item">
                <kbd>F</kbd> 适应屏幕
              </div>
              <div class="shortcut-item">
                <kbd>0</kbd> 重置
              </div>
              <div class="shortcut-item">
                <kbd>Esc</kbd> 关闭
              </div>
            </div>
          </div>

          <!-- PDF预览 - 最大化高度 -->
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
              <el-button type="primary" @click="downloadFile(currentFile)">
                <el-icon><Download /></el-icon>
                下载文件
              </el-button>
            </div>
          </div>

          <!-- 空状态 -->
          <div v-else class="empty-preview">
            <el-icon size="64" style="color: #ccc;"><Picture /></el-icon>
            <p>请选择文件进行预览</p>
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
  DocumentChecked,
  Loading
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
const imageElement = ref(null)
const imageContainer = ref(null)
const originalImageSize = ref({ width: 0, height: 0 })
const isImageLoaded = ref(false)

// 计算属性
const currentFile = computed(() => {
  const file = props.previewData?.files?.[currentFileIndex.value] || null
  return file
})

const imageFiles = computed(() => {
  const files = props.previewData?.files || []
  const images = files.filter(file => isImageFile(file.name))
  return images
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

// 监听图片变化
watch(currentImageIndex, () => {
  resetImageView()
  isImageLoaded.value = false
})

// 重置图片视图
const resetImageView = () => {
  zoomLevel.value = 1
  dragOffset.value = { x: 0, y: 0 }
  isDragging.value = false
}

// 初始化图片预览
const initializeImagePreview = () => {
  if (currentFile.value && isImageFile(currentFile.value.name)) {
    const imageIndex = imageFiles.value.findIndex(img => img.name === currentFile.value.name)
    if (imageIndex !== -1) {
      currentImageIndex.value = imageIndex
    }
  }
  resetImageView()
  preloadImages()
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
  zoomLevel.value = Math.min(zoomLevel.value * 1.25, 5) // 增加最大缩放倍数
}

const zoomOut = () => {
  zoomLevel.value = Math.max(zoomLevel.value / 1.25, 0.25) // 减少最小缩放倍数
}

const resetZoom = () => {
  zoomLevel.value = 1
  dragOffset.value = { x: 0, y: 0 }
  isDragging.value = false
}

// 适应屏幕大小
const fitToScreen = () => {
  if (!imageContainer.value || !isImageLoaded.value) return
  
  const containerWidth = imageContainer.value.clientWidth
  const containerHeight = imageContainer.value.clientHeight
  const imageWidth = originalImageSize.value.width
  const imageHeight = originalImageSize.value.height
  
  const scaleX = containerWidth / imageWidth
  const scaleY = containerHeight / imageHeight
  const scale = Math.min(scaleX, scaleY, 1) // 不超过100%
  
  zoomLevel.value = scale
  dragOffset.value = { x: 0, y: 0 }
}

// 增强的滚轮缩放
const handleWheel = (event) => {
  event.preventDefault()
  const delta = event.deltaY
  const zoomSpeed = 0.1
  
  if (delta < 0) {
    zoomLevel.value = Math.min(zoomLevel.value + zoomSpeed, 5)
  } else {
    zoomLevel.value = Math.max(zoomLevel.value - zoomSpeed, 0.25)
  }
}

// 增强的拖拽功能
const startDrag = (event) => {
  if (zoomLevel.value <= 1) return // 只有放大时才能拖拽
  
  event.preventDefault()
  isDragging.value = true
  dragStart.value = {
    x: event.clientX - dragOffset.value.x,
    y: event.clientY - dragOffset.value.y
  }
  
  const handleMouseMove = (e) => {
    if (!isDragging.value) return
    
    const newX = e.clientX - dragStart.value.x
    const newY = e.clientY - dragStart.value.y
    
    // 限制拖拽范围
    const maxOffset = 200 * zoomLevel.value
    dragOffset.value = {
      x: Math.max(-maxOffset, Math.min(maxOffset, newX)),
      y: Math.max(-maxOffset, Math.min(maxOffset, newY))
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

// 增强的键盘控制
const handleKeyDown = (event) => {
  if (!dialogVisible.value) return
  
  switch (event.key) {
    case 'ArrowLeft':
      event.preventDefault()
      if (imageFiles.value.length > 1) {
        prevImage()
      }
      break
    case 'ArrowRight':
      event.preventDefault()
      if (imageFiles.value.length > 1) {
        nextImage()
      }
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
    case 'f':
    case 'F':
      event.preventDefault()
      fitToScreen()
      break
    case 'Escape':
      event.preventDefault()
      handleClose()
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
const onImageLoad = (event) => {
  isImageLoaded.value = true
  const img = event.target
  originalImageSize.value = {
    width: img.naturalWidth,
    height: img.naturalHeight
  }
}

const onImageError = (event) => {
  ElMessage.error('图片加载失败: ' + event.target.src)
  
  // 尝试重新加载图片
  setTimeout(() => {
    if (event.target && currentImageFile.value) {
      event.target.src = currentImageFile.value.url
    }
  }, 1000)
}

// 图片预加载
const preloadImages = () => {
  imageFiles.value.forEach(file => {
    const img = new Image()
    img.src = file.url
  })
}

// 下载文件
const downloadFile = (file) => {
  const link = document.createElement('a')
  link.href = file.url
  link.download = file.name
  link.target = '_blank'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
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

// 获取文件图标
const getFileIcon = (filename) => {
  const ext = filename.split('.').pop().toLowerCase()
  if (['jpg', 'jpeg', 'png', 'gif', 'bmp', 'webp', 'svg', 'tif', 'tiff'].includes(ext)) {
    return 'Picture'
  } else if (ext === 'pdf') {
    return 'DocumentChecked'
  } else {
    return 'Document'
  }
}

// 双击切换缩放
const handleImageDoubleClick = () => {
  if (zoomLevel.value === 1) {
    zoomLevel.value = 2
  } else {
    resetZoom()
  }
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
  min-height: 0;
}

.pdf-preview iframe {
  width: 100%;
  height: 100%;
  border: none;
  background: white;
  flex: 1;
  min-height: 800px; /* 确保PDF有足够的高度 */
}

/* 图片工具栏 */
.image-toolbar {
  position: absolute;
  top: 20px;
  right: 20px;
  z-index: 10;
  background: rgba(0, 0, 0, 0.7);
  border-radius: 12px;
  padding: 8px 12px;
  display: flex;
  align-items: center;
  gap: 16px;
  color: white;
  font-size: 14px;
}

.zoom-controls {
  display: flex;
  align-items: center;
  gap: 8px;
}

.zoom-btn {
  background: rgba(255, 255, 255, 0.2);
  border: none;
  border-radius: 6px;
  padding: 6px 8px;
  color: white;
  cursor: pointer;
  transition: all 0.2s;
  display: flex;
  align-items: center;
  justify-content: center;
  min-width: 32px;
  height: 32px;
}

.zoom-btn:hover {
  background: rgba(255, 255, 255, 0.3);
}

.zoom-btn:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

.zoom-level {
  font-size: 12px;
  color: rgba(255, 255, 255, 0.9);
  min-width: 40px;
  text-align: center;
}

/* 图片导航按钮 */
.image-nav {
  position: absolute;
  top: 50%;
  left: 0;
  right: 0;
  transform: translateY(-50%);
  z-index: 10;
  pointer-events: none;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 20px;
}

.nav-button {
  background: rgba(0, 0, 0, 0.7);
  border: none;
  border-radius: 50%;
  width: 48px;
  height: 48px;
  color: white;
  cursor: pointer;
  transition: all 0.3s;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  pointer-events: auto;
}

.nav-button:hover {
  background: rgba(0, 0, 0, 0.9);
  transform: scale(1.1);
}

.nav-button:disabled {
  opacity: 0.3;
  cursor: not-allowed;
}

.nav-button:disabled:hover {
  transform: none;
}

.image-counter {
  color: white;
  font-size: 14px;
  background: rgba(255, 255, 255, 0.1);
  padding: 4px 8px;
  border-radius: 12px;
}

.image-info {
  position: absolute;
  bottom: 20px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 10;
  background: rgba(0, 0, 0, 0.7);
  border-radius: 12px;
  padding: 4px 12px;
  display: flex;
  align-items: center;
  gap: 10px;
  color: white;
  font-size: 12px;
}

.image-size {
  color: rgba(255, 255, 255, 0.8);
}

/* 加载和错误状态 */
.image-loading {
  position: absolute;
  top: 50%;
  left: 50%;
  transform: translate(-50%, -50%);
  z-index: 10;
  display: flex;
  flex-direction: column;
  align-items: center;
  color: #666;
  font-size: 14px;
}

.loading-icon {
  font-size: 36px;
  margin-bottom: 8px;
  animation: spin 1s linear infinite;
}

@keyframes spin {
  0% { transform: rotate(0deg); }
  100% { transform: rotate(360deg); }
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

.image-container {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
  overflow: hidden;
  position: relative;
  background: #f8f9fa;
}

.image-container img {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
  transition: transform 0.3s ease;
  user-select: none;
}

/* 缩略图导航 */
.image-thumbnails {
  position: absolute;
  bottom: 20px;
  left: 50%;
  transform: translateX(-50%);
  z-index: 10;
  background: rgba(0, 0, 0, 0.7);
  border-radius: 12px;
  padding: 8px;
  max-width: 80%;
  overflow-x: auto;
}

.thumbnail-scroll {
  display: flex;
  gap: 8px;
  padding-right: 8px;
}

.thumbnail {
  width: 60px;
  height: 40px;
  border-radius: 6px;
  overflow: hidden;
  cursor: pointer;
  border: 2px solid transparent;
  transition: all 0.3s;
  position: relative;
  flex-shrink: 0;
}

.thumbnail img {
  width: 100%;
  height: 100%;
  object-fit: cover;
}

.thumbnail.active {
  border-color: #409eff;
  transform: scale(1.1);
}

.thumbnail-overlay {
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
  height: 100%;
  background: rgba(0, 0, 0, 0.5);
  border-radius: 4px;
  display: flex;
  align-items: center;
  justify-content: center;
  opacity: 0;
  transition: opacity 0.3s;
}

.thumbnail:hover .thumbnail-overlay {
  opacity: 1;
}

.thumbnail-number {
  color: white;
  font-size: 12px;
  font-weight: bold;
}

/* 其他文件预览 */
.other-preview {
  width: 100%;
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
  background: #f8f9fa;
}

.download-prompt {
  text-align: center;
  padding: 40px;
  background: white;
  border-radius: 12px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  max-width: 400px;
}

.download-prompt p {
  margin: 16px 0;
  color: #333;
  font-size: 16px;
}

.download-prompt .file-size {
  color: #666;
  font-size: 14px;
}

/* 无文件状态 */
.empty-preview {
  width: 100%;
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  color: var(--text-secondary);
}

.empty-preview p {
  margin-top: 16px;
  font-size: 16px;
}

/* 快捷键提示 */
.keyboard-shortcuts {
  position: absolute;
  top: 10px;
  left: 10px;
  background: rgba(0, 0, 0, 0.7);
  color: white;
  padding: 8px 12px;
  border-radius: 8px;
  font-size: 12px;
  z-index: 10;
  display: flex;
  flex-direction: column;
  gap: 4px;
  transition: opacity 0.3s;
}

.keyboard-shortcuts:hover {
  opacity: 0.9;
}

.shortcut-item {
  display: flex;
  align-items: center;
  gap: 4px;
}

.shortcut-item kbd {
  display: inline-block;
  padding: 2px 4px;
  font-size: 0.8em;
  font-family: 'Monaco', 'Menlo', monospace;
  font-weight: 700;
  line-height: 1;
  color: #fff;
  background-color: #333;
  border-radius: 3px;
  box-shadow: inset 0 -1px 0 #444;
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