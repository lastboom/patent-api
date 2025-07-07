<template>
  <div class="fee-records">
    <!-- 头部操作栏 -->
    <el-card class="header-card">
      <div class="header-actions">
        <div class="left-actions">
          <el-button type="primary" @click="showAddDialog" :icon="Plus">
            新增费用记录
          </el-button>
          <el-button @click="refreshData" :icon="Refresh">
            刷新
          </el-button>
          <el-button @click="exportData" :icon="Download">
            导出
          </el-button>
          <el-button type="warning" @click="getOverdueRecords" :icon="Warning">
            查看逾期
          </el-button>
        </div>
        <div class="right-actions">
          <el-select v-model="searchType" placeholder="搜索类型" style="width: 120px; margin-right: 10px">
            <el-option label="申请编号" value="shenqingbh" />
            <el-option label="专利类型" value="patent_type" />
            <el-option label="费用类型" value="fee_type" />
          </el-select>
          <el-input
            v-model="searchQuery"
            placeholder="请输入搜索内容..."
            @keyup.enter="searchRecords"
            clearable
            style="width: 250px"
          >
            <template #append>
              <el-button @click="searchRecords" :icon="Search" />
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
              <el-icon><List /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.totalRecords || 0 }}</h3>
              <p>费用记录总数</p>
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
              <p>待缴费</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon paid">
              <el-icon><Check /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.paidCount || 0 }}</h3>
              <p>已缴费</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon overdue">
              <el-icon><Warning /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.overdueCount || 0 }}</h3>
              <p>已逾期</p>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 费用记录列表 -->
    <el-card class="table-card">
      <template #header>
        <div class="card-header">
          <span>费用记录列表</span>
          <div class="header-right">
            <el-tag type="info">共 {{ total }} 条记录</el-tag>
            <el-button 
              v-if="selectedRows.length > 0" 
              type="success" 
              size="small"
              @click="batchUpdateStatus"
            >
              批量标记已缴费
            </el-button>
          </div>
        </div>
      </template>

      <el-table 
        :data="feeRecords" 
        v-loading="loading"
        stripe
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="shenqingbh" label="申请编号" width="150" />
        <el-table-column prop="patent_type" label="专利类型" width="100">
          <template #default="{ row }">
            <el-tag :type="getPatentTypeTag(row.patent_type)">
              {{ getPatentTypeText(row.patent_type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="fee_type" label="费用类型" width="120">
          <template #default="{ row }">
            <el-tag type="primary">{{ getFeeTypeText(row.fee_type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="fee_year" label="年费年度" width="100" />
        <el-table-column prop="fee_amount" label="基础费用" width="100">
          <template #default="{ row }">
            ¥{{ (row.fee_amount || 0).toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="late_fee" label="滞纳金" width="100">
          <template #default="{ row }">
            ¥{{ (row.late_fee || 0).toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="total_amount" label="总费用" width="100">
          <template #default="{ row }">
            <span style="font-weight: bold; color: #f56c6c">
              ¥{{ (row.total_amount || 0).toFixed(2) }}
            </span>
          </template>
        </el-table-column>
        <el-table-column prop="due_date" label="缴费截止日期" width="120">
          <template #default="{ row }">
            {{ formatDate(row.due_date) }}
          </template>
        </el-table-column>
        <el-table-column prop="remaining_days" label="剩余天数" width="100">
          <template #default="{ row }">
            <el-tag :type="getRemainingDaysTag(row.remaining_days)">
              {{ row.remaining_days >= 0 ? `${row.remaining_days}天` : `逾期${Math.abs(row.remaining_days)}天` }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="fee_status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getFeeStatusTag(row.fee_status)">
              {{ getFeeStatusText(row.fee_status) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="payment_date" label="缴费日期" width="120">
          <template #default="{ row }">
            {{ formatDate(row.payment_date) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ row }">
            <el-button type="text" @click="viewRecord(row)" :icon="View" size="small">
              查看
            </el-button>
            <el-button type="text" @click="editRecord(row)" :icon="Edit" size="small">
              编辑
            </el-button>
            <el-button 
              v-if="row.fee_status === 'pending'" 
              type="text" 
              @click="markAsPaid(row)" 
              :icon="Check" 
              size="small"
              style="color: #67c23a"
            >
              标记已缴费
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
      :title="dialogMode === 'add' ? '新增费用记录' : '编辑费用记录'"
      width="800px"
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
            <el-form-item label="专利类型" prop="patent_type">
              <el-select v-model="formData.patent_type" placeholder="请选择专利类型">
                <el-option label="发明专利" value="invention" />
                <el-option label="实用新型" value="utility_model" />
                <el-option label="外观设计" value="design" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="费用类型" prop="fee_type">
              <el-select v-model="formData.fee_type" placeholder="请选择费用类型">
                <el-option label="申请费" value="application" />
                <el-option label="实质审查费" value="examination" />
                <el-option label="年费" value="annual" />
                <el-option label="印花税" value="stamp" />
                <el-option label="登记费" value="registration" />
                <el-option label="公告费" value="publication" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="年费年度" prop="fee_year">
              <el-input-number 
                v-model="formData.fee_year" 
                :min="1" 
                :max="20"
                placeholder="请输入年费年度"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="基础费用" prop="fee_amount">
              <el-input-number 
                v-model="formData.fee_amount" 
                :min="0" 
                :precision="2"
                placeholder="请输入基础费用"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="滞纳金" prop="late_fee">
              <el-input-number 
                v-model="formData.late_fee" 
                :min="0" 
                :precision="2"
                placeholder="请输入滞纳金"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="总费用" prop="total_amount">
              <el-input-number 
                v-model="formData.total_amount" 
                :min="0" 
                :precision="2"
                placeholder="自动计算"
                disabled
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="8">
            <el-form-item label="缴费截止日期" prop="due_date">
              <el-date-picker
                v-model="formData.due_date"
                type="date"
                placeholder="选择缴费截止日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="宽限期截止" prop="grace_period_end">
              <el-date-picker
                v-model="formData.grace_period_end"
                type="date"
                placeholder="选择宽限期截止日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="8">
            <el-form-item label="恢复期截止" prop="restore_period_end">
              <el-date-picker
                v-model="formData.restore_period_end"
                type="date"
                placeholder="选择恢复期截止日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="费用状态" prop="fee_status">
              <el-select v-model="formData.fee_status" placeholder="请选择费用状态">
                <el-option label="待缴费" value="pending" />
                <el-option label="已缴费" value="paid" />
                <el-option label="已逾期" value="overdue" />
                <el-option label="已减免" value="exempted" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="缴费日期" prop="payment_date">
              <el-date-picker
                v-model="formData.payment_date"
                type="date"
                placeholder="选择缴费日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-form-item label="备注" prop="notes">
          <el-input 
            v-model="formData.notes" 
            type="textarea" 
            :rows="3"
            placeholder="请输入备注信息" 
          />
        </el-form-item>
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
    <el-dialog v-model="viewDialogVisible" title="费用记录详情" width="700px">
      <div v-if="selectedRecord" class="record-detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="记录ID">{{ selectedRecord.id }}</el-descriptions-item>
          <el-descriptions-item label="申请编号">{{ selectedRecord.shenqingbh }}</el-descriptions-item>
          <el-descriptions-item label="专利类型">
            <el-tag :type="getPatentTypeTag(selectedRecord.patent_type)">
              {{ getPatentTypeText(selectedRecord.patent_type) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="费用类型">
            <el-tag type="primary">{{ getFeeTypeText(selectedRecord.fee_type) }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="年费年度">{{ selectedRecord.fee_year || '无' }}</el-descriptions-item>
          <el-descriptions-item label="基础费用">¥{{ (selectedRecord.fee_amount || 0).toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="滞纳金">¥{{ (selectedRecord.late_fee || 0).toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="总费用">
            <span style="font-weight: bold; color: #f56c6c">
              ¥{{ (selectedRecord.total_amount || 0).toFixed(2) }}
            </span>
          </el-descriptions-item>
          <el-descriptions-item label="缴费截止日期">{{ selectedRecord.due_date }}</el-descriptions-item>
          <el-descriptions-item label="宽限期截止">{{ selectedRecord.grace_period_end || '无' }}</el-descriptions-item>
          <el-descriptions-item label="恢复期截止">{{ selectedRecord.restore_period_end || '无' }}</el-descriptions-item>
          <el-descriptions-item label="剩余天数">
            <el-tag :type="getRemainingDaysTag(selectedRecord.remaining_days)">
              {{ selectedRecord.remaining_days >= 0 ? `${selectedRecord.remaining_days}天` : `逾期${Math.abs(selectedRecord.remaining_days)}天` }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="费用状态">
            <el-tag :type="getFeeStatusTag(selectedRecord.fee_status)">
              {{ getFeeStatusText(selectedRecord.fee_status) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="缴费日期">{{ selectedRecord.payment_date || '未缴费' }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ formatDateTime(selectedRecord.created_at) }}</el-descriptions-item>
          <el-descriptions-item label="更新时间">{{ formatDateTime(selectedRecord.updated_at) }}</el-descriptions-item>
          <el-descriptions-item label="备注" :span="2">{{ selectedRecord.notes || '无' }}</el-descriptions-item>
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
  Edit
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
.fee-records {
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

.stat-icon.paid {
  background: linear-gradient(45deg, #67c23a, #95d475);
}

.stat-icon.overdue {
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

.record-detail {
  padding: 20px 0;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style> 