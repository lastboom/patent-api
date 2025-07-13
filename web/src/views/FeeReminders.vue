<template>
  <ListPageTemplate
    title="缴费提醒管理"
    :header-icon="Bell"
    entity-name="缴费提醒"
    :api-service="feeRemindersApi"
    :columns="columns"
    :search-filters="searchFilters"
    :default-form-data="defaultFormData"
    :form-rules="formRules"
    :actions="actions"
    @action="handleAction"
    @action-click="handleActionClick"
  >
    <!-- 统计卡片 -->
    <template #stats>
      <StatCard
        :icon="Bell"
        :value="stats.totalReminders"
        label="提醒总数"
        type="default"
      />
      <StatCard
        :icon="Clock"
        :value="stats.pendingReminders"
        label="待发送"
        type="warning"
      />
      <StatCard
        :icon="Check"
        :value="stats.sentReminders"
        label="已发送"
        type="success"
      />
      <StatCard
        :icon="View"
        :value="stats.readReminders"
        label="已读取"
        type="info"
      />
    </template>

    <!-- 表单字段 -->
    <template #form="{ formData }">
      <el-form-item label="申请编号" prop="shenqingbh">
        <el-input v-model="formData.shenqingbh" placeholder="请输入申请编号" />
      </el-form-item>
      <el-form-item label="提醒类型" prop="reminder_type">
        <el-select v-model="formData.reminder_type" placeholder="请选择提醒类型">
          <el-option label="缴费提醒" value="payment" />
          <el-option label="年费提醒" value="annual_fee" />
          <el-option label="到期提醒" value="expiry" />
        </el-select>
      </el-form-item>
      <el-form-item label="提醒时间" prop="reminder_date">
        <el-date-picker
          v-model="formData.reminder_date"
          type="datetime"
          placeholder="请选择提醒时间"
          value-format="YYYY-MM-DD HH:mm:ss"
        />
      </el-form-item>
      <el-form-item label="提醒内容" prop="content">
        <el-input
          v-model="formData.content"
          type="textarea"
          :rows="3"
          placeholder="请输入提醒内容"
        />
      </el-form-item>
      <el-form-item label="联系方式" prop="contact_info">
        <el-input v-model="formData.contact_info" placeholder="请输入联系方式" />
      </el-form-item>
      <el-form-item label="状态" prop="status">
        <el-radio-group v-model="formData.status">
          <el-radio label="pending">待发送</el-radio>
          <el-radio label="sent">已发送</el-radio>
          <el-radio label="read">已读取</el-radio>
          <el-radio label="ignored">已忽略</el-radio>
        </el-radio-group>
      </el-form-item>
    </template>
  </ListPageTemplate>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { Bell, Clock, Check, View, Plus, Refresh, Download, Send, Edit, Delete } from '@element-plus/icons-vue'
import { ListPageTemplate, StatCard } from '@/components'
import { feeRemindersApi } from '@/services/api'
import { formatDate, formatDateTime, showSuccess, showError } from '@/utils/common'

// 统计数据
const stats = ref({
  totalReminders: 0,
  pendingReminders: 0,
  sentReminders: 0,
  readReminders: 0
})

// 表格列配置
const columns = [
  {
    type: 'selection',
    width: 55
  },
  {
    prop: 'shenqingbh',
    label: '申请编号',
    width: 150,
    showOverflowTooltip: true
  },
  {
    prop: 'reminder_type',
    label: '提醒类型',
    width: 120,
    formatter: (value) => {
      const typeMap = {
        'payment': '缴费提醒',
        'annual_fee': '年费提醒',
        'expiry': '到期提醒'
      }
      return typeMap[value] || value
    }
  },
  {
    prop: 'reminder_date',
    label: '提醒时间',
    width: 150,
    formatter: (value) => formatDateTime(value)
  },
  {
    prop: 'content',
    label: '提醒内容',
    minWidth: 200,
    showOverflowTooltip: true
  },
  {
    prop: 'contact_info',
    label: '联系方式',
    width: 120,
    showOverflowTooltip: true
  },
  {
    prop: 'status',
    label: '状态',
    width: 100,
    type: 'tag',
    tagMap: [
      { value: 'pending', label: '待发送', type: 'warning' },
      { value: 'sent', label: '已发送', type: 'success' },
      { value: 'read', label: '已读取', type: 'info' },
      { value: 'ignored', label: '已忽略', type: 'danger' }
    ]
  },
  {
    prop: 'created_at',
    label: '创建时间',
    width: 150,
    formatter: (value) => formatDateTime(value)
  },
  {
    label: '操作',
    type: 'actions',
    width: 180,
    actions: [
      {
        key: 'send',
        label: '发送',
        type: 'primary',
        size: 'small',
        icon: Send,
        hidden: (row) => row.status !== 'pending'
      },
      {
        key: 'edit',
        label: '编辑',
        type: 'default',
        size: 'small',
        icon: Edit
      },
      {
        key: 'delete',
        label: '删除',
        type: 'danger',
        size: 'small',
        icon: Delete
      }
    ]
  }
]

