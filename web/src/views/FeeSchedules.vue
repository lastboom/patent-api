<template>
  <div class="fee-schedules">
    <!-- 头部操作栏 -->
    <el-card class="header-card">
      <div class="header-actions">
        <div class="left-actions">
          <el-button type="primary" @click="showAddDialog" :icon="Plus">
            新增缴费计划
          </el-button>
          <el-button @click="refreshData" :icon="Refresh">
            刷新
          </el-button>
          <el-button @click="exportData" :icon="Download">
            导出
          </el-button>
          <el-button type="warning" @click="getUpcomingSchedules" :icon="Warning">
            即将到期
          </el-button>
        </div>
        <div class="right-actions">
          <el-select v-model="filterType" placeholder="筛选类型" style="width: 120px; margin-right: 10px">
            <el-option label="全部" value="" />
            <el-option label="发明专利" value="invention" />
            <el-option label="实用新型" value="utility_model" />
            <el-option label="外观设计" value="design" />
          </el-select>
          <el-input
            v-model="searchQuery"
            placeholder="搜索申请编号..."
            @keyup.enter="searchSchedules"
            clearable
            style="width: 250px"
          >
            <template #append>
              <el-button @click="searchSchedules" :icon="Search" />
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
              <el-icon><Calendar /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.totalSchedules || 0 }}</h3>
              <p>缴费计划总数</p>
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
            <div class="stat-icon upcoming">
              <el-icon><Warning /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.upcomingCount || 0 }}</h3>
              <p>即将到期</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon completed">
              <el-icon><Check /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.completedCount || 0 }}</h3>
              <p>已完成</p>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 缴费计划列表 -->
    <el-card class="table-card">
      <template #header>
        <div class="card-header">
          <span>缴费计划列表</span>
          <el-tag type="info">共 {{ total }} 条记录</el-tag>
        </div>
      </template>

      <el-table 
        :data="feeSchedules" 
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
        <el-table-column prop="application_date" label="申请日期" width="120">
          <template #default="{ row }">
            {{ formatDate(row.application_date) }}
          </template>
        </el-table-column>
        <el-table-column prop="grant_date" label="授权日期" width="120">
          <template #default="{ row }">
            {{ formatDate(row.grant_date) }}
          </template>
        </el-table-column>
        <el-table-column prop="first_annual_fee_year" label="首次年费年度" width="120" />
        <el-table-column prop="last_fee_year" label="最后缴费年度" width="120" />
        <el-table-column prop="expiry_date" label="专利到期日" width="120">
          <template #default="{ row }">
            {{ formatDate(row.expiry_date) }}
          </template>
        </el-table-column>
        <el-table-column prop="is_active" label="是否有效" width="100">
          <template #default="{ row }">
            <el-tag :type="row.is_active ? 'success' : 'info'">
              {{ row.is_active ? '有效' : '无效' }}
            </el-tag>
          </template>
        </el-table-column>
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
            <el-button type="text" @click="viewSchedule(row)" :icon="View" size="small">
              查看
            </el-button>
            <el-button type="text" @click="editSchedule(row)" :icon="Edit" size="small">
              编辑
            </el-button>
            <el-button 
              type="text" 
              @click="deleteSchedule(row)" 
              :icon="Delete" 
              size="small"
              style="color: #f56c6c"
            >
              删除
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
      :title="dialogMode === 'add' ? '新增缴费计划' : '编辑缴费计划'"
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
            <el-form-item label="申请日期" prop="application_date">
              <el-date-picker
                v-model="formData.application_date"
                type="date"
                placeholder="选择申请日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="授权日期" prop="grant_date">
              <el-date-picker
                v-model="formData.grant_date"
                type="date"
                placeholder="选择授权日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="首次年费年度" prop="first_annual_fee_year">
              <el-input-number 
                v-model="formData.first_annual_fee_year" 
                :min="1" 
                :max="20"
                placeholder="请输入首次年费年度"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="最后缴费年度" prop="last_fee_year">
              <el-input-number 
                v-model="formData.last_fee_year" 
                :min="1" 
                :max="20"
                placeholder="请输入最后缴费年度"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="专利到期日" prop="expiry_date">
              <el-date-picker
                v-model="formData.expiry_date"
                type="date"
                placeholder="选择专利到期日"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="是否有效" prop="is_active">
              <el-switch v-model="formData.is_active" />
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
    <el-dialog v-model="viewDialogVisible" title="缴费计划详情" width="700px">
      <div v-if="selectedSchedule" class="schedule-detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="计划ID">{{ selectedSchedule.id }}</el-descriptions-item>
          <el-descriptions-item label="申请编号">{{ selectedSchedule.shenqingbh }}</el-descriptions-item>
          <el-descriptions-item label="专利类型">
            <el-tag :type="getPatentTypeTag(selectedSchedule.patent_type)">
              {{ getPatentTypeText(selectedSchedule.patent_type) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="申请日期">{{ selectedSchedule.application_date }}</el-descriptions-item>
          <el-descriptions-item label="授权日期">{{ selectedSchedule.grant_date }}</el-descriptions-item>
          <el-descriptions-item label="首次年费年度">{{ selectedSchedule.first_annual_fee_year || '无' }}</el-descriptions-item>
          <el-descriptions-item label="最后缴费年度">{{ selectedSchedule.last_fee_year || '无' }}</el-descriptions-item>
          <el-descriptions-item label="专利到期日">{{ selectedSchedule.expiry_date || '无' }}</el-descriptions-item>
          <el-descriptions-item label="是否有效">
            <el-tag :type="selectedSchedule.is_active ? 'success' : 'info'">
              {{ selectedSchedule.is_active ? '有效' : '无效' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ selectedSchedule.created_at }}</el-descriptions-item>
          <el-descriptions-item label="更新时间">{{ selectedSchedule.updated_at }}</el-descriptions-item>
          <el-descriptions-item label="备注" :span="2">{{ selectedSchedule.notes || '无' }}</el-descriptions-item>
        </el-descriptions>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { feeScheduleApi } from '@/services/api'
import { formatDateTime, formatDate } from '@/utils/format'
import { 
  Plus, 
  Refresh, 
  Download, 
  Search, 
  Warning,
  Calendar,
  Clock,
  Check,
  View,
  Edit,
  Delete
} from '@element-plus/icons-vue'

// 数据
const loading = ref(false)
const submitting = ref(false)
const feeSchedules = ref([])
const selectedRows = ref([])
const total = ref(0)
const searchQuery = ref('')
const filterType = ref('')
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
const selectedSchedule = ref(null)

// 表单
const formRef = ref()
const formData = reactive({
  shenqingbh: '',
  patent_type: '',
  application_date: '',
  grant_date: '',
  first_annual_fee_year: null,
  last_fee_year: null,
  expiry_date: '',
  is_active: true,
  notes: ''
})

const formRules = {
  shenqingbh: [
    { required: true, message: '请输入申请编号', trigger: 'blur' }
  ],
  patent_type: [
    { required: true, message: '请选择专利类型', trigger: 'change' }
  ],
  application_date: [
    { required: true, message: '请选择申请日期', trigger: 'change' }
  ]
}

// 获取缴费计划列表
const getFeeSchedules = async () => {
  loading.value = true
  try {
    const res = await feeScheduleApi.getFeeSchedules({
      page: pagination.page,
      pageSize: pagination.pageSize,
      search: searchQuery.value,
      filter: filterType.value
    })
    feeSchedules.value = (res.data && res.data.list) ? res.data.list : []
    total.value = (res.data && res.data.total) ? res.data.total : 0
    pagination.page = (res.data && res.data.page) ? res.data.page : 1
    pagination.pageSize = (res.data && res.data.page_size) ? res.data.page_size : 20
  } catch (e) {
    feeSchedules.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

// 获取统计信息
const getStats = async () => {
  try {
    const response = await feeScheduleApi.getFeeScheduleStats()
    stats.value = response.data || response
  } catch (error) {
    console.error('获取统计信息失败:', error)
  }
}

// 获取即将到期的计划
const getUpcomingSchedules = async () => {
  try {
    const response = await feeScheduleApi.getUpcomingFeeSchedules({
      page: 1,
      pageSize: 100,
      days: 30 // 30天内到期
    })
    const upcomingSchedules = response.data?.items || response.items || []
    
    if (upcomingSchedules.length > 0) {
      ElMessage.warning(`发现 ${upcomingSchedules.length} 个即将到期的缴费计划`)
      // 可以在这里显示即将到期计划的详细信息
    } else {
      ElMessage.success('暂无即将到期的缴费计划')
    }
  } catch (error) {
    console.error('获取即将到期计划失败:', error)
    ElMessage.error('获取即将到期计划失败')
  }
}

// 搜索缴费计划
const searchSchedules = () => {
  pagination.page = 1
  getFeeSchedules()
}

// 刷新数据
const refreshData = () => {
  getFeeSchedules()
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

// 查看缴费计划
const viewSchedule = (row) => {
  selectedSchedule.value = row
  viewDialogVisible.value = true
}

// 编辑缴费计划
const editSchedule = (row) => {
  dialogMode.value = 'edit'
  Object.assign(formData, row)
  dialogVisible.value = true
}

// 删除缴费计划
const deleteSchedule = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除申请编号 "${row.shenqingbh}" 的缴费计划吗？`,
      '删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await feeScheduleApi.deleteFeeSchedule(row.id)
    ElMessage.success('删除成功')
    refreshData()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除缴费计划失败:', error)
      ElMessage.error('删除缴费计划失败')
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
      await feeScheduleApi.createFeeSchedule(formData)
      ElMessage.success('新增缴费计划成功')
    } else {
      await feeScheduleApi.updateFeeSchedule(formData.id, formData)
      ElMessage.success('更新缴费计划成功')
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
    application_date: '',
    grant_date: '',
    first_annual_fee_year: null,
    last_fee_year: null,
    expiry_date: '',
    is_active: true,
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
  getFeeSchedules()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  getFeeSchedules()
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

// 初始化
onMounted(() => {
  getFeeSchedules()
  getStats()
})
</script>

<style scoped>
.fee-schedules {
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

.stat-icon.upcoming {
  background: linear-gradient(45deg, #f56c6c, #ff7875);
}

.stat-icon.completed {
  background: linear-gradient(45deg, #67c23a, #95d475);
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

.pagination {
  margin-top: 20px;
  text-align: right;
}

.schedule-detail {
  padding: 20px 0;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style> 