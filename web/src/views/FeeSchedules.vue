<template>
  <ListPageTemplate
    title="缴费计划管理"
    :header-icon="Calendar"
    entity-name="缴费计划"
    :api-service="feeScheduleApi"
    :columns="visibleColumns"
    :search-filters="searchFilters"
    :actions="actions"
    :selection="true"
    @action="handleAction"
    @view-detail="handleViewDetail"
    @custom-action="handleCustomAction"
    @action-click="handleActionClick"
    @selection-change="handleSelectionChange"
  >
    <!-- 统计卡片 -->
    <template #stats>
      <StatCard
        :icon="Calendar"
        :value="stats.totalSchedules || 0"
        label="缴费计划总数"
        type="default"
      />
      <StatCard
        :icon="Check"
        :value="stats.completedSchedules || 0"
        label="已完成计划"
        type="success"
      />
      <StatCard
        :icon="Clock"
        :value="stats.pendingSchedules || 0"
        label="待执行计划"
        type="warning"
      />
      <StatCard
        :icon="Warning"
        :value="stats.upcomingSchedules || 0"
        label="即将到期"
        type="danger"
      />
    </template>

    <!-- 自定义操作按钮 -->
    <template #extra-actions>
      <el-button @click="consolidateFees" :icon="Setting" size="small" type="primary">
        专利规整
      </el-button>
      <el-button @click="generateSchedules" :icon="Setting" size="small">
        自动生成计划
      </el-button>
      <el-button @click="exportSchedules" :icon="Download" size="small">
        导出计划
      </el-button>
    </template>
  </ListPageTemplate>

  <!-- 立即缴费对话框 -->
  <el-dialog
    v-model="paymentDialogVisible"
    title="立即缴费"
    width="500px"
    :close-on-click-modal="false"
  >
    <el-form :model="paymentForm" :rules="paymentRules" ref="paymentFormRef" label-width="120px">
      <el-form-item label="申请编号" prop="shenqingbh">
        <el-input v-model="paymentForm.shenqingbh" disabled />
      </el-form-item>
      <el-form-item label="专利类型" prop="patentType">
        <el-input v-model="paymentForm.patentType" disabled />
      </el-form-item>
      <el-form-item label="缴费年度" prop="feeYear">
        <el-input v-model="paymentForm.feeYear" disabled />
      </el-form-item>
      <el-form-item label="应缴金额" prop="nextFeeAmount">
        <el-input v-model="paymentForm.nextFeeAmount" disabled>
          <template #append>元</template>
        </el-input>
      </el-form-item>
      <el-form-item label="缴费金额" prop="paymentAmount">
        <el-input-number 
          v-model="paymentForm.paymentAmount" 
          :min="0" 
          :precision="2"
          :step="100"
          style="width: 100%"
        >
          <template #append>元</template>
        </el-input-number>
      </el-form-item>
      <el-form-item label="缴费日期" prop="paymentDate">
        <el-date-picker
          v-model="paymentForm.paymentDate"
          type="date"
          placeholder="选择缴费日期"
          style="width: 100%"
          format="YYYY-MM-DD"
          value-format="YYYY-MM-DD"
        />
      </el-form-item>
    </el-form>
    <template #footer>
      <span class="dialog-footer">
        <el-button @click="paymentDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="confirmPayment" :loading="paymentLoading">
          确认缴费
        </el-button>
      </span>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ListPageTemplate } from '@/components'
import StatCard from '@/components/base/StatCard.vue'
import { feeScheduleApi } from '@/services/api'
import { formatDate, formatCurrency } from '@/utils/format'
import { 
  Calendar, 
  Check, 
  Clock, 
  Warning, 
  View, 
  Edit, 
  Delete, 
  Download, 
  Setting,
  Plus,
  Refresh,
  Money
} from '@element-plus/icons-vue'

const router = useRouter()

// 统计数据
const stats = ref({
  totalSchedules: 0,
  completedSchedules: 0,
  pendingSchedules: 0,
  upcomingSchedules: 0
})

// 选中的行
const selectedRows = ref([])

// 缴费对话框
const paymentDialogVisible = ref(false)
const paymentLoading = ref(false)
const paymentFormRef = ref()
const paymentForm = ref({
  scheduleId: 0,
  shenqingbh: '',
  patentType: '',
  feeYear: '',
  nextFeeAmount: 0,
  paymentAmount: 0,
  paymentDate: ''
})

// 缴费表单验证规则
const paymentRules = {
  paymentAmount: [
    { required: true, message: '请输入缴费金额', trigger: 'blur' },
    { type: 'number', min: 0, message: '缴费金额必须大于0', trigger: 'blur' }
  ],
  paymentDate: [
    { required: true, message: '请选择缴费日期', trigger: 'change' }
  ]
}

