<template>
  <div class="macos-page">
    <!-- 统计卡片 -->
    <div class="macos-stats-grid">
      <div class="macos-stat-card">
        <div class="stat-icon">
          <el-icon><Bell /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.totalReminders || 0 }}</div>
          <div class="stat-label">提醒总数</div>
        </div>
      </div>
      <div class="macos-stat-card">
        <div class="stat-icon">
          <el-icon><Clock /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.pendingReminders || 0 }}</div>
          <div class="stat-label">待发送</div>
        </div>
      </div>
      <div class="macos-stat-card">
        <div class="stat-icon">
          <el-icon><Check /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.sentReminders || 0 }}</div>
          <div class="stat-label">已发送</div>
        </div>
      </div>
      <div class="macos-stat-card">
        <div class="stat-icon">
          <el-icon><View /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.readReminders || 0 }}</div>
          <div class="stat-label">已读取</div>
        </div>
      </div>
    </div>

    <!-- 操作区域 -->
    <div class="macos-card">
      <div class="macos-card-header">
        <h3>缴费提醒管理</h3>
        <div class="macos-actions">
          <el-button class="macos-button primary" @click="showAddDialog" :icon="Plus">
            新增提醒
          </el-button>
          <el-button class="macos-button" @click="refreshData" :icon="Refresh">
            刷新
          </el-button>
          <el-button class="macos-button" @click="exportData" :icon="Download">
            导出
          </el-button>
          <el-button class="macos-button warning" @click="getPendingReminders" :icon="Bell">
            待发送提醒
          </el-button>
          <el-button class="macos-button success" @click="batchMarkAsSent" :icon="Check" :disabled="selectedRows.length === 0">
            批量标记已发送
          </el-button>
        </div>
      </div>

      <!-- 搜索区域 -->
      <div class="macos-search-section">
        <div class="search-row">
          <el-select v-model="filterStatus" placeholder="状态筛选" class="macos-select">
            <el-option label="全部" value="" />
            <el-option label="待发送" value="pending" />
            <el-option label="已发送" value="sent" />
            <el-option label="已读取" value="read" />
            <el-option label="已忽略" value="ignored" />
          </el-select>
          <el-input
            v-model="searchQuery"
            placeholder="搜索申请编号..."
            @keyup.enter="searchReminders"
            clearable
            class="macos-input"
          >
            <template #append>
              <el-button @click="searchReminders" :icon="Search" />
            </template>
          </el-input>
        </div>
      </div>

      <!-- 表格 -->
      <div class="macos-table-container">
        <el-table
          :data="feeReminders"
          v-loading="loading"
          class="macos-table"
          height="500"
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="55" />
          <el-table-column prop="shenqingbh" label="申请编号" width="150" />
          <el-table-column prop="patent_type" label="专利类型" width="120" />
          <el-table-column prop="fee_type" label="费用类型" width="120" />
          <el-table-column prop="amount" label="费用金额" width="120">
            <template #default="{ row }">
              <span class="amount">¥{{ row.amount }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="due_date" label="到期日期" width="120">
            <template #default="{ row }">
              {{ formatDate(row.due_date) }}
            </template>
          </el-table-column>
          <el-table-column prop="remind_date" label="提醒日期" width="120">
            <template #default="{ row }">
              {{ formatDate(row.remind_date) }}
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="getStatusType(row.status)" class="macos-tag">
                {{ row.status }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="200" fixed="right">
            <template #default="{ row }">
              <el-button size="small" @click="viewReminder(row)" :icon="View">
                查看
              </el-button>
              <el-button size="small" type="primary" @click="editReminder(row)" :icon="Edit">
                编辑
              </el-button>
              <el-button size="small" type="success" @click="markAsSent(row)" :icon="Check" v-if="row.status === 'pending'">
                标记已发送
              </el-button>
              <el-button size="small" type="danger" @click="deleteReminder(row)" :icon="Delete">
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>
      </div>

      <!-- 分页 -->
      <div class="macos-pagination">
        <el-pagination
          v-model:current-page="currentPage"
          v-model:page-size="pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </div>

    <!-- 新增/编辑对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="isEditing ? '编辑提醒' : '新增提醒'"
      width="600px"
      class="macos-dialog"
    >
      <el-form
        ref="formRef"
        :model="form"
        :rules="rules"
        label-width="120px"
        class="macos-form"
      >
        <el-form-item label="申请编号" prop="shenqingbh">
          <el-input v-model="form.shenqingbh" placeholder="请输入申请编号" />
        </el-form-item>
        <el-form-item label="专利类型" prop="patent_type">
          <el-select v-model="form.patent_type" placeholder="请选择专利类型">
            <el-option label="发明专利" value="invention" />
            <el-option label="实用新型" value="utility_model" />
            <el-option label="外观设计" value="design" />
          </el-select>
        </el-form-item>
        <el-form-item label="费用类型" prop="fee_type">
          <el-select v-model="form.fee_type" placeholder="请选择费用类型">
            <el-option label="申请费" value="application_fee" />
            <el-option label="实质审查费" value="examination_fee" />
            <el-option label="年费" value="annual_fee" />
            <el-option label="印花税" value="stamp_duty" />
          </el-select>
        </el-form-item>
        <el-form-item label="费用金额" prop="amount">
          <el-input-number
            v-model="form.amount"
            :min="0"
            :precision="2"
            placeholder="请输入费用金额"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="到期日期" prop="due_date">
          <el-date-picker
            v-model="form.due_date"
            type="date"
            placeholder="请选择到期日期"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="提醒日期" prop="remind_date">
          <el-date-picker
            v-model="form.remind_date"
            type="date"
            placeholder="请选择提醒日期"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-select v-model="form.status" placeholder="请选择状态">
            <el-option label="待发送" value="pending" />
            <el-option label="已发送" value="sent" />
            <el-option label="已读取" value="read" />
            <el-option label="已忽略" value="ignored" />
          </el-select>
        </el-form-item>
        <el-form-item label="提醒内容" prop="content">
          <el-input
            v-model="form.content"
            type="textarea"
            :rows="3"
            placeholder="请输入提醒内容"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="macos-dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm">确定</el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 详情对话框 -->
    <el-dialog
      v-model="detailDialogVisible"
      title="提醒详情"
      width="600px"
      class="macos-dialog"
    >
      <div class="reminder-detail" v-if="selectedReminder">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="申请编号">{{ selectedReminder.shenqingbh }}</el-descriptions-item>
          <el-descriptions-item label="专利类型">{{ selectedReminder.patent_type }}</el-descriptions-item>
          <el-descriptions-item label="费用类型">{{ selectedReminder.fee_type }}</el-descriptions-item>
          <el-descriptions-item label="费用金额">¥{{ selectedReminder.amount }}</el-descriptions-item>
          <el-descriptions-item label="到期日期">{{ formatDate(selectedReminder.due_date) }}</el-descriptions-item>
          <el-descriptions-item label="提醒日期">{{ formatDate(selectedReminder.remind_date) }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="getStatusType(selectedReminder.status)">
              {{ selectedReminder.status }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ formatDate(selectedReminder.created_at) }}</el-descriptions-item>
          <el-descriptions-item label="提醒内容" :span="2">{{ selectedReminder.content || '-' }}</el-descriptions-item>
        </el-descriptions>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { feeReminderApi } from '@/services/api'
import { formatDateTime, formatDate } from '@/utils/format'
import { 
  Plus, 
  Refresh, 
  Download, 
  Search, 
  Bell,
  Clock,
  Check,
  Calendar,
  View,
  Edit,
  Message,
  Delete
} from '@element-plus/icons-vue'

// 数据
const loading = ref(false)
const submitting = ref(false)
const feeReminders = ref([])
const selectedRows = ref([])
const total = ref(0)
const searchQuery = ref('')
const filterStatus = ref('')
const stats = ref({})

// 分页
const pagination = reactive({
  page: 1,
  pageSize: 20
})

// 对话框
const dialogVisible = ref(false)
const viewDialogVisible = ref(false)
const dialogMode = ref('add') // add | edit
const selectedReminder = ref(null)

// 表单
const formRef = ref()
const formData = reactive({
  shenqingbh: '',
  fee_record_id: '',
  reminder_type: 'email',
  reminder_date: '',
  sent_date: '',
  is_sent: false,
  reminder_content: '',
  created_at: '',
  updated_at: ''
})

const formRules = {
  shenqingbh: [
    { required: true, message: '请输入申请编号', trigger: 'blur' }
  ],
  fee_record_id: [
    { required: true, message: '请输入费用记录ID', trigger: 'blur' }
  ],
  reminder_type: [
    { required: true, message: '请选择提醒类型', trigger: 'change' }
  ],
  reminder_date: [
    { required: true, message: '请选择提醒日期', trigger: 'change' }
  ],
  sent_date: [
    { required: true, message: '请选择发送时间', trigger: 'change' }
  ],
  reminder_content: [
    { required: true, message: '请输入提醒内容', trigger: 'blur' }
  ]
}

// 获取缴费提醒列表
const fetchFeeReminders = async () => {
  loading.value = true
  try {
    const res = await feeReminderApi.getFeeReminders({
      page: pagination.page,
      pageSize: pagination.pageSize,
      search: searchQuery.value
    })
    feeReminders.value = (res.data && res.data.list) ? res.data.list : []
    total.value = (res.data && res.data.total) ? res.data.total : 0
    pagination.page = (res.data && res.data.page) ? res.data.page : 1
    pagination.pageSize = (res.data && res.data.page_size) ? res.data.page_size : 20
  } catch (e) {
    feeReminders.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

// 获取统计信息
const getStats = async () => {
  try {
    const response = await feeReminderApi.getFeeReminderStats()
    stats.value = response.data || response
  } catch (error) {
    console.error('获取统计信息失败:', error)
  }
}

// 获取待发送提醒
const getPendingReminders = async () => {
  try {
    const response = await feeReminderApi.getPendingFeeReminders({
      page: 1,
      pageSize: 100
    })
    const pendingReminders = response.data?.items || response.items || []
    
    if (pendingReminders.length > 0) {
      ElMessage.warning(`发现 ${pendingReminders.length} 条待发送的提醒`)
    } else {
      ElMessage.success('暂无待发送的提醒')
    }
  } catch (error) {
    console.error('获取待发送提醒失败:', error)
    ElMessage.error('获取待发送提醒失败')
  }
}

// 搜索缴费提醒
const searchReminders = () => {
  pagination.page = 1
  fetchFeeReminders()
}

// 刷新数据
const refreshData = () => {
  fetchFeeReminders()
  getStats()
}

// 导出数据
const exportData = () => {
  ElMessage.info('导出功能开发中...')
}

// 显示新增对话框
const showAddDialog = () => {
  dialogMode.value = 'add'
  resetForm()
  dialogVisible.value = true
}

// 查看缴费提醒
const viewReminder = (row) => {
  selectedReminder.value = row
  viewDialogVisible.value = true
}

// 编辑缴费提醒
const editReminder = (row) => {
  dialogMode.value = 'edit'
  Object.assign(formData, row)
  dialogVisible.value = true
}

// 标记为已发送
const markAsSent = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要将申请编号 "${row.shenqingbh}" 的提醒标记为已发送吗？`,
      '确认操作',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await feeReminderApi.markFeeReminderAsSent(row.id)
    ElMessage.success('标记成功')
    refreshData()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('标记失败:', error)
      ElMessage.error('标记失败')
    }
  }
}

// 立即发送提醒
const sendReminder = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要立即发送申请编号 "${row.shenqingbh}" 的提醒吗？`,
      '发送确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    // 这里应该调用发送提醒的API
    ElMessage.info('发送功能开发中...')
    // await feeReminderApi.sendFeeReminder(row.id)
    // ElMessage.success('发送成功')
    // refreshData()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('发送失败:', error)
      ElMessage.error('发送失败')
    }
  }
}

// 批量标记为已发送
const batchMarkAsSent = async () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请先选择要操作的记录')
    return
  }
  
  try {
    await ElMessageBox.confirm(
      `确定要将选中的 ${selectedRows.value.length} 条提醒标记为已发送吗？`,
      '批量操作确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    // 这里应该调用批量标记的API
    for (const reminder of selectedRows.value) {
      if (reminder.is_sent === false) {
        await feeReminderApi.markFeeReminderAsSent(reminder.id)
      }
    }
    
    ElMessage.success('批量操作成功')
    refreshData()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('批量操作失败:', error)
      ElMessage.error('批量操作失败')
    }
  }
}

