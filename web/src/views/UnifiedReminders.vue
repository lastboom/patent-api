<template>
  <div class="unified-reminders">
    <PageContainer title="统一提醒系统" subtitle="管理专利缴费提醒和通知书提醒">
      <!-- 统计卡片 -->
      <div class="stats-grid">
        <StatCard
          title="总提醒数"
          :value="stats.totalReminders"
          icon="bell"
          color="blue"
        />
        <StatCard
          title="待处理"
          :value="stats.pendingReminders"
          icon="clock"
          color="orange"
        />
        <StatCard
          title="已发送"
          :value="stats.sentReminders"
          icon="check"
          color="green"
        />
        <StatCard
          title="已过期"
          :value="stats.expiredReminders"
          icon="x"
          color="red"
        />
      </div>

      <!-- 操作按钮 -->
      <div class="action-bar">
        <ActionButtons
          :buttons="actionButtons"
          @click="handleActionClick"
        />
      </div>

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
          <!-- 调试信息 -->
          <div style="background: #f0f0f0; padding: 10px; margin: 10px 0; border-radius: 5px;">
            <strong>调试信息:</strong><br>
            加载状态: {{ loading }}<br>
            提醒记录数量: {{ reminders.length }}<br>
            分页信息: {{ pagination.total }} 条记录，第 {{ pagination.page }} 页，每页 {{ pagination.pageSize }} 条<br>
            统计数据: 总提醒数 {{ stats.totalReminders }}，待处理 {{ stats.pendingReminders }}
          </div>
          
          <SearchSection
            :filters="reminderFilters"
            @search="handleReminderSearch"
            @reset="handleReminderReset"
          />
          
          <TableContainer
            :columns="reminderColumns"
            :data="reminders"
            :loading="loading"
            :pagination="pagination"
            @page-change="handlePageChange"
            @sort-change="handleSortChange"
          >
            <template #status="{ row }">
              <span :class="['status-badge', `status-${row.status}`]">
                {{ getStatusText(row.status) }}
              </span>
            </template>
            
            <template #priority="{ row }">
              <span :class="['priority-badge', `priority-${row.priority}`]">
                {{ getPriorityText(row.priority) }}
              </span>
            </template>

            <template #actions="{ row }">
              <div class="action-buttons">
                <button @click="viewReminder(row)" class="btn-view">查看</button>
                <button @click="updateStatus(row, 'read')" class="btn-read">标记已读</button>
                <button @click="deleteReminder(row)" class="btn-delete">删除</button>
              </div>
            </template>
          </TableContainer>
        </div>

        <!-- 规则管理标签页 -->
        <div v-if="activeTab === 'rules'" class="tab-content">
          <div class="rules-header">
            <h3>提醒规则管理</h3>
            <button @click="showRuleForm = true" class="btn-primary">
              新增规则
            </button>
          </div>

          <div class="rules-grid">
            <div
              v-for="rule in rules"
              :key="rule.id"
              class="rule-card"
              :class="{ inactive: !rule.is_active }"
            >
              <div class="rule-header">
                <h4>{{ rule.rule_name }}</h4>
                <div class="rule-badges">
                  <span :class="['type-badge', `type-${rule.reminder_type}`]">
                    {{ getTypeText(rule.reminder_type) }}
                  </span>
                  <span :class="['priority-badge', `priority-${rule.priority}`]">
                    {{ getPriorityText(rule.priority) }}
                  </span>
                </div>
              </div>
              
              <div class="rule-content">
                <p><strong>规则代码:</strong> {{ rule.rule_code }}</p>
                <p><strong>分类:</strong> {{ getCategoryText(rule.category) }}</p>
                <p><strong>提前天数:</strong> {{ rule.advance_days }} 天</p>
                <p><strong>通知类型:</strong> {{ rule.notification_types }}</p>
                <p><strong>描述:</strong> {{ rule.description }}</p>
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
    </PageContainer>

    <!-- 规则表单对话框 -->
    <FormDialog
      v-if="showRuleForm"
      :title="editingRule ? '编辑规则' : '新增规则'"
      :form="ruleForm"
      :rules="ruleFormRules"
      @submit="handleRuleSubmit"
      @cancel="showRuleForm = false"
    />

    <!-- 提醒详情对话框 -->
    <FormDialog
      v-if="showReminderDetail"
      title="提醒详情"
      :form="reminderDetailForm"
      :readonly="true"
      @cancel="showReminderDetail = false"
    />
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { unifiedReminderAPI } from '@/services/api'
import PageContainer from '@/components/base/PageContainer.vue'
import StatCard from '@/components/base/StatCard.vue'
import ActionButtons from '@/components/base/ActionButtons.vue'
import SearchSection from '@/components/base/SearchSection.vue'
import TableContainer from '@/components/base/TableContainer.vue'
import FormDialog from '@/components/base/FormDialog.vue'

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
  expiredReminders: 0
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
  { key: 'init-rules', label: '初始化默认规则', type: 'warning' }
]