// 列配置
const visibleColumns = computed(() => [
  { prop: 'shenqingbh', label: '申请编号', width: 150 },
  { prop: 'patent_type', label: '专利类型', width: 120, type: 'tag', tagType: getPatentTypeTag },
  { prop: 'first_fee_due_date', label: '首年度缴费时间', width: 150, type: 'date', formatter: formatDate },
  { prop: 'last_fee_due_date', label: '最后年度缴费时间', width: 150, type: 'date', formatter: formatDate },
  { prop: 'next_fee_due_date', label: '下次缴费时间', width: 150, type: 'date', formatter: formatDate },
  { prop: 'next_fee_year', label: '下次缴费年度', width: 120 },
  { prop: 'next_fee_amount', label: '下次缴费金额', width: 120, type: 'currency' },
  { prop: 'total_fee_amount', label: '总费用金额', width: 120, type: 'currency' },
  { prop: 'paid_fee_amount', label: '已缴费金额', width: 120, type: 'currency' },
  { prop: 'payment_status', label: '缴费状态', width: 100, type: 'tag', tagType: getPaymentStatusTag },
  { prop: 'application_date', label: '申请日期', width: 120, type: 'date', formatter: formatDate },
  { prop: 'expiry_date', label: '到期日期', width: 120, type: 'date', formatter: formatDate },
  {
    label: '操作',
    type: 'actions',
    width: 250,
    fixed: 'right',
    actions: [
      { key: 'view', label: '查看', type: 'primary', size: 'small', icon: View },
      { key: 'pay', label: '立即缴费', type: 'success', size: 'small', icon: Money },
      { key: 'edit', label: '编辑', type: 'warning', size: 'small', icon: Edit },
      { key: 'delete', label: '删除', type: 'danger', size: 'small', icon: Delete }
    ]
  }
])

// 搜索筛选器配置
const searchFilters = [
  { key: 'shenqingbh', label: '申请编号', type: 'input' },
  { key: 'patent_type', label: '专利类型', type: 'select', options: [
    { label: '发明专利', value: '发明专利' },
    { label: '实用新型专利', value: '实用新型专利' },
    { label: '外观设计专利', value: '外观设计专利' }
  ]},
  { key: 'payment_status', label: '缴费状态', type: 'select', options: [
    { label: '全部', value: '' },
    { label: '待缴费', value: 'pending' },
    { label: '宽展期', value: 'grace_period' },
    { label: '恢复期', value: 'restore_period' },
    { label: '已失效', value: 'expired' }
  ]},
  { key: 'application_date', label: '申请日期', type: 'daterange' },
  { key: 'next_fee_due_date', label: '下次缴费时间', type: 'daterange' }
]

// 操作配置
const actions = [
  { key: 'refresh', label: '刷新', type: 'primary', icon: Refresh },
  { key: 'consolidate', label: '专利规整', type: 'success', icon: Setting },
  { key: 'export', label: '导出', type: 'warning', icon: Download },
  { key: 'batchDelete', label: '批量删除', type: 'danger', icon: Delete }
]

// 事件处理函数
const handleAction = (actionKey) => {
  switch (actionKey) {
    case 'refresh':
      loadStats()
      break
    case 'consolidate':
      consolidateFees()
      break
    case 'export':
      exportSchedules()
      break
    case 'batchDelete':
      handleBatchDelete()
      break
    default:
      break
  }
}

const handleViewDetail = (row) => {
  router.push({ path: '/fee-schedules/detail', query: { id: row.id } })
}

const handleActionClick = (row, action) => {
  switch (action.key) {
    case 'view':
      handleViewDetail(row)
      break
    case 'pay':
      openPaymentDialog(row)
      break
    case 'edit':
      // 编辑功能
      ElMessage.info('编辑功能开发中...')
      break
    case 'delete':
      // 删除功能
      ElMessage.info('删除功能开发中...')
      break
    default:
      break
  }
}

const handleSelectionChange = (selection) => {
  selectedRows.value = selection
}

const handleCustomAction = (action, row) => {
  // 处理自定义操作
}

const handleBatchDelete = () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请选择要删除的记录')
    return
  }
  ElMessage.info('批量删除功能开发中...')
}

// 专利规整
const consolidateFees = async () => {
  try {
    await ElMessageBox.confirm('确定要执行专利费用规整吗？这将重新计算所有专利的缴费信息。', '确认规整', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    
    await feeScheduleApi.consolidatePatentFees()
    ElMessage.success('专利费用规整成功')
    loadStats()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('规整失败：' + (error.message || '未知错误'))
    }
  }
}

