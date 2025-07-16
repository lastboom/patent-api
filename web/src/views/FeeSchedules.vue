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

// 统计数据
const stats = ref({
  totalSchedules: 0,
  completedSchedules: 0,
  pendingSchedules: 0,
  upcomingSchedules: 0
})

// 选中的行
const selectedRows = ref([])

// 列配置
const visibleColumns = computed(() => [
  { prop: 'shenqingbh', label: '申请编号', width: 150 },
  { prop: 'patent_type', label: '专利类型', width: 120, type: 'tag', tagType: getPatentTypeTag },
  { prop: 'first_annual_fee_year', label: '首年度', width: 100 },
  { prop: 'last_fee_year', label: '最后年度', width: 100 },
  { prop: 'application_date', label: '申请日期', width: 120, type: 'date', formatter: formatDate },
  { prop: 'grant_date', label: '授权日期', width: 120, type: 'date', formatter: formatDate },
  { prop: 'expiry_date', label: '到期日期', width: 120, type: 'date', formatter: formatDate },
  { prop: 'is_active', label: '状态', width: 100, type: 'tag', tagType: getStatusTagType },
  { prop: 'created_at', label: '创建时间', width: 150, type: 'date', formatter: formatDate },
  {
    label: '操作',
    type: 'actions',
    width: 200,
    fixed: 'right',
    actions: [
      { key: 'view', label: '查看', type: 'primary', size: 'small', icon: View },
      { key: 'edit', label: '编辑', type: 'warning', size: 'small', icon: Edit },
      { key: 'delete', label: '删除', type: 'danger', size: 'small', icon: Delete }
    ]
  }
])

// 搜索筛选器配置
const searchFilters = [
  { key: 'shenqingbh', label: '申请编号', type: 'input' },
  { key: 'patent_type', label: '专利类型', type: 'select', options: [
    { label: '发明专利', value: 'invention' },
    { label: '实用新型', value: 'utility_model' },
    { label: '外观设计', value: 'design' }
  ]},
  { key: 'is_active', label: '状态', type: 'select', options: [
    { label: '全部', value: '' },
    { label: '有效', value: 'true' },
    { label: '无效', value: 'false' }
  ]},
  { key: 'application_date', label: '申请日期', type: 'daterange' },
  { key: 'expiry_date', label: '到期日期', type: 'daterange' }
]

// 操作配置
const actions = [
  { key: 'refresh', label: '刷新', type: 'primary', icon: Refresh },
  { key: 'export', label: '导出', type: 'success', icon: Download },
  { key: 'batchDelete', label: '批量删除', type: 'danger', icon: Delete }
]

// 事件处理函数
const handleAction = (actionKey) => {
  switch (actionKey) {
    case 'refresh':
      loadStats()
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

// 获取专利类型标签
const getPatentTypeTag = (type) => {
  const typeMap = {
    'invention': 'primary',
    'utility_model': 'success',
    'design': 'warning'
  }
  return typeMap[type] || 'info'
}

// 获取状态标签类型
const getStatusTagType = (value) => {
  return value ? 'success' : 'danger'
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

// 生命周期
onMounted(() => {
  loadStats()
})
</script>

<style scoped>
/* 页面特定样式 */
</style> 