// 搜索筛选配置
const searchFilters = [
  {
    key: 'status',
    label: '状态',
    type: 'select',
    placeholder: '请选择状态',
    options: [
      { value: '', label: '全部' },
      { value: 'pending', label: '待发送' },
      { value: 'sent', label: '已发送' },
      { value: 'read', label: '已读取' },
      { value: 'ignored', label: '已忽略' }
    ]
  },
  {
    key: 'reminder_type',
    label: '提醒类型',
    type: 'select',
    placeholder: '请选择提醒类型',
    options: [
      { value: '', label: '全部' },
      { value: 'payment', label: '缴费提醒' },
      { value: 'annual_fee', label: '年费提醒' },
      { value: 'expiry', label: '到期提醒' }
    ]
  },
  {
    key: 'date_range',
    label: '提醒时间',
    type: 'daterange',
    placeholder: '请选择时间范围',
    valueFormat: 'YYYY-MM-DD',
    advanced: true
  }
]

// 表单数据
const defaultFormData = {
  shenqingbh: '',
  reminder_type: 'payment',
  reminder_date: '',
  content: '',
  contact_info: '',
  status: 'pending'
}

// 表单验证规则
const formRules = {
  shenqingbh: [
    { required: true, message: '请输入申请编号', trigger: 'blur' },
    { min: 10, max: 50, message: '申请编号长度在 10 到 50 个字符', trigger: 'blur' }
  ],
  reminder_type: [
    { required: true, message: '请选择提醒类型', trigger: 'change' }
  ],
  reminder_date: [
    { required: true, message: '请选择提醒时间', trigger: 'change' }
  ],
  content: [
    { required: true, message: '请输入提醒内容', trigger: 'blur' },
    { min: 10, max: 500, message: '提醒内容长度在 10 到 500 个字符', trigger: 'blur' }
  ],
  contact_info: [
    { required: true, message: '请输入联系方式', trigger: 'blur' }
  ],
  status: [
    { required: true, message: '请选择状态', trigger: 'change' }
  ]
}

// 操作按钮配置
const actions = [
  {
    key: 'add',
    label: '新增提醒',
    type: 'primary',
    icon: Plus
  },
  {
    key: 'refresh',
    label: '刷新',
    icon: Refresh
  },
  {
    key: 'export',
    label: '导出',
    icon: Download
  },
  {
    key: 'pending-reminders',
    label: '待发送提醒',
    type: 'warning',
    icon: Bell
  },
  {
    key: 'batch-send',
    label: '批量发送',
    type: 'success',
    icon: Send
  }
]

// 加载统计数据
const loadStats = async () => {
  try {
    const response = await feeRemindersApi.getStats()
    stats.value = response.data || response
  } catch (error) {
    console.error('加载统计数据失败:', error)
  }
}

// 处理操作按钮点击
const handleAction = (action) => {
  switch (action.key) {
    case 'pending-reminders':
      getPendingReminders()
      break
    case 'batch-send':
      batchSendReminders()
      break
    default:
      // 其他操作由模板处理
      break
  }
}

// 处理表格操作
const handleActionClick = (row, action) => {
  switch (action.key) {
    case 'send':
      sendReminder(row)
      break
    default:
      // 其他操作由模板处理
      break
  }
}

// 获取待发送提醒
const getPendingReminders = async () => {
  try {
    const response = await feeRemindersApi.getPendingReminders()
    const pendingList = response.data || response
    showSuccess(`找到 ${pendingList.length} 条待发送提醒`)
  } catch (error) {
    console.error('获取待发送提醒失败:', error)
    showError('获取待发送提醒失败')
  }
}

// 发送单个提醒
const sendReminder = async (row) => {
  try {
    await feeRemindersApi.sendReminder(row.id)
    showSuccess('提醒发送成功')
    loadStats()
  } catch (error) {
    console.error('发送提醒失败:', error)
    showError('发送提醒失败')
  }
}

// 批量发送提醒
const batchSendReminders = async () => {
  try {
    const response = await feeRemindersApi.batchSendReminders()
    const sentCount = response.data?.count || response.count || 0
    showSuccess(`批量发送完成，共发送 ${sentCount} 条提醒`)
    loadStats()
  } catch (error) {
    console.error('批量发送失败:', error)
    showError('批量发送失败')
  }
}

// 初始化
onMounted(() => {
  loadStats()
})
</script>

<style scoped>
.fee-reminders {
  padding: 0;
}

.header-card {
  margin-bottom: 20px;
}

