<template>
  <div class="fee-reminders">
    <!-- 头部操作栏 -->
    <el-card class="header-card">
      <div class="header-actions">
        <div class="left-actions">
          <el-button type="primary" @click="showAddDialog" :icon="Plus">
            新增提醒
          </el-button>
          <el-button @click="refreshData" :icon="Refresh">
            刷新
          </el-button>
          <el-button @click="exportData" :icon="Download">
            导出
          </el-button>
          <el-button type="warning" @click="getPendingReminders" :icon="Bell">
            待发送提醒
          </el-button>
          <el-button type="success" @click="batchMarkAsSent" :icon="Check" :disabled="selectedRows.length === 0">
            批量标记已发送
          </el-button>
        </div>
        <div class="right-actions">
          <el-select v-model="filterStatus" placeholder="状态筛选" style="width: 120px; margin-right: 10px">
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
            style="width: 250px"
          >
            <template #append>
              <el-button @click="searchReminders" :icon="Search" />
            </template>
          </el-input>
        </div>
      </div>
    </el-card>

    <!-- 统计卡片 -->
    <el-row :gutter="20" class="stats-row">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon total">
              <el-icon><Bell /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.totalReminders || 0 }}</h3>
              <p>提醒总数</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon pending">
              <el-icon><Clock /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.pendingCount || 0 }}</h3>
              <p>待发送</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon sent">
              <el-icon><Check /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.sentCount || 0 }}</h3>
              <p>已发送</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon today">
              <el-icon><Calendar /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.todayCount || 0 }}</h3>
              <p>今日提醒</p>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 缴费提醒列表 -->
    <el-card class="table-card">
      <template #header>
        <div class="card-header">
          <span>缴费提醒列表</span>
          <div class="header-right">
            <el-tag type="info">共 {{ total }} 条记录</el-tag>
            <el-button 
              v-if="selectedRows.length > 0" 
              type="success" 
              size="small"
              @click="batchMarkAsSent"
            >
              批量标记已发送 ({{ selectedRows.length }})
            </el-button>
          </div>
        </div>
      </template>

      <el-table 
        :data="feeReminders" 
        v-loading="loading"
        stripe
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="shenqingbh" label="申请编号" width="150" />
        <el-table-column prop="fee_record_id" label="费用记录ID" width="100" />
        <el-table-column prop="reminder_type" label="提醒类型" width="100" />
        <el-table-column prop="reminder_date" label="提醒日期" width="120">
          <template #default="{ row }">
            {{ formatDate(row.reminder_date) }}
          </template>
        </el-table-column>
        <el-table-column prop="is_sent" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="row.is_sent ? 'success' : 'warning'">
              {{ row.is_sent ? '已发送' : '待发送' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="sent_date" label="发送时间" width="160">
          <template #default="{ row }">
            {{ formatDateTime(row.sent_date) }}
          </template>
        </el-table-column>
        <el-table-column prop="reminder_content" label="提醒内容" min-width="180" show-overflow-tooltip />
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="updated_at" label="更新时间" width="160">
          <template #default="{ row }">
            {{ formatDateTime(row.updated_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="text" @click="viewReminder(row)" :icon="View" size="small">
              查看
            </el-button>
            <el-button type="text" @click="editReminder(row)" :icon="Edit" size="small">
              编辑
            </el-button>
            <el-button 
              v-if="row.is_sent === false" 
              type="text" 
              @click="markAsSent(row)" 
              :icon="Check" 
              size="small"
              style="color: #67c23a"
            >
              标记已发送
            </el-button>
            <el-button 
              v-if="row.is_sent === false" 
              type="text" 
              @click="sendReminder(row)" 
              :icon="Message" 
              size="small"
              style="color: #409eff"
            >
              立即发送
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 新增/编辑对话框 -->
    <el-dialog 
      v-model="dialogVisible" 
      :title="dialogMode === 'add' ? '新增缴费提醒' : '编辑缴费提醒'"
      width="700px"
      @close="resetForm"
    >
      <el-form 
        ref="formRef" 
        :model="formData" 
        :rules="formRules" 
        label-width="120px"
      >
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="申请编号" prop="shenqingbh">
              <el-input v-model="formData.shenqingbh" placeholder="请输入申请编号" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="费用记录ID" prop="fee_record_id">
              <el-input v-model="formData.fee_record_id" placeholder="请输入费用记录ID" />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="提醒类型" prop="reminder_type">
              <el-select v-model="formData.reminder_type" placeholder="请选择提醒类型">
                <el-option label="邮件提醒" value="email" />
                <el-option label="短信提醒" value="sms" />
                <el-option label="系统通知" value="notification" />
                <el-option label="微信提醒" value="wechat" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="提醒日期" prop="reminder_date">
              <el-date-picker
                v-model="formData.reminder_date"
                type="date"
                placeholder="选择提醒日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="发送时间" prop="sent_date">
              <el-date-picker
                v-model="formData.sent_date"
                type="date"
                placeholder="选择发送时间"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态" prop="is_sent">
              <el-select v-model="formData.is_sent" placeholder="请选择状态">
                <el-option label="待发送" value="false" />
                <el-option label="已发送" value="true" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="提醒内容" prop="reminder_content">
              <el-input 
                v-model="formData.reminder_content" 
                type="textarea" 
                :rows="4"
                placeholder="请输入提醒内容" 
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="创建时间" prop="created_at">
              <el-date-picker
                v-model="formData.created_at"
                type="date"
                placeholder="选择创建时间"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="更新时间" prop="updated_at">
              <el-date-picker
                v-model="formData.updated_at"
                type="date"
                placeholder="选择更新时间"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
      </el-form>
      
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm" :loading="submitting">
            {{ dialogMode === 'add' ? '新增' : '更新' }}
          </el-button>
        </span>
      </template>
    </el-dialog>

    <!-- 查看详情对话框 -->
    <el-dialog v-model="viewDialogVisible" title="缴费提醒详情" width="700px">
      <div v-if="selectedReminder" class="reminder-detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="提醒ID">{{ selectedReminder.id }}</el-descriptions-item>
          <el-descriptions-item label="申请编号">{{ selectedReminder.shenqingbh }}</el-descriptions-item>
          <el-descriptions-item label="费用记录ID">{{ selectedReminder.fee_record_id }}</el-descriptions-item>
          <el-descriptions-item label="提醒类型">
            <el-tag :type="getReminderTypeTag(selectedReminder.reminder_type)">
              {{ getReminderTypeText(selectedReminder.reminder_type) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="提醒日期">{{ selectedReminder.reminder_date }}</el-descriptions-item>
          <el-descriptions-item label="发送时间">{{ selectedReminder.sent_date }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="selectedReminder.is_sent ? 'success' : 'warning'">
              {{ selectedReminder.is_sent ? '已发送' : '待发送' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="提醒内容" :span="2">{{ selectedReminder.reminder_content || '无' }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ selectedReminder.created_at }}</el-descriptions-item>
          <el-descriptions-item label="更新时间">{{ selectedReminder.updated_at }}</el-descriptions-item>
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
  Message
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
</style> 