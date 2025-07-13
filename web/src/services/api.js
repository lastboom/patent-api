import axios from 'axios'
import { ElMessage } from 'element-plus'

// 创建axios实例
const api = axios.create({
  baseURL: '/api',
  timeout: 30000,
  headers: {
    'Content-Type': 'application/json'
  }
})

// 请求拦截器
api.interceptors.request.use(
  config => {
    // 在发送请求之前做些什么
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  error => {
    return Promise.reject(error)
  }
)

// 响应拦截器
api.interceptors.response.use(
  response => {
    // 对响应数据做点什么
    return response.data
  },
  error => {
    // 对响应错误做点什么
    console.error('API请求错误:', error)
    
    if (error.response) {
      const { status, data } = error.response
      
      // 处理401未授权
      if (status === 401) {
        localStorage.removeItem('token')
        localStorage.removeItem('user')
        window.location.href = '/login'
        return Promise.reject(error)
      }
      
      // 显示错误信息
      const message = data?.message || data?.error || '请求失败'
      ElMessage.error(message)
    } else {
      ElMessage.error('网络错误，请检查网络连接')
    }
    
    return Promise.reject(error)
  }
)

// 通知书API
export const noticeApi = {
  // 获取通知书列表
  getNotices(params = {}) {
    return api.get('/notice/list-details', { params })
  },
  
  // 获取通知书详情
  getNoticeDetail(id) {
    return api.get(`/notice/detail?id=${id}`)
  },
  
  // 上传文件
  uploadFile(formData, onUploadProgress) {
    return api.post('/notice/upload', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      },
      timeout: 300000, // 5分钟超时
      onUploadProgress: onUploadProgress
    })
  },
  
  // 获取统计信息
  getStats() {
    return api.get('/notice/stats')
  },
  
  // 获取即将到期的通知书
  getExpired(params = {}) {
    return api.get('/notice/expired', { params })
  },
  
  // 更新通知书状态
  updateStatus(data) {
    return api.post('/notice/status', data)
  },
  
  // 删除通知书
  deleteNotice(data) {
    return api.post('/notice/delete', data)
  },
  
  // 预览通知书
  previewNotice(params) {
    return api.get('/notice/preview-new', { params })
  }
}

// 安全API
export const securityApi = {
  getStatus() {
    return api.get('/secure/status')
  },
  
  uploadSecureFile(formData) {
    return api.post('/secure/notice/upload', formData, {
      headers: {
        'Content-Type': 'multipart/form-data'
      }
    })
  },
  
  refreshKey() {
    return api.post('/secure/key/refresh')
  },
  
  encryptFiles(data) {
    return api.post('/secure/files/encrypt', data)
  },
  
  decryptFiles(data) {
    return api.post('/secure/files/decrypt', data)
  }
}

// 健康检查API
export const healthApi = {
  check() {
    return api.get('/health')
  }
}

// 客户管理API
export const customerApi = {
  // 获取客户列表
  getCustomers(params = {}) {
    return api.get('/customer/list', { params })
  },
  
  // 获取客户详情
  getCustomer(id) {
    return api.get(`/customer/detail?id=${id}`)
  },
  
  // 创建客户
  createCustomer(data) {
    return api.post('/customer/create', data)
  },
  
  // 更新客户
  updateCustomer(data) {
    return api.post('/customer/update', data)
  },
  
  // 删除客户
  deleteCustomer(params) {
    return api.delete('/customer/delete', { params })
  },
  
  // 按客户类型查询
  getCustomersByType(type) {
    return api.get('/customer/by-type', { params: { type } })
  },
  
  // 获取客户统计
  getCustomerStats() {
    return api.get('/customer/stats')
  }
}

// 代理人管理API
export const agentApi = {
  // 获取代理人列表
  getAgents(params = {}) {
    return api.get('/agent/list', { params })
  },
  
  // 获取代理人详情
  getAgent(id) {
    return api.get(`/agent/detail?id=${id}`)
  },
  
  // 创建代理人
  createAgent(data) {
    return api.post('/agent/create', data)
  },
  
  // 更新代理人
  updateAgent(data) {
    return api.post('/agent/update', data)
  },
  
  // 删除代理人
  deleteAgent(params) {
    return api.delete('/agent/delete', { params })
  },
  
  // 按代理机构查询
  getAgentsByAgency(agency) {
    return api.get('/agent/by-agency', { params: { agency } })
  },
  
  // 获取代理人统计
  getAgentStats() {
    return api.get('/agent/stats')
  }
}

// 费用记录API
export const feeRecordApi = {
  // 获取费用记录列表
  getFeeRecords(params = {}) {
    return api.get('/fee-record/list', { params })
  },
  
  // 获取费用记录详情
  getFeeRecord(id) {
    return api.get(`/fee-record/detail?id=${id}`)
  },
  
  // 创建费用记录
  createFeeRecord(data) {
    return api.post('/fee-record/create', data)
  },
  
  // 更新费用记录
  updateFeeRecord(data) {
    return api.post('/fee-record/update', data)
  },
  
  // 按申请号查询费用记录
  getFeeRecordsByApplication(shenqingbh, params = {}) {
    return api.get('/fee-record/by-shenqingbh', { params: { shenqingbh, ...params } })
  },
  
  // 获取逾期费用记录
  getOverdueFeeRecords(params = {}) {
    return api.get('/fee-record/overdue', { params })
  },
  
  // 获取费用记录统计
  getFeeRecordStats() {
    return api.get('/fee-record/stats')
  }
}

