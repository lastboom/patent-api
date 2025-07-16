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
    // 参数映射：前端参数名 -> 后端参数名
    const mappedParams = {}
    
    // 关键词搜索 (通知书编号)
    if (params.notice_number) {
      mappedParams.keyword = params.notice_number
    }
    
    // 申请编号
    if (params.application_number) {
      mappedParams.shenqingBH = params.application_number
    }
    
    // 通知书类型
    if (params.notice_type) {
      mappedParams.tongzhismc = params.notice_type
    }
    
    // 发文日期范围
    if (params.issue_date && Array.isArray(params.issue_date) && params.issue_date.length === 2) {
      mappedParams.startDate = params.issue_date[0]
      mappedParams.endDate = params.issue_date[1]
    }
    
    // 申请日期范围
    if (params.application_date && Array.isArray(params.application_date) && params.application_date.length === 2) {
      mappedParams.applicationStartDate = params.application_date[0]
      mappedParams.applicationEndDate = params.application_date[1]
    }
    
    // 费用提醒日期范围
    if (params.fee_reminder_date && Array.isArray(params.fee_reminder_date) && params.fee_reminder_date.length === 2) {
      mappedParams.feeReminderStartDate = params.fee_reminder_date[0]
      mappedParams.feeReminderEndDate = params.fee_reminder_date[1]
    }
    
    // 状态
    if (params.status) {
      mappedParams.status = params.status
    }
    
    // 保留其他参数
    Object.keys(params).forEach(key => {
      if (!['notice_number', 'application_number', 'notice_type', 'issue_date', 'application_date', 'status'].includes(key)) {
        mappedParams[key] = params[key]
      }
    })
    
    return api.get('/notice/list-with-details', { params: mappedParams })
      .then(response => {
        // 确保返回的数据格式正确
        if (response && typeof response === 'object') {
          // 如果返回的数据不是预期格式，进行格式化
          if (!response.data && !response.list && Array.isArray(response)) {
            return {
              data: response,
              total: response.length,
              success: true
            }
          }
          return response
        }
        // 如果响应格式异常，返回空数据
        return {
          data: [],
          total: 0,
          success: false,
          message: '数据格式异常'
        }
      })
      .catch(error => {
        console.error('获取通知书列表失败:', error)
        // 返回空数据而不是抛出错误
        return {
          data: [],
          total: 0,
          success: false,
          message: error.message || '获取数据失败'
        }
      })
  },
  
  // 获取通知书列表 (useTable 兼容)
  getList(params = {}) {
    return this.getNotices(params)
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
  },
  
  // 获取通知书预览数据
  getNoticePreview(id) {
    return api.get(`/notice/preview-new?id=${id}`)
  },
  
  // 批量处理通知书
  batchProcess(data) {
    return api.post('/notice/batch-process', data)
  },
  
  // 批量删除通知书
  batchDelete(data) {
    return api.post('/notice/batch-delete', data)
  },
  
  // 批量更新状态
  batchUpdateStatus(data) {
    return api.post('/notice/batch-status', data)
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
  
  // 获取费用记录列表 (useTable 兼容)
  getList(params = {}) {
    return this.getFeeRecords(params)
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
  },
  
  // 获取费用记录统计 (别名)
  getStats() {
    return this.getFeeRecordStats()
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
  },
  
  // 获取费用规则统计 (别名)
  getStats() {
    return this.getFeeRuleStats()
  }
}

// 缴费计划API
export const feeScheduleApi = {
  // 获取缴费计划列表
  getFeeSchedules(params = {}) {
    return api.get('/fee-schedule/list', { params })
  },
  
  // 获取缴费计划列表 (useTable 兼容)
  getList(params = {}) {
    return this.getFeeSchedules(params)
  },
  
  // 获取规整后的缴费计划列表
  getConsolidatedFeeSchedules(params = {}) {
    return api.get('/fee-schedule/consolidated-list', { params })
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
  
  // 专利费用规整
  consolidatePatentFees() {
    return api.post('/fee-schedule/consolidate')
  },
  
  // 立即缴费
  payFeeImmediately(data) {
    return api.post('/fee-schedule/pay-immediately', data)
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
  },
  
  // 获取缴费计划统计 (别名)
  getStats() {
    return this.getFeeScheduleStats()
  }
}

// 缴费提醒API
export const feeReminderApi = {
  // 获取缴费提醒列表
  getFeeReminders(params = {}) {
    return api.get('/fee-reminder/list', { params })
  },

  // 兼容useTable自动加载
  getList(params = {}) {
    return this.getFeeReminders(params)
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
  },
  
  // 获取缴费提醒统计 (别名)
  getStats() {
    return this.getFeeReminderStats()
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

// 费用提醒API
export const feeReminderNoticeApi = {
  // 获取有费用提醒的通知书列表
  getNoticesWithFeeReminders(params = {}) {
    return api.get('/notice/fee-reminders', { params })
  },
  
  // 获取即将到期的费用提醒
  getUpcomingFeeReminders(params = {}) {
    return api.get('/notice/fee-reminders/upcoming', { params })
  },
  
  // 更新费用提醒信息
  updateFeeReminderInfo(data) {
    return api.post('/notice/fee-reminders/update', data)
  },
  
  // 获取费用提醒统计信息
  getFeeReminderStats() {
    return api.get('/notice/fee-reminders/stats')
  },
  
  // 批量更新费用提醒信息
  batchUpdateFeeReminders() {
    return api.post('/notice/fee-reminders/batch-update')
  }
}

// 统一提醒系统API
export const unifiedReminderAPI = {
  // 规则管理
  getRules: (params = {}) => api.get('/unified-reminders/rules', { params }),
  getActiveRules: () => api.get('/unified-reminders/rules/active'),
  getRulesByType: (type) => api.get(`/unified-reminders/rules/type/${type}`),
  getRuleById: (id) => api.get(`/unified-reminders/rules/${id}`),
  createRule: (data) => api.post('/unified-reminders/rules', data),
  updateRule: (id, data) => api.put(`/unified-reminders/rules/${id}`, data),
  deleteRule: (id) => api.delete(`/unified-reminders/rules/${id}`),
  initDefaultRules: () => api.post('/unified-reminders/rules/init'),

  // 提醒记录管理
  getReminders: (params = {}) => api.get('/unified-reminders', { params }),
  getReminderById: (id) => api.get(`/unified-reminders/${id}`),
  getRemindersByShenqingbh: (shenqingbh) => api.get(`/unified-reminders/shenqingbh/${shenqingbh}`),
  createReminder: (data) => api.post('/unified-reminders', data),
  updateReminderStatus: (id, status) => api.put(`/unified-reminders/${id}/status?status=${status}`),
  deleteReminder: (id) => api.delete(`/unified-reminders/${id}`),

  // 批量操作
  generateFeeReminders: () => api.post('/unified-reminders/generate/fee'),
  generateNoticeReminders: () => api.post('/unified-reminders/generate/notice'),
  processPendingReminders: () => api.post('/unified-reminders/process'),
};

export default api 