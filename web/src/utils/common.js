// 公共工具函数

import { ElMessage, ElMessageBox } from 'element-plus'

/**
 * 格式化日期
 * @param {string|Date} date - 日期
 * @param {string} format - 格式类型 'date' | 'datetime' | 'time'
 * @returns {string} 格式化后的日期字符串
 */
export const formatDate = (date, format = 'date') => {
  if (!date) return '-'
  
  const d = new Date(date)
  
  if (format === 'date') {
    return d.toLocaleDateString('zh-CN')
  } else if (format === 'datetime') {
    return d.toLocaleString('zh-CN')
  } else if (format === 'time') {
    return d.toLocaleTimeString('zh-CN')
  }
  
  return d.toLocaleDateString('zh-CN')
}

/**
 * 格式化数字，添加千分位分隔符
 * @param {number} number - 数字
 * @returns {string} 格式化后的数字字符串
 */
export const formatNumber = (number) => {
  if (!number && number !== 0) return '0'
  return number.toString().replace(/\B(?=(\d{3})+(?!\d))/g, ',')
}

/**
 * 获取状态标签类型
 * @param {string} status - 状态值
 * @returns {string} Element Plus 标签类型
 */
export const getStatusTagType = (status) => {
  const statusMap = {
    'active': 'success',
    'inactive': 'warning',
    'pending': 'info',
    'completed': 'success',
    'processing': 'warning',
    'failed': 'danger',
    'expired': 'danger',
    'normal': 'success'
  }
  return statusMap[status] || 'info'
}

/**
 * 获取状态标签文本
 * @param {string} status - 状态值
 * @returns {string} 状态显示文本
 */
export const getStatusText = (status) => {
  const statusMap = {
    'active': '活跃',
    'inactive': '非活跃',
    'pending': '待处理',
    'completed': '已完成',
    'processing': '处理中',
    'failed': '失败',
    'expired': '已过期',
    'normal': '正常'
  }
  return statusMap[status] || status
}

/**
 * 获取级别标签类型
 * @param {string} level - 级别值
 * @returns {string} Element Plus 标签类型
 */
export const getLevelTagType = (level) => {
  const levelMap = {
    'junior': 'info',
    'intermediate': 'warning',
    'senior': 'success',
    'expert': 'danger'
  }
  return levelMap[level] || 'info'
}

/**
 * 获取级别标签文本
 * @param {string} level - 级别值
 * @returns {string} 级别显示文本
 */
export const getLevelText = (level) => {
  const levelMap = {
    'junior': '初级',
    'intermediate': '中级',
    'senior': '高级',
    'expert': '专家'
  }
  return levelMap[level] || level
}

/**
 * 确认删除对话框
 * @param {string} itemName - 要删除的项目名称
 * @param {string} itemType - 项目类型（如：客户、代理人等）
 * @returns {Promise} 确认结果
 */
export const confirmDelete = (itemName, itemType = '项目') => {
  return ElMessageBox.confirm(
    `确定要删除${itemType} "${itemName}" 吗？`,
    '删除确认',
    {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    }
  )
}

/**
 * 显示成功消息
 * @param {string} message - 消息内容
 */
export const showSuccess = (message) => {
  ElMessage.success(message)
}

/**
 * 显示错误消息
 * @param {string} message - 消息内容
 */
export const showError = (message) => {
  ElMessage.error(message)
}

/**
 * 显示信息消息
 * @param {string} message - 消息内容
 */
export const showInfo = (message) => {
  ElMessage.info(message)
}

/**
 * 显示警告消息
 * @param {string} message - 消息内容
 */
export const showWarning = (message) => {
  ElMessage.warning(message)
}

/**
 * 防抖函数
 * @param {Function} func - 要防抖的函数
 * @param {number} wait - 等待时间（毫秒）
 * @returns {Function} 防抖后的函数
 */
export const debounce = (func, wait) => {
  let timeout
  return function executedFunction(...args) {
    const later = () => {
      clearTimeout(timeout)
      func(...args)
    }
    clearTimeout(timeout)
    timeout = setTimeout(later, wait)
  }
}