// 费用计算规则API
export const feeRuleApi = {
  // 获取费用计算规则列表
  getFeeRules(params = {}) {
    return api.get('/fee-rule/list', { params })
  },
  
  // 获取费用计算规则详情
  getFeeRule(id) {
    return api.get(`/fee-rule/detail?id=${id}`)
  },
  
  // 创建费用计算规则
  createFeeRule(data) {
    return api.post('/fee-rule/create', data)
  },
  
  // 更新费用计算规则
  updateFeeRule(data) {
    return api.post('/fee-rule/update', data)
  },
  
  // 删除费用计算规则
  deleteFeeRule(params) {
    return api.delete('/fee-rule/delete', { params })
  },
  
  // 按专利类型查询
  getFeeRulesByPatentType(patentType, params = {}) {
    return api.get('/fee-rule/by-patent-type', { params: { patentType, ...params } })
  },
  
  // 按费用类型查询
  getFeeRulesByFeeType(feeType, params = {}) {
    return api.get('/fee-rule/by-fee-type', { params: { feeType, ...params } })
  },
  
  // 获取有效规则
  getActiveFeeRules(params = {}) {
    return api.get('/fee-rule/active', { params })
  },
  
  // 获取费用规则统计
  getFeeRuleStats() {
    return api.get('/fee-rule/stats')
  }
}

// 缴费计划API
export const feeScheduleApi = {
  // 获取缴费计划列表
  getFeeSchedules(params = {}) {
    return api.get('/fee-schedule/list', { params })
  },
  
  // 获取缴费计划详情
  getFeeSchedule(id) {
    return api.get(`/fee-schedule/detail?id=${id}`)
  },
  
  // 创建缴费计划
  createFeeSchedule(data) {
    return api.post('/fee-schedule/create', data)
  },
  
  // 更新缴费计划
  updateFeeSchedule(data) {
    return api.post('/fee-schedule/update', data)
  },
  
  // 删除缴费计划
  deleteFeeSchedule(params) {
    return api.delete('/fee-schedule/delete', { params })
  },
  
  // 按申请号查询
  getFeeSchedulesByApplication(shenqingbh, params = {}) {
    return api.get('/fee-schedule/by-shenqingbh', { params: { shenqingbh, ...params } })
  },
  
  // 按专利类型查询
  getFeeSchedulesByPatentType(patentType, params = {}) {
    return api.get('/fee-schedule/by-patent-type', { params: { patentType, ...params } })
  },
  
  // 获取有效计划
  getActiveFeeSchedules(params = {}) {
    return api.get('/fee-schedule/active', { params })
  },
  
  // 获取即将到期计划
  getUpcomingFeeSchedules(params = {}) {
    return api.get('/fee-schedule/expiring', { params })
  },
  
  // 获取缴费计划统计
  getFeeScheduleStats() {
    return api.get('/fee-schedule/stats')
  }
}

// 缴费提醒API
export const feeReminderApi = {
  // 获取缴费提醒列表
  getFeeReminders(params = {}) {
    return api.get('/fee-reminder/list', { params })
  },
  
  // 获取缴费提醒详情
  getFeeReminder(id) {
    return api.get(`/fee-reminder/detail?id=${id}`)
  },
  
  // 创建缴费提醒
  createFeeReminder(data) {
    return api.post('/fee-reminder/create', data)
  },
  
  // 更新缴费提醒
  updateFeeReminder(data) {
    return api.post('/fee-reminder/update', data)
  },
  
  // 按申请号查询
  getFeeRemindersByApplication(shenqingbh, params = {}) {
    return api.get('/fee-reminder/by-shenqingbh', { params: { shenqingbh, ...params } })
  },
  
  // 获取待发送提醒
  getPendingFeeReminders(params = {}) {
    return api.get('/fee-reminder/pending', { params })
  },
  
  // 标记已发送
  markReminderSent(params) {
    return api.post('/fee-reminder/mark-sent', params)
  },
  
  // 获取缴费提醒统计
  getFeeReminderStats() {
    return api.get('/fee-reminder/stats')
  }
}

// 认证API
export const authApi = {
  // 登录
  login(credentials) {
    return api.post('/auth/login', credentials)
  },
  
  // 登出
  logout() {
    return api.post('/auth/logout')
  },
  
  // 获取当前用户信息
  getCurrentUser() {
    return api.get('/auth/me')
  },
  
  // 刷新令牌
  refreshToken() {
    return api.post('/auth/refresh')
  }
}

// 用户管理API
export const userApi = {
  // 获取用户列表
  getUsers(params = {}) {
    return api.get('/user/list', { params })
  },
  
  // 创建用户
  createUser(userData) {
    return api.post('/user/create', userData)
  },
  
  // 更新用户
  updateUser(id, userData) {
    return api.put(`/user/update/${id}`, userData)
  },
  
  // 删除用户
  deleteUser(id) {
    return api.delete(`/user/delete/${id}`)
  },
  
  // 重置密码
  resetPassword(id, newPassword) {
    return api.post(`/user/reset-password/${id}`, { password: newPassword })
  }
}

export default api 