// 打开缴费对话框
const openPaymentDialog = (row) => {
  paymentForm.value = {
    scheduleId: row.id,
    shenqingbh: row.shenqingbh,
    patentType: row.patent_type,
    feeYear: row.next_fee_year,
    nextFeeAmount: row.next_fee_amount,
    paymentAmount: row.next_fee_amount,
    paymentDate: new Date().toISOString().split('T')[0]
  }
  paymentDialogVisible.value = true
}

// 确认缴费
const confirmPayment = async () => {
  if (!paymentFormRef.value) return
  
  try {
    await paymentFormRef.value.validate()
    paymentLoading.value = true
    
    await feeScheduleApi.payFeeImmediately({
      schedule_id: paymentForm.value.scheduleId,
      payment_amount: paymentForm.value.paymentAmount,
      payment_date: paymentForm.value.paymentDate
    })
    
    ElMessage.success('缴费成功')
    paymentDialogVisible.value = false
    loadStats()
  } catch (error) {
    ElMessage.error('缴费失败：' + (error.message || '未知错误'))
  } finally {
    paymentLoading.value = false
  }
}

// 自动生成计划
const generateSchedules = async () => {
  try {
    await feeScheduleApi.generateSchedules()
    ElMessage.success('计划生成成功')
    loadStats()
  } catch (error) {
    ElMessage.error('生成失败')
  }
}

// 导出计划
const exportSchedules = async () => {
  try {
    const response = await feeScheduleApi.exportSchedules()
    // 处理导出逻辑
    ElMessage.success('导出成功')
  } catch (error) {
    ElMessage.error('导出失败')
  }
}

// 获取专利类型标签
const getPatentTypeTag = (type) => {
  const typeMap = {
    '发明专利': 'primary',
    '实用新型专利': 'success',
    '外观设计专利': 'warning'
  }
  return typeMap[type] || 'info'
}

// 获取缴费状态标签类型
const getPaymentStatusTag = (status) => {
  const statusMap = {
    'pending': 'warning',
    'grace_period': 'danger',
    'restore_period': 'danger',
    'expired': 'info'
  }
  return statusMap[status] || 'info'
}

// 加载统计数据
const loadStats = async () => {
  try {
    const response = await feeScheduleApi.getStats()
    stats.value = response.data || {
      totalSchedules: 0,
      completedSchedules: 0,
      pendingSchedules: 0,
      upcomingSchedules: 0
    }
  } catch (error) {
    console.error('加载统计数据失败:', error)
    // 加载统计数据失败，设置默认值
    stats.value = {
      totalSchedules: 0,
      completedSchedules: 0,
      pendingSchedules: 0,
      upcomingSchedules: 0
    }
  }
}

// 页面加载时执行
onMounted(() => {
  loadStats()
})
</script>

<style scoped>
/* 页面特定样式 */

/* 标签样式优化 */
:deep(.el-tag) {
  border-radius: 12px;
  font-weight: 500;
  font-size: 12px;
  padding: 2px 8px;
  border: none;
}

/* 专利类型标签 */
:deep(.el-tag--primary) {
  background: linear-gradient(135deg, #409eff 0%, #337ecc 100%);
  color: white;
  box-shadow: 0 2px 4px rgba(64, 158, 255, 0.3);
}

:deep(.el-tag--success) {
  background: linear-gradient(135deg, #67c23a 0%, #529b2e 100%);
  color: white;
  box-shadow: 0 2px 4px rgba(103, 194, 58, 0.3);
}

:deep(.el-tag--warning) {
  background: linear-gradient(135deg, #e6a23c 0%, #cf9236 100%);
  color: white;
  box-shadow: 0 2px 4px rgba(230, 162, 60, 0.3);
}

/* 缴费状态标签 */
:deep(.el-tag--danger) {
  background: linear-gradient(135deg, #f56c6c 0%, #dd6161 100%);
  color: white;
  box-shadow: 0 2px 4px rgba(245, 108, 108, 0.3);
}

:deep(.el-tag--info) {
  background: linear-gradient(135deg, #909399 0%, #82848a 100%);
  color: white;
  box-shadow: 0 2px 4px rgba(144, 147, 153, 0.3);
}

/* 货币金额样式 */
:deep(.currency-amount) {
  font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
  font-weight: 600;
  color: #409eff;
}

/* 表格行悬停效果 */
:deep(.el-table__row:hover) {
  background-color: #f5f7fa !important;
}

/* 操作按钮样式 */
:deep(.table-actions .el-button) {
  border-radius: 6px;
  font-weight: 500;
  transition: all 0.3s ease;
}

:deep(.table-actions .el-button:hover) {
  transform: translateY(-1px);
  box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
}
</style> 