/**
 * 节流函数
 * @param {Function} func - 要节流的函数
 * @param {number} limit - 限制时间（毫秒）
 * @returns {Function} 节流后的函数
 */
export const throttle = (func, limit) => {
  let inThrottle
  return function executedFunction(...args) {
    if (!inThrottle) {
      func.apply(this, args)
      inThrottle = true
      setTimeout(() => inThrottle = false, limit)
    }
  }
}

/**
 * 深拷贝对象
 * @param {any} obj - 要拷贝的对象
 * @returns {any} 深拷贝后的对象
 */
export const deepClone = (obj) => {
  if (obj === null || typeof obj !== 'object') return obj
  if (obj instanceof Date) return new Date(obj.getTime())
  if (obj instanceof Array) return obj.map(item => deepClone(item))
  if (typeof obj === 'object') {
    const clonedObj = {}
    for (const key in obj) {
      if (obj.hasOwnProperty(key)) {
        clonedObj[key] = deepClone(obj[key])
      }
    }
    return clonedObj
  }
}

/**
 * 生成随机ID
 * @param {number} length - ID长度
 * @returns {string} 随机ID
 */
export const generateId = (length = 8) => {
  const chars = 'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789'
  let result = ''
  for (let i = 0; i < length; i++) {
    result += chars.charAt(Math.floor(Math.random() * chars.length))
  }
  return result
}

/**
 * 验证邮箱格式
 * @param {string} email - 邮箱地址
 * @returns {boolean} 是否有效
 */
export const isValidEmail = (email) => {
  const emailRegex = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
  return emailRegex.test(email)
}

/**
 * 验证手机号格式
 * @param {string} phone - 手机号
 * @returns {boolean} 是否有效
 */
export const isValidPhone = (phone) => {
  const phoneRegex = /^1[3-9]\d{9}$/
  return phoneRegex.test(phone)
}

/**
 * 文件大小格式化
 * @param {number} bytes - 字节数
 * @returns {string} 格式化后的文件大小
 */
export const formatFileSize = (bytes) => {
  if (bytes === 0) return '0 B'
  const k = 1024
  const sizes = ['B', 'KB', 'MB', 'GB', 'TB']
  const i = Math.floor(Math.log(bytes) / Math.log(k))
  return parseFloat((bytes / Math.pow(k, i)).toFixed(2)) + ' ' + sizes[i]
}

/**
 * 导出数据为CSV
 * @param {Array} data - 数据数组
 * @param {string} filename - 文件名
 * @param {Array} headers - 表头数组
 */
export const exportToCSV = (data, filename, headers = []) => {
  let csvContent = ''
  
  // 添加表头
  if (headers.length > 0) {
    csvContent += headers.join(',') + '\n'
  }
  
  // 添加数据
  data.forEach(row => {
    const values = Object.values(row).map(value => {
      // 处理包含逗号的值
      if (typeof value === 'string' && value.includes(',')) {
        return `"${value}"`
      }
      return value
    })
    csvContent += values.join(',') + '\n'
  })
  
  // 创建下载链接
  const blob = new Blob([csvContent], { type: 'text/csv;charset=utf-8;' })
  const link = document.createElement('a')
  const url = URL.createObjectURL(blob)
  link.setAttribute('href', url)
  link.setAttribute('download', filename)
  link.style.visibility = 'hidden'
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
}

/**
 * 获取查询参数
 * @param {string} name - 参数名
 * @returns {string|null} 参数值
 */
export const getQueryParam = (name) => {
  const urlParams = new URLSearchParams(window.location.search)
  return urlParams.get(name)
}

/**
 * 设置查询参数
 * @param {string} name - 参数名
 * @param {string} value - 参数值
 */
export const setQueryParam = (name, value) => {
  const url = new URL(window.location)
  url.searchParams.set(name, value)
  window.history.pushState({}, '', url)
} 