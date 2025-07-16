<template>
  <PageContainer title="统一提醒管理" :header-icon="Bell">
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

    <!-- 操作按钮 -->
    <template #actions>
      <ActionButtons
        :actions="actionButtons"
        @action="handleActionClick"
      />
    </template>

    <!-- 标签页 -->
    <div class="tabs">
      <div class="tab-header">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          :class="['tab-button', { active: activeTab === tab.key }]"
          @click="activeTab = tab.key"
        >
          {{ tab.label }}
        </button>
      </div>

      <!-- 提醒记录标签页 -->
      <div v-if="activeTab === 'reminders'" class="tab-content">
        <SearchSection
          @search="handleReminderSearch"
          @reset="handleReminderReset"
        >
          <template #filters="{ searchForm }">
            <el-form-item label="申请号">
              <el-input v-model="searchForm.shenqingbh" placeholder="请输入申请号" clearable />
            </el-form-item>
            <el-form-item label="提醒类型">
              <el-select v-model="searchForm.reminder_type" placeholder="请选择提醒类型" clearable>
                <el-option label="缴费提醒" value="fee" />
                <el-option label="通知书提醒" value="notice" />
              </el-select>
            </el-form-item>
            <el-form-item label="分类">
              <el-select v-model="searchForm.category" placeholder="请选择分类" clearable>
                <el-option label="年费" value="annual_fee" />
                <el-option label="维持费" value="maintenance_fee" />
                <el-option label="申请费" value="application_fee" />
                <el-option label="滞纳金" value="late_fee" />
                <el-option label="恢复费" value="restoration_fee" />
                <el-option label="答复提醒" value="response" />
                <el-option label="转发提醒" value="forward" />
                <el-option label="告知提醒" value="inform" />
              </el-select>
            </el-form-item>
            <el-form-item label="状态">
              <el-select v-model="searchForm.status" placeholder="请选择状态" clearable>
                <el-option label="全部" value="" />
                <el-option label="待发送" value="pending" />
                <el-option label="已发送" value="sent" />
                <el-option label="发送失败" value="failed" />
                <el-option label="已读取" value="read" />
              </el-select>
            </el-form-item>
          </template>
        </SearchSection>
        
        <TableContainer
          :data="reminders"
          :loading="loading"
          :total="pagination.total"
          :current-page="pagination.page"
          :page-size="pagination.pageSize"
          @page-change="handlePageChange"
          @size-change="handleSizeChange"
        >
          <el-table-column type="selection" width="55" />
          <el-table-column prop="shenqingbh" label="申请号" width="150" sortable />
          <el-table-column prop="reminder_type" label="提醒类型" width="120">
            <template #default="{ row }">
              {{ getTypeText(row.reminder_type) }}
            </template>
          </el-table-column>
          <el-table-column prop="category" label="分类" width="120">
            <template #default="{ row }">
              {{ getCategoryText(row.category) }}
            </template>
          </el-table-column>
          <el-table-column prop="priority" label="优先级" width="100">
            <template #default="{ row }">
              <span :class="['priority-badge', `priority-${row.priority}`]">
                {{ getPriorityText(row.priority) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column prop="subject" label="主题" min-width="200" show-overflow-tooltip />
          <el-table-column prop="due_date" label="到期时间" width="150">
            <template #default="{ row }">
              {{ formatDate(row.due_date) }}
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="{ row }">
              <span :class="['status-badge', `status-${row.status}`]">
                {{ getStatusText(row.status) }}
              </span>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="创建时间" width="150">
            <template #default="{ row }">
              {{ formatDate(row.created_at) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="180" fixed="right">
            <template #default="{ row }">
              <div class="action-buttons">
                <button @click="viewReminder(row)" class="btn-view">查看</button>
                <button @click="editReminder(row)" class="btn-edit">编辑</button>
                <button @click="deleteReminder(row)" class="btn-delete">删除</button>
              </div>
            </template>
          </el-table-column>
        </TableContainer>
      </div>

      <!-- 规则管理标签页 -->
      <div v-if="activeTab === 'rules'" class="tab-content">
        <div class="rules-header">
          <h3>提醒规则管理</h3>
          <button @click="showRuleForm = true" class="btn-add">新增规则</button>
        </div>
        
        <div class="rules-list">
          <div v-for="rule in rules" :key="rule.id" class="rule-item">
            <div class="rule-info">
              <h4>{{ rule.rule_name }}</h4>
              <p>{{ rule.description }}</p>
              <div class="rule-meta">
                <span>类型: {{ getTypeText(rule.reminder_type) }}</span>
                <span>分类: {{ getCategoryText(rule.category) }}</span>
                <span>优先级: {{ getPriorityText(rule.priority) }}</span>
                <span>提前天数: {{ rule.advance_days }}天</span>
                <span :class="['status', rule.is_active ? 'active' : 'inactive']">
                  {{ rule.is_active ? '启用' : '禁用' }}
                </span>
              </div>
            </div>
            <div class="rule-actions">
              <button @click="editRule(rule)" class="btn-edit">编辑</button>
              <button @click="toggleRuleStatus(rule)" class="btn-toggle">
                {{ rule.is_active ? '禁用' : '启用' }}
              </button>
              <button @click="deleteRule(rule)" class="btn-delete">删除</button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 规则表单对话框 -->
    <FormDialog
      v-if="showRuleForm"
      :title="editingRule ? '编辑规则' : '新增规则'"
      :form-data="ruleForm"
      :rules="ruleFormRules"
      @confirm="handleRuleSubmit"
      @cancel="showRuleForm = false"
    >
      <template #form="{ formData }">
        <el-form-item label="规则名称" prop="rule_name">
          <el-input v-model="formData.rule_name" placeholder="请输入规则名称" />
        </el-form-item>
        <el-form-item label="规则代码" prop="rule_code">
          <el-input v-model="formData.rule_code" placeholder="请输入规则代码" />
        </el-form-item>
        <el-form-item label="提醒类型" prop="reminder_type">
          <el-select v-model="formData.reminder_type" placeholder="请选择提醒类型">
            <el-option label="缴费提醒" value="fee" />
            <el-option label="通知书提醒" value="notice" />
          </el-select>
        </el-form-item>
        <el-form-item label="分类" prop="category">
          <el-select v-model="formData.category" placeholder="请选择分类">
            <el-option label="年费" value="annual_fee" />
            <el-option label="维持费" value="maintenance_fee" />
            <el-option label="申请费" value="application_fee" />
            <el-option label="滞纳金" value="late_fee" />
            <el-option label="恢复费" value="restoration_fee" />
            <el-option label="答复提醒" value="response" />
            <el-option label="转发提醒" value="forward" />
          </el-select>
        </el-form-item>
        <el-form-item label="提前天数" prop="advance_days">
          <el-input-number v-model="formData.advance_days" :min="1" :max="365" placeholder="请输入提前天数" />
        </el-form-item>
        <el-form-item label="优先级" prop="priority">
          <el-select v-model="formData.priority" placeholder="请选择优先级">
            <el-option label="低" value="low" />
            <el-option label="普通" value="normal" />
            <el-option label="高" value="high" />
            <el-option label="紧急" value="urgent" />
            <el-option label="危急" value="critical" />
          </el-select>
        </el-form-item>
        <el-form-item label="通知方式" prop="notification_types">
          <el-input v-model="formData.notification_types" placeholder="请输入通知方式，如：email,system" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input
            v-model="formData.description"
            type="textarea"
            :rows="3"
            placeholder="请输入规则描述"
          />
        </el-form-item>
        <el-form-item label="状态" prop="is_active">
          <el-switch v-model="formData.is_active" />
        </el-form-item>
      </template>
    </FormDialog>

    <!-- 提醒详情对话框 -->
    <FormDialog
      v-if="showReminderDetail"
      title="提醒详情"
      :form-data="reminderDetailForm"
      :readonly="true"
      @cancel="showReminderDetail = false"
    >
      <template #form="{ formData }">
        <el-form-item label="申请号">
          <el-input v-model="formData.shenqingbh" readonly />
        </el-form-item>
        <el-form-item label="提醒类型">
          <el-input :value="getTypeText(formData.reminder_type)" readonly />
        </el-form-item>
        <el-form-item label="分类">
          <el-input :value="getCategoryText(formData.category)" readonly />
        </el-form-item>
        <el-form-item label="优先级">
          <el-input :value="getPriorityText(formData.priority)" readonly />
        </el-form-item>
        <el-form-item label="主题">
          <el-input v-model="formData.subject" readonly />
        </el-form-item>
        <el-form-item label="内容">
          <el-input
            v-model="formData.content"
            type="textarea"
            :rows="4"
            readonly
          />
        </el-form-item>
        <el-form-item label="到期时间">
          <el-input :value="formatDate(formData.due_date)" readonly />
        </el-form-item>
        <el-form-item label="提醒时间">
          <el-input :value="formatDate(formData.reminder_date)" readonly />
        </el-form-item>
        <el-form-item label="状态">
          <el-input :value="getStatusText(formData.status)" readonly />
        </el-form-item>
        <el-form-item label="发送时间" v-if="formData.sent_time">
          <el-input :value="formatDate(formData.sent_time)" readonly />
        </el-form-item>
        <el-form-item label="读取时间" v-if="formData.read_time">
          <el-input :value="formatDate(formData.read_time)" readonly />
        </el-form-item>
        <el-form-item label="创建时间">
          <el-input :value="formatDate(formData.created_at)" readonly />
        </el-form-item>
      </template>
    </FormDialog>
  </PageContainer>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { feeReminderApi, unifiedReminderAPI } from '@/services/api'
import PageContainer from '@/components/base/PageContainer.vue'
import StatCard from '@/components/base/StatCard.vue'
import ActionButtons from '@/components/base/ActionButtons.vue'
import SearchSection from '@/components/base/SearchSection.vue'
import TableContainer from '@/components/base/TableContainer.vue'
import FormDialog from '@/components/base/FormDialog.vue'
import { Bell, Clock, Check, View, Plus, Refresh, Download, Promotion, Edit, Delete, Setting } from '@element-plus/icons-vue'

// 响应式数据
const activeTab = ref('reminders')
const loading = ref(false)
const showRuleForm = ref(false)
const showReminderDetail = ref(false)
const editingRule = ref(null)
const selectedReminder = ref(null)

// 统计数据
const stats = reactive({
  totalReminders: 0,
  pendingReminders: 0,
  sentReminders: 0,
  readReminders: 0
})

// 提醒记录数据
const reminders = ref([])
const pagination = reactive({
  page: 1,
  pageSize: 20,
  total: 0
})

// 规则数据
const rules = ref([])

// 标签页配置
const tabs = [
  { key: 'reminders', label: '提醒记录' },
  { key: 'rules', label: '规则管理' }
]

// 操作按钮
const actionButtons = [
  { key: 'generate-fee', label: '生成缴费提醒', type: 'primary' },
  { key: 'generate-notice', label: '生成通知书提醒', type: 'primary' },
  { key: 'process', label: '处理待处理提醒', type: 'success' },
  { key: 'init-rules', label: '初始化默认规则', type: 'warning' },
  { key: 'refresh', label: '刷新', type: 'default' }
]

// 规则表单
const ruleForm = reactive({
  rule_name: '',
  rule_code: '',
  reminder_type: 'fee',
  category: 'annual_fee',
  advance_days: 7,
  priority: 'normal',
  notification_types: 'email,system',
  description: '',
  is_active: true
})

// 规则表单验证规则
const ruleFormRules = {
  rule_name: [{ required: true, message: '请输入规则名称', trigger: 'blur' }],
  rule_code: [{ required: true, message: '请输入规则代码', trigger: 'blur' }],
  reminder_type: [{ required: true, message: '请选择提醒类型', trigger: 'change' }],
  category: [{ required: true, message: '请选择分类', trigger: 'change' }],
  advance_days: [{ required: true, message: '请输入提前天数', trigger: 'blur' }],
  priority: [{ required: true, message: '请选择优先级', trigger: 'change' }]
}

// 提醒详情表单
const reminderDetailForm = reactive({
  shenqingbh: '',
  reminder_type: '',
  category: '',
  priority: '',
  subject: '',
  content: '',
  due_date: '',
  reminder_date: '',
  status: '',
  sent_time: '',
  read_time: '',
  created_at: ''
})

// 工具函数
const getTypeText = (type) => {
  const types = {
    'fee': '缴费提醒',
    'notice': '通知书提醒',
    '缴费': '缴费提醒',
    '年费': '年费提醒',
    '到期': '到期提醒'
  }
  return types[type] || type
}

const getCategoryText = (category) => {
  const categories = {
    'annual_fee': '年费',
    'maintenance_fee': '维持费',
    'application_fee': '申请费',
    'late_fee': '滞纳金',
    'restoration_fee': '恢复费',
    'response': '答复提醒',
    'forward': '转发提醒',
    'inform': '告知提醒'
  }
  return categories[category] || category
}

const getPriorityText = (priority) => {
  const priorities = {
    'low': '低',
    'normal': '普通',
    'high': '高',
    'urgent': '紧急',
    'critical': '危急'
  }
  return priorities[priority] || priority
}

const getStatusText = (status) => {
  const statuses = {
    'pending': '待发送',
    'sent': '已发送',
    'failed': '发送失败',
    'read': '已读取'
  }
  return statuses[status] || status
}

const formatDate = (date) => {
  if (!date) return ''
  return new Date(date).toLocaleString('zh-CN')
}

// API调用函数
const loadStats = async () => {
  try {
    console.log('开始加载统计数据...')
    const response = await unifiedReminderAPI.getReminders({ page: 1, page_size: 1 })
    console.log('统计数据API响应:', response)
    const statsData = response.data?.stats || {}
    console.log('统计数据:', statsData)
    stats.totalReminders = statsData.total_reminders || 0
    stats.pendingReminders = statsData.pending_reminders || 0
    stats.sentReminders = statsData.sent_reminders || 0
    stats.readReminders = statsData.active_reminders || 0
    console.log('更新后的统计数据:', stats)
  } catch (error) {
    console.error('加载统计数据失败:', error)
  }
}

const loadReminders = async (params = {}) => {
  loading.value = true
  try {
    console.log('开始加载提醒记录...', params)
    const response = await unifiedReminderAPI.getReminders({
      page: pagination.page,
      page_size: pagination.pageSize,
      ...params
    })
    console.log('提醒记录API响应:', response)
    const newReminders = response.data?.list || response.data?.reminders || []
    reminders.value = [...newReminders] // 强制创建新数组
    pagination.total = response.data?.total || response.total || response.count || 0
    console.log('更新后的提醒记录:', reminders.value)
    console.log('分页信息:', pagination)
  } catch (error) {
    console.error('加载提醒记录失败:', error)
  } finally {
    loading.value = false
  }
}

const loadRules = async () => {
  try {
    console.log('开始加载规则...')
    const response = await unifiedReminderAPI.getRules()
    console.log('规则API响应:', response)
    const newRules = response.data || []
    rules.value = [...newRules] // 强制创建新数组
    console.log('更新后的规则:', rules.value)
  } catch (error) {
    console.error('加载规则失败:', error)
  }
}

// 事件处理函数
const handleActionClick = async (action) => {
  try {
    switch (action) {
      case 'generate-fee':
        await unifiedReminderAPI.generateFeeReminders()
        alert('缴费提醒生成成功')
        break
      case 'generate-notice':
        await unifiedReminderAPI.generateNoticeReminders()
        alert('通知书提醒生成成功')
        break
      case 'process':
        await unifiedReminderAPI.processPendingReminders()
        alert('待处理提醒处理成功')
        break
      case 'init-rules':
        await unifiedReminderAPI.initDefaultRules()
        alert('默认规则初始化成功')
        await loadRules()
        break
      case 'refresh':
        await loadStats()
        await loadReminders()
        break
    }
    await loadStats()
    await loadReminders()
  } catch (error) {
    console.error('操作失败:', error)
    alert('操作失败: ' + error.message)
  }
}

const handleReminderSearch = (filters) => {
  pagination.page = 1
  loadReminders(filters)
}

const handleReminderReset = () => {
  pagination.page = 1
  loadReminders()
}

const handlePageChange = (page) => {
  pagination.page = page
  loadReminders()
}

const handleSortChange = (sort) => {
  loadReminders({ sort })
}

const handleSizeChange = (size) => {
  pagination.pageSize = size
  pagination.page = 1
  loadReminders()
}

const viewReminder = (reminder) => {
  selectedReminder.value = reminder
  Object.assign(reminderDetailForm, reminder)
  showReminderDetail.value = true
}

const editReminder = (reminder) => {
  // 实现编辑提醒功能
  console.log('编辑提醒:', reminder)
}

const deleteReminder = async (reminder) => {
  if (!confirm('确定要删除这条提醒记录吗？')) return
  
  try {
    await unifiedReminderAPI.deleteReminder(reminder.id)
    alert('删除成功')
    await loadReminders()
  } catch (error) {
    console.error('删除失败:', error)
    alert('删除失败: ' + error.message)
  }
}

const editRule = (rule) => {
  editingRule.value = rule
  Object.assign(ruleForm, rule)
  showRuleForm.value = true
}

const toggleRuleStatus = async (rule) => {
  try {
    const updatedRule = { ...rule, is_active: !rule.is_active }
    await unifiedReminderAPI.updateRule(rule.id, updatedRule)
    alert('规则状态更新成功')
    await loadRules()
  } catch (error) {
    console.error('规则状态更新失败:', error)
    alert('规则状态更新失败: ' + error.message)
  }
}

const deleteRule = async (rule) => {
  if (!confirm('确定要删除这条规则吗？')) return
  
  try {
    await unifiedReminderAPI.deleteRule(rule.id)
    alert('删除成功')
    await loadRules()
  } catch (error) {
    console.error('删除失败:', error)
    alert('删除失败: ' + error.message)
  }
}

const handleRuleSubmit = async (formData) => {
  try {
    if (editingRule.value) {
      await unifiedReminderAPI.updateRule(editingRule.value.id, formData)
      alert('规则更新成功')
    } else {
      await unifiedReminderAPI.createRule(formData)
      alert('规则创建成功')
    }
    showRuleForm.value = false
    editingRule.value = null
    Object.assign(ruleForm, {
      rule_name: '',
      rule_code: '',
      reminder_type: 'fee',
      category: 'annual_fee',
      advance_days: 7,
      priority: 'normal',
      notification_types: 'email,system',
      description: '',
      is_active: true
    })
    await loadRules()
  } catch (error) {
    console.error('规则保存失败:', error)
    alert('规则保存失败: ' + error.message)
  }
}

// 生命周期
onMounted(async () => {
  await Promise.all([
    loadStats(),
    loadReminders(),
    loadRules()
  ])
})
</script>

<style scoped>
.tabs {
  margin-top: 20px;
}

.tab-header {
  display: flex;
  border-bottom: 2px solid #e4e7ed;
  margin-bottom: 20px;
}

.tab-button {
  padding: 12px 24px;
  border: none;
  background: none;
  cursor: pointer;
  font-size: 14px;
  color: #606266;
  border-bottom: 2px solid transparent;
  transition: all 0.3s;
}

.tab-button:hover {
  color: #409eff;
}

.tab-button.active {
  color: #409eff;
  border-bottom-color: #409eff;
}

.tab-content {
  min-height: 400px;
}

.rules-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.rules-header h3 {
  margin: 0;
  color: #303133;
}

.btn-add {
  background: #409eff;
  color: white;
  border: none;
  padding: 8px 16px;
  border-radius: 4px;
  cursor: pointer;
}

.rules-list {
  display: grid;
  gap: 16px;
}

.rule-item {
  border: 1px solid #e4e7ed;
  border-radius: 8px;
  padding: 16px;
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  background: white;
}

.rule-info h4 {
  margin: 0 0 8px 0;
  color: #303133;
}

.rule-info p {
  margin: 0 0 12px 0;
  color: #606266;
  font-size: 14px;
}

.rule-meta {
  display: flex;
  gap: 16px;
  flex-wrap: wrap;
  font-size: 12px;
  color: #909399;
}

.rule-meta span {
  padding: 2px 8px;
  background: #f5f7fa;
  border-radius: 4px;
}

.rule-meta .status.active {
  background: #f0f9ff;
  color: #409eff;
}

.rule-meta .status.inactive {
  background: #fef0f0;
  color: #f56c6c;
}

.rule-actions {
  display: flex;
  gap: 8px;
}

.action-buttons {
  display: flex;
  gap: 8px;
}

.btn-view, .btn-edit, .btn-delete, .btn-toggle {
  padding: 4px 8px;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 12px;
}

.btn-view {
  background: #409eff;
  color: white;
}

.btn-edit {
  background: #67c23a;
  color: white;
}

.btn-delete {
  background: #f56c6c;
  color: white;
}

.btn-toggle {
  background: #e6a23c;
  color: white;
}

.status-badge {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
}

.status-badge.status-pending {
  background: #fdf6ec;
  color: #e6a23c;
}

.status-badge.status-sent {
  background: #f0f9ff;
  color: #409eff;
}

.priority-badge {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
}

.priority-badge.priority-low {
  background: #f0f9eb;
  color: #67c23a;
}

.priority-badge.priority-normal {
  background: #f4f4f4;
  color: #909399;
}

.priority-badge.priority-high {
  background: #fde2e2;
  color: #f56c6c;
}

.priority-badge.priority-urgent {
  background: #fdf6ec;
  color: #e6a23c;
}

.priority-badge.priority-critical {
  background: #fef0f0;
  color: #f56c6c;
}
</style> 