.header-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.left-actions {
  display: flex;
  gap: 12px;
}

.right-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  height: 120px;
}

.stat-content {
  display: flex;
  align-items: center;
  height: 100%;
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 20px;
  font-size: 24px;
  color: #fff;
}

.stat-icon.total {
  background: linear-gradient(45deg, #409eff, #66d9ef);
}

.stat-icon.pending {
  background: linear-gradient(45deg, #e6a23c, #f7ba2a);
}

.stat-icon.sent {
  background: linear-gradient(45deg, #67c23a, #95d475);
}

.stat-icon.today {
  background: linear-gradient(45deg, #f56c6c, #ff7875);
}

.stat-info h3 {
  margin: 0 0 8px 0;
  font-size: 28px;
  font-weight: bold;
  color: #303133;
}

.stat-info p {
  margin: 0;
  color: #606266;
  font-size: 14px;
}

.table-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.pagination {
  margin-top: 20px;
  text-align: right;
}

.reminder-detail {
  padding: 20px 0;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}

/* macOS风格样式 */
.macos-page {
  padding: 20px;
  background: #f5f7fa;
  min-height: 100vh;
}

.macos-stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
  margin-bottom: 24px;
}

.macos-stat-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  padding: 24px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  display: flex;
  align-items: center;
  gap: 16px;
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
}

.macos-stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 12px 48px rgba(0, 0, 0, 0.15);
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 20px;
  font-size: 24px;
  color: #fff;
  background-color: #409eff; /* Default icon background */
}

.stat-icon.total {
  background-color: #409eff;
}

.stat-icon.pending {
  background-color: #e6a23c;
}

.stat-icon.sent {
  background-color: #67c23a;
}

.stat-icon.today {
  background-color: #f56c6c;
}

.stat-content {
  flex-grow: 1;
}

.stat-number {
  font-size: 24px;
  font-weight: bold;
  color: #333;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 14px;
  color: #666;
}

.macos-card {
  background-color: #ffffff;
  border-radius: 10px;
  padding: 20px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  margin-bottom: 20px;
}

.macos-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 15px;
}

.macos-card-header h3 {
  margin: 0;
  font-size: 18px;
  color: #333;
}

.macos-actions {
  display: flex;
  gap: 10px;
}

.macos-button {
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 14px;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 0.2s ease;
}

.macos-button.primary {
  background-color: #409eff;
  color: #fff;
  border: none;
}

.macos-button.primary:hover {
  background-color: #66b1ff;
}

.macos-button.warning {
  background-color: #faad14;
  color: #fff;
  border: none;
}

.macos-button.warning:hover {
  background-color: #ffc53d;
}

.macos-button.success {
  background-color: #52c41a;
  color: #fff;
  border: none;
}

.macos-button.success:hover {
  background-color: #73d13d;
}

.macos-button:hover {
  opacity: 0.9;
}

.macos-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.macos-search-section {
  margin-bottom: 20px;
}

.search-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.macos-select, .macos-input {
  width: 200px;
  height: 36px;
  border: 1px solid #dcdfe6;
  border-radius: 6px;
  padding: 0 10px;
  font-size: 14px;
  color: #333;
  background-color: #f8f8f8;
}

.macos-select:hover, .macos-input:hover {
  border-color: #c0c4cc;
}

.macos-select:focus, .macos-input:focus {
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}

.macos-table-container {
  background-color: #ffffff;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.macos-table {
  width: 100%;
  border-collapse: collapse;
}

.macos-table th, .macos-table td {
  padding: 12px 15px;
  text-align: left;
  border-bottom: 1px solid #ebeef5;
  font-size: 14px;
  color: #333;
}

.macos-table th {
  background-color: #f5f7fa;
  font-weight: 600;
  color: #333;
}

.macos-table tr:last-child td {
  border-bottom: none;
}

.macos-table tr:hover {
  background-color: #f5f7fa;
}

.macos-table .el-tag {
  font-size: 12px;
  padding: 4px 8px;
}

.macos-table .el-tag.is-success {
  background-color: #e1f3d8;
  color: #67c23a;
}

.macos-table .el-tag.is-warning {
  background-color: #fde2e2;
  color: #f56c6c;
}

.macos-table .el-tag.is-info {
  background-color: #e9ecef;
  color: #6c757d;
}

.macos-table .el-tag.is-danger {
  background-color: #fde2e2;
  color: #f56c6c;
}

.macos-pagination {
  margin-top: 20px;
  text-align: right;
}

.macos-dialog {
  border-radius: 10px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.2);
}

.macos-dialog .el-dialog__header {
  background-color: #f5f7fa;
  border-bottom: 1px solid #ebeef5;
  border-radius: 10px 10px 0 0;
  padding: 15px 20px;
}