// 提醒记录筛选器
const reminderFilters = [
  { key: 'shenqingbh', label: '申请号', type: 'input' },
  { key: 'reminder_type', label: '提醒类型', type: 'select', options: [
    { value: 'fee', label: '缴费提醒' },
    { value: 'notice', label: '通知书提醒' }
  ]},
  { key: 'category', label: '提醒分类', type: 'select', options: [
    { value: 'annual_fee', label: '年费' },
    { value: 'maintenance_fee', label: '维持费' },
    { value: 'response', label: '答复提醒' },
    { value: 'forward', label: '转发提醒' }
  ]},
  { key: 'priority', label: '优先级', type: 'select', options: [
    { value: 'low', label: '低' },
    { value: 'normal', label: '普通' },
    { value: 'high', label: '高' },
    { value: 'urgent', label: '紧急' },
    { value: 'critical', label: '危急' }
  ]},
  { key: 'status', label: '状态', type: 'select', options: [
    { value: 'pending', label: '待处理' },
    { value: 'active', label: '活跃' },
    { value: 'sent', label: '已发送' },
    { value: 'read', label: '已读' },
    { value: 'expired', label: '已过期' }
  ]}
]

// 提醒记录表格列
const reminderColumns = [
  { key: 'shenqingbh', label: '申请号', sortable: true },
  { key: 'reminder_type', label: '提醒类型', formatter: (value) => getTypeText(value) },
  { key: 'category', label: '分类', formatter: (value) => getCategoryText(value) },
  { key: 'priority', label: '优先级', slot: 'priority' },
  { key: 'status', label: '状态', slot: 'status' },
  { key: 'subject', label: '主题' },
  { key: 'due_date', label: '截止日期', formatter: (value) => formatDate(value) },
  { key: 'created_at', label: '创建时间', formatter: (value) => formatDate(value) },
  { key: 'actions', label: '操作', slot: 'actions' }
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

// 规则表单验证
const ruleFormRules = {
  rule_name: [{ required: true, message: '请输入规则名称' }],
  rule_code: [{ required: true, message: '请输入规则代码' }],
  reminder_type: [{ required: true, message: '请选择提醒类型' }],
  category: [{ required: true, message: '请选择提醒分类' }],
  advance_days: [{ required: true, message: '请输入提前天数' }]
}

// 提醒详情表单
const reminderDetailForm = reactive({
  shenqingbh: '',
  reminder_type: '',
  category: '',
  priority: '',
  status: '',
  subject: '',
  content: '',
  due_date: '',
  reminder_date: '',
  created_at: ''
})

// 工具函数
const getTypeText = (type) => {
  const types = {
    fee: '缴费提醒',
    notice: '通知书提醒'
  }
  return types[type] || type
}

const getCategoryText = (category) => {
  const categories = {
    annual_fee: '年费',
    maintenance_fee: '维持费',
    late_fee: '滞纳金',
    restoration_fee: '恢复费',
    application_fee: '申请费',
    response: '答复提醒',
    forward: '转发提醒',
    inform: '告知提醒',
    time_sensitive: '时效性提醒'
  }
  return categories[category] || category
}

const getPriorityText = (priority) => {
  const priorities = {
    low: '低',
    normal: '普通',
    high: '高',
    urgent: '紧急',
    critical: '危急'
  }
  return priorities[priority] || priority
}

const getStatusText = (status) => {
  const statuses = {
    pending: '待处理',
    active: '活跃',
    sent: '已发送',
    read: '已读',
    expired: '已过期',
    cancelled: '已取消'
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
    const response = await unifiedReminderAPI.getReminders({ page: 1, page_size: 1 })
    Object.assign(stats, response.data.stats)
  } catch (error) {
    console.error('加载统计数据失败:', error)
  }
}

const loadReminders = async (params = {}) => {
  loading.value = true
  try {
    const response = await unifiedReminderAPI.getReminders({
      page: pagination.page,
      page_size: pagination.pageSize,
      ...params
    })
    console.log('API响应:', response)
    console.log('提醒记录数据:', response.data.list)
    reminders.value = response.data.list
    pagination.total = response.data.total
    console.log('设置后的reminders:', reminders.value)
    console.log('设置后的pagination:', pagination)
  } catch (error) {
    console.error('加载提醒记录失败:', error)
  } finally {
    loading.value = false
  }
}

const loadRules = async () => {
  try {
    const response = await unifiedReminderAPI.getRules()
    rules.value = response.data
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

const viewReminder = (reminder) => {
  selectedReminder.value = reminder
  Object.assign(reminderDetailForm, reminder)
  showReminderDetail.value = true
}

const updateStatus = async (reminder, status) => {
  try {
    await unifiedReminderAPI.updateReminderStatus(reminder.id, status)
    alert('状态更新成功')
    await loadReminders()
  } catch (error) {
    console.error('状态更新失败:', error)
    alert('状态更新失败: ' + error.message)
  }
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
.unified-reminders {
  padding: 20px;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

.action-bar {
  margin-bottom: 30px;
}

.tabs {
  background: white;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.tab-header {
  display: flex;
  border-bottom: 1px solid #e5e7eb;
}

.tab-button {
  padding: 12px 24px;
  border: none;
  background: none;
  cursor: pointer;
  font-size: 14px;
  color: #6b7280;
  border-bottom: 2px solid transparent;
}

.tab-button.active {
  color: #3b82f6;
  border-bottom-color: #3b82f6;
}

.tab-content {
  padding: 20px;
}

.rules-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 20px;
}

.rules-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 20px;
}

.rule-card {
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  padding: 16px;
  background: white;
}

.rule-card.inactive {
  opacity: 0.6;
}

.rule-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 12px;
}

.rule-header h4 {
  margin: 0;
  font-size: 16px;
  font-weight: 600;
}

.rule-badges {
  display: flex;
  gap: 8px;
}

.rule-content p {
  margin: 4px 0;
  font-size: 14px;
}

.rule-actions {
  display: flex;
  gap: 8px;
  margin-top: 12px;
}

.status-badge {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.status-pending { background: #fef3c7; color: #92400e; }
.status-active { background: #dbeafe; color: #1e40af; }
.status-sent { background: #d1fae5; color: #065f46; }
.status-read { background: #e0e7ff; color: #3730a3; }
.status-expired { background: #fee2e2; color: #991b1b; }

.priority-badge {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.priority-low { background: #f3f4f6; color: #374151; }
.priority-normal { background: #dbeafe; color: #1e40af; }
.priority-high { background: #fef3c7; color: #92400e; }
.priority-urgent { background: #fed7aa; color: #ea580c; }
.priority-critical { background: #fee2e2; color: #991b1b; }

.type-badge {
  padding: 4px 8px;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 500;
}

.type-fee { background: #dbeafe; color: #1e40af; }
.type-notice { background: #d1fae5; color: #065f46; }

.action-buttons {
  display: flex;
  gap: 4px;
}

.btn-view, .btn-read, .btn-delete, .btn-edit, .btn-toggle {
  padding: 4px 8px;
  border: none;
  border-radius: 4px;
  font-size: 12px;
  cursor: pointer;
}

.btn-view { background: #dbeafe; color: #1e40af; }
.btn-read { background: #d1fae5; color: #065f46; }
.btn-delete { background: #fee2e2; color: #991b1b; }
.btn-edit { background: #fef3c7; color: #92400e; }
.btn-toggle { background: #e0e7ff; color: #3730a3; }

.btn-primary {
  padding: 8px 16px;
  background: #3b82f6;
  color: white;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 14px;
}

.btn-primary:hover {
  background: #2563eb;
}
</style> 