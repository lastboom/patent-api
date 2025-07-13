<template>
  <div class="macos-page">
    <!-- 统计卡片 -->
    <div class="macos-stats-grid">
      <div class="macos-stat-card">
        <div class="stat-icon">
          <el-icon><List /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.totalRecords || 0 }}</div>
          <div class="stat-label">费用记录总数</div>
        </div>
      </div>
      <div class="macos-stat-card">
        <div class="stat-icon">
          <el-icon><Money /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.paidRecords || 0 }}</div>
          <div class="stat-label">已缴费记录</div>
        </div>
      </div>
      <div class="macos-stat-card">
        <div class="stat-icon">
          <el-icon><Warning /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.unpaidRecords || 0 }}</div>
          <div class="stat-label">未缴费记录</div>
        </div>
      </div>
      <div class="macos-stat-card">
        <div class="stat-icon">
          <el-icon><Clock /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.overdueRecords || 0 }}</div>
          <div class="stat-label">逾期记录</div>
        </div>
      </div>
    </div>

    <!-- 操作区域 -->
    <div class="macos-card">
      <div class="macos-card-header">
        <h3>费用记录管理</h3>
        <div class="macos-actions">
          <el-button class="macos-button primary" @click="showAddDialog" :icon="Plus">
            新增费用记录
          </el-button>
          <el-button class="macos-button" @click="refreshData" :icon="Refresh">
            刷新
          </el-button>
          <el-button class="macos-button" @click="exportData" :icon="Download">
            导出
          </el-button>
          <el-button class="macos-button warning" @click="getOverdueRecords" :icon="Warning">
            查看逾期
          </el-button>
        </div>
      </div>

      <!-- 搜索区域 -->
      <div class="macos-search-section">
        <div class="search-row">
          <el-select v-model="searchType" placeholder="搜索类型" class="macos-select">
            <el-option label="申请编号" value="shenqingbh" />
            <el-option label="专利类型" value="patent_type" />
            <el-option label="费用类型" value="fee_type" />
          </el-select>
          <el-input
            v-model="searchQuery"
            placeholder="请输入搜索内容..."
            @keyup.enter="searchRecords"
            clearable
            class="macos-input"
          >
            <template #append>
              <el-button @click="searchRecords" :icon="Search" />
            </template>
          </el-input>
        </div>
      </div>

      <!-- 表格 -->
      <div class="macos-table-container">
        <el-table
          :data="feeRecords"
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
          <el-table-column prop="due_date" label="缴费期限" width="120">
            <template #default="{ row }">
              {{ formatDate(row.due_date) }}
            </template>
          </el-table-column>
          <el-table-column prop="payment_date" label="缴费日期" width="120">
            <template #default="{ row }">
              {{ formatDate(row.payment_date) }}
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="getStatusType(row.status)" class="macos-tag">
                {{ row.status }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="180" fixed="right">
            <template #default="{ row }">
              <el-button size="small" @click="viewRecord(row)" :icon="View">
                查看
              </el-button>
              <el-button size="small" type="primary" @click="editRecord(row)" :icon="Edit">
                编辑
              </el-button>
              <el-button size="small" type="danger" @click="deleteRecord(row)" :icon="Delete">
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
      :title="isEditing ? '编辑费用记录' : '新增费用记录'"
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
        <el-form-item label="缴费期限" prop="due_date">
          <el-date-picker
            v-model="form.due_date"
            type="date"
            placeholder="请选择缴费期限"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="缴费日期" prop="payment_date">
          <el-date-picker
            v-model="form.payment_date"
            type="date"
            placeholder="请选择缴费日期"
            style="width: 100%"
          />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-select v-model="form.status" placeholder="请选择状态">
            <el-option label="待缴费" value="pending" />
            <el-option label="已缴费" value="paid" />
            <el-option label="已逾期" value="overdue" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注" prop="remarks">
          <el-input
            v-model="form.remarks"
            type="textarea"
            :rows="3"
            placeholder="请输入备注"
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
      title="费用记录详情"
      width="600px"
      class="macos-dialog"
    >
      <div class="record-detail" v-if="selectedRecord">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="申请编号">{{ selectedRecord.shenqingbh }}</el-descriptions-item>
          <el-descriptions-item label="专利类型">{{ selectedRecord.patent_type }}</el-descriptions-item>
          <el-descriptions-item label="费用类型">{{ selectedRecord.fee_type }}</el-descriptions-item>
          <el-descriptions-item label="费用金额">¥{{ selectedRecord.amount }}</el-descriptions-item>
          <el-descriptions-item label="缴费期限">{{ formatDate(selectedRecord.due_date) }}</el-descriptions-item>
          <el-descriptions-item label="缴费日期">{{ formatDate(selectedRecord.payment_date) }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="getStatusType(selectedRecord.status)">
              {{ selectedRecord.status }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ formatDate(selectedRecord.created_at) }}</el-descriptions-item>
          <el-descriptions-item label="备注" :span="2">{{ selectedRecord.remarks || '-' }}</el-descriptions-item>
        </el-descriptions>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { feeRecordApi } from '@/services/api'
import { formatDateTime, formatDate } from '@/utils/format'
import { 
  Plus, 
  Refresh, 
  Download, 
  Search, 
  Warning,
  List,
  Clock,
  Check,
  View,
  Edit,
  Delete,
  Money
} from '@element-plus/icons-vue'

// 数据
const loading = ref(false)
const submitting = ref(false)
const feeRecords = ref([])
const selectedRows = ref([])
const total = ref(0)
const searchQuery = ref('')
const searchType = ref('shenqingbh')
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
const selectedRecord = ref(null)

// 表单
const formRef = ref()
const formData = reactive({
  shenqingbh: '',
  patent_type: '',
  fee_type: '',
  fee_year: null,
  fee_amount: 0,
  late_fee: 0,
  total_amount: 0,
  due_date: '',
  grace_period_end: '',
  restore_period_end: '',
  fee_status: 'pending',
  payment_date: '',
  notes: ''
})

const formRules = {
  shenqingbh: [
    { required: true, message: '请输入申请编号', trigger: 'blur' }
  ],
  patent_type: [
    { required: true, message: '请选择专利类型', trigger: 'change' }
  ],
  fee_type: [
    { required: true, message: '请选择费用类型', trigger: 'change' }
  ],
  fee_amount: [
    { required: true, message: '请输入基础费用', trigger: 'blur' }
  ],
  due_date: [
    { required: true, message: '请选择缴费截止日期', trigger: 'change' }
  ]
}

// 监听费用变化，自动计算总费用
watch([() => formData.fee_amount, () => formData.late_fee], () => {
  formData.total_amount = (formData.fee_amount || 0) + (formData.late_fee || 0)
})

// 获取费用记录列表
const fetchFeeRecords = async () => {
  loading.value = true
  try {
    const res = await feeRecordApi.getFeeRecords({
      page: pagination.page,
      pageSize: pagination.pageSize,
      search: searchQuery.value
    })
    feeRecords.value = (res.data && res.data.list) ? res.data.list : []
    total.value = (res.data && res.data.total) ? res.data.total : 0
    pagination.page = (res.data && res.data.page) ? res.data.page : 1
    pagination.pageSize = (res.data && res.data.page_size) ? res.data.page_size : 20
  } catch (e) {
    feeRecords.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

// 获取统计信息
const getStats = async () => {
  try {
    const response = await feeRecordApi.getFeeRecordStats()
    stats.value = response.data || response
  } catch (error) {
    console.error('获取统计信息失败:', error)
  }
}

// 获取逾期记录
const getOverdueRecords = async () => {
  try {
    const response = await feeRecordApi.getOverdueFeeRecords({
      page: 1,
      pageSize: 100
    })
    const overdueRecords = response.data?.items || response.items || []
    
    if (overdueRecords.length > 0) {
      ElMessage.warning(`发现 ${overdueRecords.length} 条逾期费用记录`)
      // 可以在这里显示逾期记录的详细信息
    } else {
      ElMessage.success('暂无逾期费用记录')
    }
  } catch (error) {
    console.error('获取逾期记录失败:', error)
    ElMessage.error('获取逾期记录失败')
  }
}

// 搜索费用记录
const searchRecords = () => {
  pagination.page = 1
  fetchFeeRecords()
}

// 刷新数据
const refreshData = () => {
  fetchFeeRecords()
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

// 查看费用记录
const viewRecord = (row) => {
  selectedRecord.value = row
  viewDialogVisible.value = true
}

// 编辑费用记录
const editRecord = (row) => {
  dialogMode.value = 'edit'
  Object.assign(formData, row)
  dialogVisible.value = true
}

// 标记为已缴费
const markAsPaid = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要将申请编号 "${row.shenqingbh}" 的费用记录标记为已缴费吗？`,
      '确认操作',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await feeRecordApi.updateFeeRecord(row.id, {
      fee_status: 'paid',
      payment_date: new Date().toISOString().split('T')[0]
    })
    ElMessage.success('标记成功')
    refreshData()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('标记失败:', error)
      ElMessage.error('标记失败')
    }
  }
}

// 批量更新状态
const batchUpdateStatus = async () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请先选择要操作的记录')
    return
  }
  
  try {
    await ElMessageBox.confirm(
      `确定要将选中的 ${selectedRows.value.length} 条记录标记为已缴费吗？`,
      '批量操作确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    // 这里应该调用批量更新的API
    for (const record of selectedRows.value) {
      if (record.fee_status === 'pending') {
        await feeRecordApi.updateFeeRecord(record.id, {
          fee_status: 'paid',
          payment_date: new Date().toISOString().split('T')[0]
        })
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
      await feeRecordApi.createFeeRecord(formData)
      ElMessage.success('新增费用记录成功')
    } else {
      await feeRecordApi.updateFeeRecord(formData.id, formData)
      ElMessage.success('更新费用记录成功')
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
    patent_type: '',
    fee_type: '',
    fee_year: null,
    fee_amount: 0,
    late_fee: 0,
    total_amount: 0,
    due_date: '',
    grace_period_end: '',
    restore_period_end: '',
    fee_status: 'pending',
    payment_date: '',
    notes: ''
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
  fetchFeeRecords()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  fetchFeeRecords()
}

// 获取专利类型标签
const getPatentTypeTag = (type) => {
  const tagMap = {
    'invention': 'primary',
    'utility_model': 'success',
    'design': 'warning'
  }
  return tagMap[type] || 'info'
}

// 获取专利类型文本
const getPatentTypeText = (type) => {
  const textMap = {
    'invention': '发明专利',
    'utility_model': '实用新型',
    'design': '外观设计'
  }
  return textMap[type] || type
}

// 获取费用类型文本
const getFeeTypeText = (type) => {
  const textMap = {
    'application': '申请费',
    'examination': '实质审查费',
    'annual': '年费',
    'stamp': '印花税',
    'registration': '登记费',
    'publication': '公告费'
  }
  return textMap[type] || type
}

// 获取费用状态标签
const getFeeStatusTag = (status) => {
  const tagMap = {
    'pending': 'warning',
    'paid': 'success',
    'overdue': 'danger',
    'exempted': 'info'
  }
  return tagMap[status] || 'info'
}

// 获取费用状态文本
const getFeeStatusText = (status) => {
  const textMap = {
    'pending': '待缴费',
    'paid': '已缴费',
    'overdue': '已逾期',
    'exempted': '已减免'
  }
  return textMap[status] || status
}

// 获取剩余天数标签
const getRemainingDaysTag = (days) => {
  if (days < 0) return 'danger'
  if (days <= 30) return 'warning'
  if (days <= 90) return 'primary'
  return 'success'
}

// 初始化
onMounted(() => {
  fetchFeeRecords()
  getStats()
})
</script>

<style scoped>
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
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  font-size: 24px;
  box-shadow: 0 4px 16px rgba(102, 126, 234, 0.3);
}

.stat-content {
  flex: 1;
}

.stat-number {
  font-size: 32px;
  font-weight: 700;
  color: #2c3e50;
  margin-bottom: 4px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.stat-label {
  font-size: 14px;
  color: #64748b;
  font-weight: 500;
}

.macos-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  overflow: hidden;
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
}

.macos-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 12px 48px rgba(0, 0, 0, 0.15);
}

.macos-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 24px;
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.8) 0%, rgba(248, 249, 250, 0.8) 100%);
}

.macos-card-header h3 {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: #2c3e50;
}

.macos-actions {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
}

.macos-button {
  padding: 8px 16px;
  border-radius: 8px;
  font-weight: 500;
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
  backdrop-filter: blur(10px);
  border: 1px solid rgba(0, 0, 0, 0.1);
  background: rgba(255, 255, 255, 0.9);
}

.macos-button:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.macos-button.primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
}

.macos-button.warning {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
  color: white;
  border: none;
}

.macos-search-section {
  padding: 0 24px 24px;
  background: rgba(255, 255, 255, 0.6);
}

.search-row {
  display: flex;
  gap: 16px;
  align-items: center;
}

.macos-select {
  width: 150px;
}

.macos-input {
  flex: 1;
  max-width: 300px;
}

.macos-table-container {
  padding: 0 24px;
  background: rgba(255, 255, 255, 0.6);
}

.macos-table {
  background: transparent;
}

.macos-table .el-table__header {
  background: rgba(248, 249, 250, 0.8);
}

.macos-table .el-table__body tr:hover {
  background: rgba(102, 126, 234, 0.05);
}

.macos-tag {
  border-radius: 8px;
  font-weight: 500;
  padding: 4px 12px;
}

.amount {
  font-weight: 600;
  color: #27ae60;
}

.macos-pagination {
  padding: 24px;
  display: flex;
  justify-content: flex-end;
  background: rgba(255, 255, 255, 0.6);
}

.macos-dialog {
  border-radius: 16px;
  overflow: hidden;
}

.macos-dialog .el-dialog__header {
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.8) 0%, rgba(248, 249, 250, 0.8) 100%);
  padding: 20px 24px;
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
}

.macos-dialog .el-dialog__body {
  padding: 24px;
  background: rgba(255, 255, 255, 0.6);
}

.macos-form .el-form-item {
  margin-bottom: 20px;
}

.macos-dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
  padding: 20px 24px;
  background: rgba(248, 249, 250, 0.8);
  border-top: 1px solid rgba(0, 0, 0, 0.05);
}

.record-detail {
  padding: 20px 0;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .macos-stats-grid {
    grid-template-columns: 1fr;
  }
  
  .macos-card-header {
    flex-direction: column;
    gap: 16px;
    align-items: flex-start;
  }
  
  .search-row {
    flex-direction: column;
    align-items: stretch;
  }
  
  .macos-select,
  .macos-input {
    width: 100%;
    max-width: none;
  }
}
</style> 