.macos-dialog .el-dialog__title {
  font-size: 18px;
  font-weight: bold;
  color: #333;
}

.macos-dialog .el-dialog__body {
  padding: 20px;
}

.macos-dialog .el-dialog__footer {
  background-color: #f5f7fa;
  border-top: 1px solid #ebeef5;
  border-radius: 0 0 10px 10px;
  padding: 15px 20px;
}

.macos-form .el-form-item {
  margin-bottom: 15px;
}

.macos-form .el-form-item__label {
  font-size: 14px;
  color: #333;
  font-weight: 500;
}

.macos-form .el-form-item__content {
  margin-left: 120px;
}

.macos-form .el-input__inner, .macos-form .el-select__inner, .macos-form .el-date-editor .el-input__inner {
  height: 36px;
  border: 1px solid #dcdfe6;
  border-radius: 6px;
  padding: 0 10px;
  font-size: 14px;
  color: #333;
  background-color: #f8f8f8;
}

.macos-form .el-input__inner:hover, .macos-form .el-select__inner:hover, .macos-form .el-date-editor .el-input__inner:hover {
  border-color: #c0c4cc;
}

.macos-form .el-input__inner:focus, .macos-form .el-select__inner:focus, .macos-form .el-date-editor .el-input__inner:focus {
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}

.macos-form .el-input-number__inner {
  height: 36px;
  border: 1px solid #dcdfe6;
  border-radius: 6px;
  padding: 0 10px;
  font-size: 14px;
  color: #333;
  background-color: #f8f8f8;
}

.macos-form .el-input-number__inner:hover {
  border-color: #c0c4cc;
}

.macos-form .el-input-number__inner:focus {
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}

.macos-form .el-textarea__inner {
  height: 80px;
  border: 1px solid #dcdfe6;
  border-radius: 6px;
  padding: 10px;
  font-size: 14px;
  color: #333;
  background-color: #f8f8f8;
}

.macos-form .el-textarea__inner:hover {
  border-color: #c0c4cc;
}

.macos-form .el-textarea__inner:focus {
  border-color: #409eff;
  box-shadow: 0 0 0 2px rgba(64, 158, 255, 0.2);
}

.macos-dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 10px;
}

.macos-dialog-footer .el-button {
  padding: 8px 16px;
  border-radius: 6px;
  font-size: 14px;
  font-weight: 500;
}

.macos-dialog-footer .el-button.is-primary {
  background-color: #409eff;
  color: #fff;
  border: none;
}

.macos-dialog-footer .el-button.is-primary:hover {
  background-color: #66b1ff;
}

.macos-dialog-footer .el-button.is-warning {
  background-color: #faad14;
  color: #fff;
  border: none;
}

.macos-dialog-footer .el-button.is-warning:hover {
  background-color: #ffc53d;
}

.macos-dialog-footer .el-button.is-success {
  background-color: #52c41a;
  color: #fff;
  border: none;
}

.macos-dialog-footer .el-button.is-success:hover {
  background-color: #73d13d;
}

.macos-dialog-footer .el-button:hover {
  opacity: 0.9;
}

.macos-dialog-footer .el-button:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.reminder-detail {
  padding: 20px 0;
}

.reminder-detail .el-descriptions {
  border: 1px solid #ebeef5;
  border-radius: 8px;
  padding: 20px;
  background-color: #f8f8f8;
}

.reminder-detail .el-descriptions__header {
  background-color: #f5f7fa;
  border-bottom: 1px solid #ebeef5;
  border-radius: 8px 8px 0 0;
  padding: 10px 20px;
}

.reminder-detail .el-descriptions__header .el-descriptions-item__label {
  font-weight: 600;
  color: #333;
}

.reminder-detail .el-descriptions__body {
  padding: 10px 20px;
}

.reminder-detail .el-descriptions__body .el-descriptions-item__label {
  font-weight: 500;
  color: #555;
}

.reminder-detail .el-descriptions__body .el-descriptions-item__content {
  font-size: 14px;
  color: #333;
}

.reminder-detail .el-descriptions__body .el-descriptions-item__content .el-tag {
  font-size: 12px;
  padding: 4px 8px;
}

.reminder-detail .el-descriptions__body .el-descriptions-item__content .el-tag.is-success {
  background-color: #e1f3d8;
  color: #67c23a;
}

.reminder-detail .el-descriptions__body .el-descriptions-item__content .el-tag.is-warning {
  background-color: #fde2e2;
  color: #f56c6c;
}

.reminder-detail .el-descriptions__body .el-descriptions-item__content .el-tag.is-info {
  background-color: #e9ecef;
  color: #6c757d;
}

.reminder-detail .el-descriptions__body .el-descriptions-item__content .el-tag.is-danger {
  background-color: #fde2e2;
  color: #f56c6c;
}
</style> 