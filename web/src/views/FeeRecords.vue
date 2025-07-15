<template>
  <ListPageTemplate
    title="费用记录管理"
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
        :icon="List"
        :value="stats.totalRecords || 0"
        label="费用记录总数"
        type="default"
      />
      <StatCard
        :icon="Money"
        :value="stats.paidRecords || 0"
        label="已缴费记录"
        type="success"
      />
      <StatCard
        :icon="Warning"
        :value="stats.unpaidRecords || 0"
        label="未缴费记录"
        type="warning"
      />
      <StatCard
        :icon="Clock"
        :value="stats.overdueRecords || 0"
        label="逾期记录"
        type="danger"
      />
    </template>

    <!-- 自定义操作按钮 -->
    <template #extra-actions>
      <el-button @click="exportData" :icon="Download" size="small">
        导出数据
      </el-button>
      <el-button @click="importData" :icon="Upload" size="small">
        导入数据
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
import { feeRecordApi } from '@/services/api'
import { formatDate } from '@/utils/format'
import { 
  List, 
  Money, 
  Warning, 
  Clock, 
  View, 
  Edit, 
  Delete, 
  Download, 
  Upload,
  Plus,
  Refresh
} from '@element-plus/icons-vue'

const router = useRouter()

// 使用组合式函数
const { 
  tableData: feeRecords, 
  loading, 
  pagination, 
  searchForm: searchParams, 
  loadData, 
  onSearch: search,
  refresh: handleRefresh 
} = useTable({
  apiService: feeRecordApi
})

const { 
  selectedRows, 
  handleAdd,
  handleEdit, 
  handleDelete, 
  handleBatchDelete: batchDelete 
} = useCRUD(feeRecordApi, loadData)

// 统计数据
const stats = ref({})

// 统计卡片配置
const statCards = computed(() => [
  {
    title: '费用记录总数',
    value: stats.value.totalRecords || 0,
    icon: List,
    color: 'primary'
  },
  {
    title: '已缴费记录',
    value: stats.value.paidRecords || 0,
    icon: Money,
    color: 'success'
  },
  {
    title: '未缴费记录',
    value: stats.value.unpaidRecords || 0,
    icon: Warning,
    color: 'warning'
  },
  {
    title: '逾期记录',
    value: stats.value.overdueRecords || 0,
    icon: Clock,
    color: 'danger'
  }
])

// 搜索配置
const searchConfig = {
  fields: [
    {
      key: 'shenqingbh',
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
        { label: '登记费', value: 'registration_fee' },
        { label: '公告费', value: 'publication_fee' }
      ]
    },
    {
      key: 'status',
      label: '状态',
      type: 'select',
      placeholder: '请选择状态',
      options: [
        { label: '未缴费', value: 'unpaid' },
        { label: '已缴费', value: 'paid' },
        { label: '逾期', value: 'overdue' },
        { label: '部分缴费', value: 'partial' }
      ]
    },
    {
      key: 'due_date_range',
      label: '缴费期限',
      type: 'daterange',
      placeholder: ['开始日期', '结束日期']
    },
    {
      key: 'amount_range',
      label: '费用金额',
      type: 'numberrange',
      placeholder: ['最小金额', '最大金额']
    }
  ]
}

// 表格配置
const tableConfig = computed(() => ({
  columns: [
    { prop: 'shenqingbh', label: '申请编号', width: 150 },
    { prop: 'patent_type', label: '专利类型', width: 120, type: 'tag', tagType: getPatentTypeTag },
    { prop: 'fee_type', label: '费用类型', width: 120, type: 'tag', tagType: getFeeTypeTag },
    { prop: 'amount', label: '费用金额', width: 120, type: 'currency' },
    { prop: 'due_date', label: '缴费期限', width: 120, type: 'date', formatter: formatDate },
    { prop: 'payment_date', label: '缴费日期', width: 120, type: 'date', formatter: formatDate },
    { prop: 'status', label: '状态', width: 100, type: 'tag', tagType: getStatusTagType },
    { prop: 'remark', label: '备注', minWidth: 200, showOverflowTooltip: true }
  ],
  data: feeRecords.value,
  loading: loading.value,
  pagination: pagination,
  selection: true,
  actions: [
    { label: '查看', type: 'primary', icon: View, action: 'view-detail' },
    { label: '编辑', type: 'warning', icon: Edit, action: 'edit' },
    { label: '删除', type: 'danger', icon: Delete, action: 'delete' }
  ]
}))

// 表单配置
const formConfig = {
  title: '费用记录',
  width: '600px',
  fields: [
    {
      key: 'shenqingbh',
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
        { label: '登记费', value: 'registration_fee' },
        { label: '公告费', value: 'publication_fee' }
      ]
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
      label: '缴费期限',
      type: 'date',
      placeholder: '请选择缴费期限',
      required: true
    },
    {
      key: 'payment_date',
      label: '缴费日期',
      type: 'date',
      placeholder: '请选择缴费日期'
    },
    {
      key: 'status',
      label: '状态',
      type: 'select',
      placeholder: '请选择状态',
      required: true,
      options: [
        { label: '未缴费', value: 'unpaid' },
        { label: '已缴费', value: 'paid' },
        { label: '逾期', value: 'overdue' },
        { label: '部分缴费', value: 'partial' }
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
  { label: '新增记录', type: 'primary', icon: Plus, action: 'add' },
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
    'registration_fee': 'danger',
    'publication_fee': 'default'
  }
  return typeMap[type] || 'info'
}

// 获取状态标签类型
const getStatusTagType = (status) => {
  const statusMap = {
    'unpaid': 'danger',
    'paid': 'success',
    'overdue': 'warning',
    'partial': 'info'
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
  
  // 处理金额范围
  if (params.amount_range && params.amount_range.length === 2) {
    params.amount_min = params.amount_range[0]
    params.amount_max = params.amount_range[1]
    delete params.amount_range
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
  router.push({ path: '/fee-records/detail', query: { id: row.id } })
}

// 处理自定义操作
const handleCustomAction = (action, row) => {
  switch (action) {
    case 'view-payment-history':
      handleViewPaymentHistory(row)
      break
    default:
      break
  }
}

// 查看缴费历史
const handleViewPaymentHistory = (row) => {
  // 实现查看缴费历史功能
  ElMessage.info('查看缴费历史功能开发中...')
}

// 导出数据
const exportData = async () => {
  try {
    const response = await feeRecordApi.exportFeeRecords(searchParams.value)
    // 处理导出逻辑
    ElMessage.success('导出成功')
  } catch (error) {
    ElMessage.error('导出失败')
  }
}

// 导入数据
const importData = () => {
  // 实现导入数据功能
  ElMessage.info('导入数据功能开发中...')
}

// 加载统计数据
const loadStats = async () => {
  try {
    const response = await feeRecordApi.getFeeRecordStats()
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