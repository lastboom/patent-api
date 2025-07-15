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
        // 否则从API获取
        await fetchPreviewData(noticeData.id, noticeData)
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
      const response = await noticeApi.getNoticePreview(noticeId)
      if (response.data && response.data.pdfFiles && response.data.pdfFiles.length > 0) {
        previewData.value = {
          noticeTitle: noticeData?.notice_type || '通知书预览',
          noticeType: noticeData?.notice_type || '',
          issueDate: formatDate(noticeData?.issue_date),
          status: noticeData?.status || '待处理',
          files: response.data.pdfFiles.map(file => ({
            name: file.name,
            url: `/api/notice/file/?path=${encodeURIComponent(file.path)}`,
            size: file.size || 0,
            type: file.type || ''
          }))
        }
      } else {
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
      files: (noticeData.attachments || []).map(attachment => ({
        name: attachment.file_name || attachment.filename,
        url: `/api/notice/file/?path=${encodeURIComponent(attachment.file_path || attachment.relative_path)}`,
        size: attachment.file_size || attachment.size || 0,
        type: attachment.file_type || ''
      }))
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
      files: attachments.map(attachment => ({
        name: attachment.filename || attachment.file_name,
        url: attachment.previewUrl || `/api/notice/file/?path=${encodeURIComponent(attachment.file_path || attachment.relative_path)}`,
        size: attachment.size || attachment.file_size || 0,
        type: attachment.file_type || ''
      }))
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
    files: attachments.map(attachment => ({
      name: attachment.filename || attachment.file_name,
      url: attachment.previewUrl || `/api/notice/file/?path=${encodeURIComponent(attachment.file_path || attachment.relative_path)}`,
      size: attachment.size || attachment.file_size || 0,
      type: attachment.file_type || ''
    }))
  }
}

// 获取文件预览URL的工具函数
export function getFilePreviewUrl(filePath) {
  return `/api/notice/file/?path=${encodeURIComponent(filePath)}`
}

// 获取文件下载URL的工具函数
export function getFileDownloadUrl(filePath) {
  return `/api/notice/file/?path=${encodeURIComponent(filePath)}&disposition=attachment`
} 