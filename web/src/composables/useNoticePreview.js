import { ref, computed } from 'vue'
import { ElMessage } from 'element-plus'
import { noticeApi } from '@/services/api'
import { formatDate } from '@/utils/common'

export function useNoticePreview() {
  // 响应式状态
  const visible = ref(false)
  const previewData = ref(null)
  const loading = ref(false)

  // 打开预览
  const openPreview = async (noticeData) => {
    loading.value = true
    visible.value = true
    
    try {
      // 如果有附件数据，直接使用
      if (noticeData.attachments && noticeData.attachments.length > 0) {
        previewData.value = transformNoticeData(noticeData)
      } else {
        // 否则从API获取 - 兼容大小写ID字段
        const noticeId = noticeData.id || noticeData.ID
        await fetchPreviewData(noticeId, noticeData)
      }
    } catch (error) {
      console.error('打开预览失败:', error)
      ElMessage.error('打开预览失败')
      visible.value = false
    } finally {
      loading.value = false
    }
  }

  // 从API获取预览数据
  const fetchPreviewData = async (noticeId, noticeData) => {
    try {
      console.log('📍 fetchPreviewData 开始:', { noticeId, noticeData })
      const response = await noticeApi.getNoticePreview(noticeId)
      console.log('📍 API响应:', response)
      
      let allFiles = []
      
      // 收集所有文件，包括PDF和其他类型
      if (response.data) {
        console.log('📍 response.data:', response.data)
        
        // 处理pdfFiles字段
        if (response.data.pdfFiles && response.data.pdfFiles.length > 0) {
          console.log('📍 找到pdfFiles:', response.data.pdfFiles)
          allFiles = allFiles.concat(response.data.pdfFiles)
        }
        
        // 处理其他可能的文件字段
        if (response.data.files && response.data.files.length > 0) {
          console.log('📍 找到files:', response.data.files)
          allFiles = allFiles.concat(response.data.files)
        }
        
        // 处理imageFiles字段
        if (response.data.imageFiles && response.data.imageFiles.length > 0) {
          console.log('📍 找到imageFiles:', response.data.imageFiles)
          allFiles = allFiles.concat(response.data.imageFiles)
        }
        
        // 处理attachments字段
        if (response.data.attachments && response.data.attachments.length > 0) {
          console.log('📍 找到attachments:', response.data.attachments)
          allFiles = allFiles.concat(response.data.attachments)
        }
        
        // 如果直接是文件数组
        if (Array.isArray(response.data) && response.data.length > 0) {
          console.log('📍 response.data是数组:', response.data)
          allFiles = allFiles.concat(response.data)
        }
      }
      
      console.log('📍 收集到的文件:', allFiles)
      
      if (allFiles.length > 0) {
        const processedFiles = allFiles.map(file => {
          const filePath = file.path || file.file_path || file.relative_path
          const fileName = file.name || file.file_name || file.filename
          const fileType = file.type || file.file_type || ''
          
          console.log('📍 处理文件:', { file, filePath, fileName, fileType })
          
          // 处理文件URL - 对TIF文件添加转换参数
          let fileUrl = `/api/notice/file/?path=${encodeURIComponent(filePath)}`
          
          // 检查是否为TIF文件，需要添加转换参数
          let ext = ''
          if (fileType) {
            ext = fileType.toLowerCase()
            if (ext && !ext.startsWith('.')) {
              ext = '.' + ext
            }
          } else if (fileName) {
            const dotIndex = fileName.lastIndexOf('.')
            if (dotIndex !== -1) {
              ext = fileName.substring(dotIndex).toLowerCase()
            }
          }
          
          // 对TIF文件添加转换参数 - 支持多种格式
          if (ext === '.tif' || ext === '.tiff') {
            fileUrl += '&convert=png'
          }
          
          console.log('📍 生成的文件URL:', fileUrl, '文件类型:', ext)
          
          return {
            name: fileName,
            url: fileUrl,
            size: file.size || file.file_size || 0,
            type: fileType
          }
        })
        
        previewData.value = {
          noticeTitle: noticeData?.notice_type || '通知书预览',
          noticeType: noticeData?.notice_type || '',
          issueDate: formatDate(noticeData?.issue_date),
          status: noticeData?.status || '待处理',
          files: processedFiles
        }
        
        console.log('📍 最终预览数据:', previewData.value)
      } else {
        console.log('📍 没有找到附件文件')
        ElMessage.warning('该通知书暂无附件文件')
        visible.value = false
      }
    } catch (error) {
      console.error('获取通知书预览失败:', error)
      ElMessage.error('获取通知书预览失败')
      visible.value = false
    }
  }

  // 转换通知书数据格式
  const transformNoticeData = (noticeData) => {
    return {
      noticeTitle: noticeData.notice_type || noticeData.tongzhislx || '通知书预览',
      noticeType: noticeData.notice_type || noticeData.tongzhislx || '',
      issueDate: formatDate(noticeData.issue_date || noticeData.fawenrq),
      status: noticeData.status || '待处理',
      files: (noticeData.attachments || []).map(attachment => {
        const filePath = attachment.file_path || attachment.relative_path
        const fileName = attachment.file_name || attachment.filename
        const fileType = attachment.file_type || ''
        
        // 处理文件URL - 对TIF文件添加转换参数
        let fileUrl = `/api/notice/file/?path=${encodeURIComponent(filePath)}`
        
        // 检查是否为TIF文件，需要添加转换参数
        let ext = ''
        if (fileType) {
          ext = fileType.toLowerCase()
          if (ext && !ext.startsWith('.')) {
            ext = '.' + ext
          }
        } else if (fileName) {
          const dotIndex = fileName.lastIndexOf('.')
          if (dotIndex !== -1) {
            ext = fileName.substring(dotIndex).toLowerCase()
          }
        }
        
        if (ext === '.tif' || ext === '.tiff') {
          fileUrl += '&convert=png'
        }
        
        return {
          name: fileName,
          url: fileUrl,
          size: attachment.file_size || attachment.size || 0,
          type: fileType
        }
      })
    }
  }

  // 关闭预览
  const closePreview = () => {
    visible.value = false
    previewData.value = null
  }

  // 处理对话框关闭
  const handleDialogClose = () => {
    closePreview()
  }

  // 从通知书详情页的附件数据打开预览
  const openPreviewFromAttachments = (noticeData, attachments) => {
    const transformedData = {
      noticeTitle: noticeData.notice_type || '通知书预览',
      noticeType: noticeData.notice_type || '',
      issueDate: formatDate(noticeData.issue_date),
      status: noticeData.status || '待处理',
      files: attachments.map(attachment => {
        const filePath = attachment.file_path || attachment.relative_path
        const fileName = attachment.filename || attachment.file_name
        const fileType = attachment.file_type || ''
        
        // 如果已经有 previewUrl，直接使用
        if (attachment.previewUrl) {
          return {
            name: fileName,
            url: attachment.previewUrl,
            size: attachment.size || attachment.file_size || 0,
            type: fileType
          }
        }
        
        // 否则构建URL - 对TIF文件添加转换参数
        let fileUrl = `/api/notice/file/?path=${encodeURIComponent(filePath)}`
        
        // 检查是否为TIF文件，需要添加转换参数
        let ext = ''
        if (fileType) {
          ext = fileType.toLowerCase()
          if (ext && !ext.startsWith('.')) {
            ext = '.' + ext
          }
        } else if (fileName) {
          const dotIndex = fileName.lastIndexOf('.')
          if (dotIndex !== -1) {
            ext = fileName.substring(dotIndex).toLowerCase()
          }
        }
        
        if (ext === '.tif' || ext === '.tiff') {
          fileUrl += '&convert=png'
        }
        
        return {
          name: fileName,
          url: fileUrl,
          size: attachment.size || attachment.file_size || 0,
          type: fileType
        }
      })
    }
    
    previewData.value = transformedData
    visible.value = true
  }

  // 从表格行数据打开预览
  const openPreviewFromTableRow = (rowData) => {
    openPreview(rowData)
  }

  // 刷新预览数据
  const refreshPreviewData = async () => {
    if (previewData.value && previewData.value.noticeId) {
      await fetchPreviewData(previewData.value.noticeId, previewData.value)
    }
  }

  return {
    // 状态
    visible,
    previewData,
    loading,
    
    // 方法
    openPreview,
    closePreview,
    handleDialogClose,
    openPreviewFromAttachments,
    openPreviewFromTableRow,
    refreshPreviewData
  }
}

