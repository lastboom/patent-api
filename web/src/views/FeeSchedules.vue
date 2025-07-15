<template>
  <ListPageTemplate
    title="缴费计划管理"
    :search-config="searchConfig"
    :table-config="tableConfig"
    :actions="actions"
    :form-config="formConfig"
    @search="handleSearch"
    @refresh="loadData"
    @add="handleAdd"
    @edit="handleEdit"
    @delete="handleDelete"
    @batch-delete="handleBatchDelete"
    @view-detail="handleViewDetail"
    @custom-action="handleCustomAction"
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
      <el-button @click="generateSchedules" :icon="Setting" size="small">
        自动生成计划
      </el-button>
      <el-button @click="exportSchedules" :icon="Download" size="small">
        导出计划
      </el-button>
    </template>
  </ListPageTemplate>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ListPageTemplate } from '@/components'
import StatCard from '@/components/base/StatCard.vue'
import { useTable } from '@/composables/useTable'
import { useCRUD } from '@/composables/useCRUD'
import { feeScheduleApi } from '@/services/api'
import { formatDate } from '@/utils/format'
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
  Refresh
} from '@element-plus/icons-vue'

const router = useRouter()

// 使用组合式函数
const { 
  tableData: schedules, 
  loading, 
  pagination, 
  searchForm: searchParams, 
  loadData, 
  onSearch: search,
  refresh: handleRefresh 
} = useTable({
  apiService: feeScheduleApi
})

const { 
  selectedRows, 
  handleAdd,
  handleEdit, 
  handleDelete, 
  handleBatchDelete: batchDelete 
} = useCRUD(feeScheduleApi, loadData)

// 统计数据
const stats = ref({})

// 统计卡片配置
const statCards = computed(() => [
  {
    title: '缴费计划总数',
    value: stats.value.totalSchedules || 0,
    icon: Calendar,
    color: 'primary'
  },
  {
    title: '已完成计划',
    value: stats.value.completedSchedules || 0,
    icon: Check,
    color: 'success'
  },
  {
    title: '待执行计划',
    value: stats.value.pendingSchedules || 0,
    icon: Clock,
    color: 'warning'
  },
  {
    title: '即将到期',
    value: stats.value.upcomingSchedules || 0,
    icon: Warning,
    color: 'danger'
  }
])

// 搜索配置
const searchConfig = {
  fields: [
    {
      key: 'application_number',
      label: '申请编号',
      type: 'text',
      placeholder: '请输入申请编号'
    },
    {
      key: 'patent_type',
      label: '专利类型',
      type: 'select',
      placeholder: '请选择专利类型',
      options: [
        { label: '发明专利', value: 'invention' },
        { label: '实用新型', value: 'utility_model' },
        { label: '外观设计', value: 'design' }
      ]
    },
    {
      key: 'fee_type',
      label: '费用类型',
      type: 'select',
      placeholder: '请选择费用类型',
      options: [
        { label: '申请费', value: 'application_fee' },
        { label: '实质审查费', value: 'examination_fee' },
        { label: '年费', value: 'annual_fee' },
        { label: '印花税', value: 'stamp_duty' },
        { label: '登记费', value: 'registration_fee' }
      ]
    },
    {
      key: 'status',
      label: '状态',
      type: 'select',
      placeholder: '请选择状态',
      options: [
        { label: '待执行', value: 'pending' },
        { label: '已完成', value: 'completed' },
        { label: '已取消', value: 'cancelled' },
        { label: '已逾期', value: 'overdue' }
      ]
    },
    {
      key: 'due_date_range',
      label: '到期日期',
      type: 'daterange',
      placeholder: ['开始日期', '结束日期']
    }
  ]
}

// 表格配置
const tableConfig = computed(() => ({
  columns: [
    { prop: 'application_number', label: '申请编号', width: 150 },
    { prop: 'patent_type', label: '专利类型', width: 120, type: 'tag', tagType: getPatentTypeTag },
    { prop: 'fee_type', label: '费用类型', width: 120, type: 'tag', tagType: getFeeTypeTag },
    { prop: 'fee_year', label: '费用年度', width: 100 },
    { prop: 'amount', label: '费用金额', width: 120, type: 'currency' },
    { prop: 'due_date', label: '到期日期', width: 120, type: 'date', formatter: formatDate },
    { prop: 'reminder_date', label: '提醒日期', width: 120, type: 'date', formatter: formatDate },
    { prop: 'status', label: '状态', width: 100, type: 'tag', tagType: getStatusTagType },
    { prop: 'remark', label: '备注', minWidth: 200, showOverflowTooltip: true }
  ],
  data: schedules.value,
  loading: loading.value,
  pagination: pagination,
  selection: true,
  actions: [
    { label: '查看', type: 'primary', icon: View, action: 'view-detail' },
    { label: '编辑', type: 'warning', icon: Edit, action: 'edit' },
    { label: '完成', type: 'success', icon: Check, action: 'complete' },
    { label: '删除', type: 'danger', icon: Delete, action: 'delete' }
  ]
}))