// 提交表单
const submitForm = async () => {
  if (!formRef.value) return
  
  try {
    await formRef.value.validate()
    submitting.value = true
    
    if (dialogMode.value === 'add') {
      await feeReminderApi.createFeeReminder(formData)
      ElMessage.success('新增缴费提醒成功')
    } else {
      await feeReminderApi.updateFeeReminder(formData.id, formData)
      ElMessage.success('更新缴费提醒成功')
    }
    
    dialogVisible.value = false
    refreshData()
  } catch (error) {
    if (error.message) {
      console.error('提交表单失败:', error)
      ElMessage.error('操作失败')
    }
  } finally {
    submitting.value = false
  }
}

// 重置表单
const resetForm = () => {
  Object.assign(formData, {
    shenqingbh: '',
    fee_record_id: '',
    reminder_type: 'email',
    reminder_date: '',
    sent_date: '',
    is_sent: false,
    reminder_content: '',
    created_at: '',
    updated_at: ''
  })
  formRef.value?.clearValidate()
}

// 选择变化
const handleSelectionChange = (selection) => {
  selectedRows.value = selection
}

// 分页变化
const handleSizeChange = (size) => {
  pagination.pageSize = size
  pagination.page = 1
  fetchFeeReminders()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  fetchFeeReminders()
}

// 获取提醒类型标签
const getReminderTypeTag = (type) => {
  const tagMap = {
    'email': 'primary',
    'sms': 'success',
    'notification': 'warning',
    'wechat': 'info'
  }
  return tagMap[type] || 'info'
}

// 获取提醒类型文本
const getReminderTypeText = (type) => {
  const textMap = {
    'email': '邮件提醒',
    'sms': '短信提醒',
    'notification': '系统通知',
    'wechat': '微信提醒'
  }
  return textMap[type] || type
}

// 获取状态类型标签
const getStatusType = (status) => {
  const tagMap = {
    'pending': 'warning',
    'sent': 'success',
    'read': 'info',
    'ignored': 'danger'
  }
  return tagMap[status] || 'info'
}

// 初始化
onMounted(() => {
  fetchFeeReminders()
  getStats()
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