// 单独的预览数据转换工具函数
export function transformAttachmentData(attachments, noticeData) {
  return {
    noticeTitle: noticeData?.notice_type || '通知书预览',
    noticeType: noticeData?.notice_type || '',
    issueDate: formatDate(noticeData?.issue_date),
    status: noticeData?.status || '待处理',
    files: attachments.map(attachment => {
      const filePath = attachment.file_path || attachment.relative_path
      const fileName = attachment.filename || attachment.file_name
      const fileType = attachment.file_type || ''
      
      // 如果已经有 previewUrl，直接使用
      if (attachment.previewUrl) {
        return {
          name: fileName,
          url: attachment.previewUrl,
          size: attachment.size || attachment.file_size || 0,
          type: fileType
        }
      }
      
      // 否则构建URL - 对TIF文件添加转换参数
      let fileUrl = `/api/notice/file/?path=${encodeURIComponent(filePath)}`
      
      // 检查是否为TIF文件，需要添加转换参数
      let ext = ''
      if (fileType) {
        ext = fileType.toLowerCase()
        if (ext && !ext.startsWith('.')) {
          ext = '.' + ext
        }
      } else if (fileName) {
        const dotIndex = fileName.lastIndexOf('.')
        if (dotIndex !== -1) {
          ext = fileName.substring(dotIndex).toLowerCase()
        }
      }
      
      if (ext === '.tif' || ext === '.tiff') {
        fileUrl += '&convert=png'
      }
      
      return {
        name: fileName,
        url: fileUrl,
        size: attachment.size || attachment.file_size || 0,
        type: fileType
      }
    })
  }
}

// 获取文件预览URL的工具函数
export function getFilePreviewUrl(filePath, fileName = '') {
  let fileUrl = `/api/notice/file/?path=${encodeURIComponent(filePath)}`
  
  // 检查是否为TIF文件，需要添加转换参数
  if (fileName) {
    const dotIndex = fileName.lastIndexOf('.')
    if (dotIndex !== -1) {
      const ext = fileName.substring(dotIndex).toLowerCase()
      if (ext === '.tif' || ext === '.tiff') {
        fileUrl += '&convert=png'
      }
    }
  }
  
  return fileUrl
}

// 获取文件下载URL的工具函数
export function getFileDownloadUrl(filePath, fileName = '') {
  return `/api/notice/file/?path=${encodeURIComponent(filePath)}&disposition=attachment`
} 