// 表单配置
const formConfig = {
  title: '缴费计划',
  width: '600px',
  fields: [
    {
      key: 'application_number',
      label: '申请编号',
      type: 'text',
      placeholder: '请输入申请编号',
      required: true
    },
    {
      key: 'patent_type',
      label: '专利类型',
      type: 'select',
      placeholder: '请选择专利类型',
      required: true,
      options: [
        { label: '发明专利', value: 'invention' },
        { label: '实用新型', value: 'utility_model' },
        { label: '外观设计', value: 'design' }
      ]
    },
    {
      key: 'fee_type',
      label: '费用类型',
      type: 'select',
      placeholder: '请选择费用类型',
      required: true,
      options: [
        { label: '申请费', value: 'application_fee' },
        { label: '实质审查费', value: 'examination_fee' },
        { label: '年费', value: 'annual_fee' },
        { label: '印花税', value: 'stamp_duty' },
        { label: '登记费', value: 'registration_fee' }
      ]
    },
    {
      key: 'fee_year',
      label: '费用年度',
      type: 'number',
      placeholder: '请输入费用年度',
      min: 1,
      max: 20
    },
    {
      key: 'amount',
      label: '费用金额',
      type: 'number',
      placeholder: '请输入费用金额',
      required: true,
      min: 0,
      precision: 2
    },
    {
      key: 'due_date',
      label: '到期日期',
      type: 'date',
      placeholder: '请选择到期日期',
      required: true
    },
    {
      key: 'reminder_date',
      label: '提醒日期',
      type: 'date',
      placeholder: '请选择提醒日期'
    },
    {
      key: 'status',
      label: '状态',
      type: 'select',
      placeholder: '请选择状态',
      required: true,
      options: [
        { label: '待执行', value: 'pending' },
        { label: '已完成', value: 'completed' },
        { label: '已取消', value: 'cancelled' },
        { label: '已逾期', value: 'overdue' }
      ]
    },
    {
      key: 'remark',
      label: '备注',
      type: 'textarea',
      placeholder: '请输入备注信息',
      rows: 3
    }
  ]
}

// 操作按钮配置
const actions = [
  { label: '新增计划', type: 'primary', icon: Plus, action: 'add' },
  { label: '批量删除', type: 'danger', icon: Delete, action: 'batch-delete' },
  { label: '刷新', type: 'default', icon: Refresh, action: 'refresh' }
]

// 获取专利类型标签
const getPatentTypeTag = (type) => {
  const typeMap = {
    'invention': 'primary',
    'utility_model': 'success',
    'design': 'warning'
  }
  return typeMap[type] || 'info'
}

// 获取费用类型标签
const getFeeTypeTag = (type) => {
  const typeMap = {
    'application_fee': 'primary',
    'examination_fee': 'warning',
    'annual_fee': 'success',
    'stamp_duty': 'info',
    'registration_fee': 'danger'
  }
  return typeMap[type] || 'info'
}

// 获取状态标签类型
const getStatusTagType = (status) => {
  const statusMap = {
    'pending': 'warning',
    'completed': 'success',
    'cancelled': 'info',
    'overdue': 'danger'
  }
  return statusMap[status] || 'info'
}

// 处理搜索
const handleSearch = (params) => {
  // 处理日期范围
  if (params.due_date_range && params.due_date_range.length === 2) {
    params.due_date_start = params.due_date_range[0]
    params.due_date_end = params.due_date_range[1]
    delete params.due_date_range
  }
  
  search(params)
}

// 处理批量删除
const handleBatchDelete = () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请选择要删除的记录')
    return
  }
  batchDelete(selectedRows.value)
}

// 处理查看详情
const handleViewDetail = (row) => {
  router.push({ path: '/fee-schedules/detail', query: { id: row.id } })
}

// 处理自定义操作
const handleCustomAction = (action, row) => {
  switch (action) {
    case 'complete':
      handleComplete(row)
      break
    case 'set-reminder':
      handleSetReminder(row)
      break
    default:
      break
  }
}

// 处理完成计划
const handleComplete = async (row) => {
  try {
    await feeScheduleApi.completeSchedule(row.id)
    ElMessage.success('计划已标记为完成')
    loadData()
  } catch (error) {
    ElMessage.error('操作失败')
  }
}

// 处理设置提醒
const handleSetReminder = (row) => {
  // 实现设置提醒功能
  ElMessage.info('设置提醒功能开发中...')
}

// 自动生成计划
const generateSchedules = async () => {
  try {
    await feeScheduleApi.generateSchedules()
    ElMessage.success('计划生成成功')
    loadData()
  } catch (error) {
    ElMessage.error('生成失败')
  }
}

// 导出计划
const exportSchedules = async () => {
  try {
    const response = await feeScheduleApi.exportSchedules(searchParams.value)
    // 处理导出逻辑
    ElMessage.success('导出成功')
  } catch (error) {
    ElMessage.error('导出失败')
  }
}

// 加载统计数据
const loadStats = async () => {
  try {
    const response = await feeScheduleApi.getStats()
    stats.value = response.data
  } catch (error) {
    console.error('加载统计数据失败:', error)
  }
}

// 生命周期
onMounted(() => {
  loadData()
  loadStats()
})
</script>

<style scoped>
/* 页面特定样式 */
</style> 