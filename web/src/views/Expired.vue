<template>
  <div>
    <!-- 紧急提醒横幅 -->
    <div class="urgent-banner" v-if="urgentCount > 0">
      <div class="banner-content">
        <el-icon class="banner-icon"><Warning /></el-icon>
        <div class="banner-text">
          <h3>紧急提醒</h3>
          <p>有 {{ urgentCount }} 个通知书将在3天内到期，请及时处理！</p>
        </div>
      </div>
    </div>

    <ListPageTemplate
      title="即将到期通知书"
      :search-config="searchConfig"
      :table-config="tableConfig"
      :actions="actions"
      @search="handleSearch"
      @refresh="loadData"
      @batch-delete="handleBatchDelete"
      @view-detail="handleViewDetail"
      @edit="handleEdit"
      @delete="handleDelete"
      @custom-action="handleCustomAction"
    >
      <!-- 统计卡片 -->
      <template #stats>
        <StatCard
          :icon="Warning"
          :value="stats.urgent || 0"
          label="紧急到期 (≤3天)"
          type="danger"
        />
        <StatCard
          :icon="Clock"
          :value="stats.warning || 0"
          label="即将到期 (≤7天)"
          type="warning"
        />
        <StatCard
          :icon="Calendar"
          :value="stats.total || 0"
          label="总计到期"
          type="info"
        />
      </template>

      <!-- 自定义操作按钮 -->
      <template #extra-actions>
        <el-button @click="markAsProcessed" :icon="Check" type="success" size="small">
          批量标记已处理
        </el-button>
        <el-button @click="exportExpired" :icon="Download" size="small">
          导出到期数据
        </el-button>
      </template>
    </ListPageTemplate>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ListPageTemplate } from '@/components'
import StatCard from '@/components/base/StatCard.vue'
import { useTable } from '@/composables/useTable'
import { useCRUD } from '@/composables/useCRUD'
import { noticeApi } from '@/services/api'
import { formatDate } from '@/utils/format'
import { 
  Warning, 
  Clock, 
  Calendar, 
  Check, 
  View, 
  Edit, 
  Delete, 
  Download,
  Plus,
  Refresh
} from '@element-plus/icons-vue'

const router = useRouter()

// 使用组合式函数
const { 
  tableData: notices, 
  loading, 
  pagination, 
  searchForm: searchParams, 
  loadData, 
  onSearch: search,
  refresh: handleRefresh 
} = useTable({
  apiService: noticeApi
})

const { 
  selectedRows, 
  handleEdit, 
  handleDelete, 
  handleBatchDelete: batchDelete 
} = useCRUD(noticeApi, loadData)

// 统计数据
const stats = ref({})
const urgentCount = computed(() => stats.value.urgent || 0)

// 统计卡片配置
const statCards = computed(() => [
  {
    title: '紧急到期 (≤3天)',
    value: stats.value.urgent || 0,
    icon: Warning,
    color: 'danger'
  },
  {
    title: '即将到期 (≤7天)',
    value: stats.value.warning || 0,
    icon: Clock,
    color: 'warning'
  },
  {
    title: '总计到期',
    value: stats.value.total || 0,
    icon: Calendar,
    color: 'info'
  }
])

// 搜索配置
const searchConfig = {
  fields: [
    {
      key: 'notice_number',
      label: '通知书编号',
      type: 'text',
      placeholder: '请输入通知书编号'
    },
    {
      key: 'application_number',
      label: '申请编号',
      type: 'text',
      placeholder: '请输入申请编号'
    },
    {
      key: 'notice_type',
      label: '通知书类型',
      type: 'select',
      placeholder: '请选择通知书类型',
      options: [
        { label: '第一次审查意见通知书', value: '第一次审查意见通知书' },
        { label: '第二次审查意见通知书', value: '第二次审查意见通知书' },
        { label: '补正通知书', value: '补正通知书' },
        { label: '缴费通知书', value: '缴费通知书' },
        { label: '年费缴费通知书', value: '年费缴费通知书' }
      ]
    },
    {
      key: 'urgency_level',
      label: '紧急程度',
      type: 'select',
      placeholder: '请选择紧急程度',
      options: [
        { label: '紧急 (≤3天)', value: 'urgent' },
        { label: '警告 (≤7天)', value: 'warning' },
        { label: '普通 (≤30天)', value: 'normal' }
      ]
    },
    {
      key: 'status',
      label: '处理状态',
      type: 'select',
      placeholder: '请选择处理状态',
      options: [
        { label: '未处理', value: 'unprocessed' },
        { label: '处理中', value: 'processing' },
        { label: '已处理', value: 'processed' }
      ]
    },
    {
      key: 'reply_date_range',
      label: '答复期限',
      type: 'daterange',
      placeholder: ['开始日期', '结束日期']
    }
  ]
}

// 表格配置
const tableConfig = computed(() => ({
  columns: [
    { prop: 'notice_number', label: '通知书编号', width: 150 },
    { prop: 'application_number', label: '申请编号', width: 150 },
    { prop: 'notice_type', label: '通知书类型', minWidth: 180, showOverflowTooltip: true },
    { prop: 'invention_title', label: '发明名称', minWidth: 200, showOverflowTooltip: true },
    { prop: 'issue_date', label: '发文日期', width: 120, type: 'date', formatter: formatDate },
    { prop: 'reply_date', label: '答复期限', width: 120, type: 'date', formatter: formatDate },
    { prop: 'remaining_days', label: '剩余天数', width: 100, type: 'tag', tagType: getRemainingDaysTag },
    { prop: 'urgency_level', label: '紧急程度', width: 100, type: 'tag', tagType: getUrgencyLevelTag },
    { prop: 'status', label: '处理状态', width: 100, type: 'tag', tagType: getStatusTagType }
  ],
  data: notices.value,
  loading: loading.value,
  pagination: pagination,
  selection: true,
  actions: [
    { label: '查看', type: 'primary', icon: View, action: 'view-detail' },
    { label: '标记已处理', type: 'success', icon: Check, action: 'mark-processed' },
    { label: '编辑', type: 'warning', icon: Edit, action: 'edit' },
    { label: '删除', type: 'danger', icon: Delete, action: 'delete' }
  ]
}))

// 操作按钮配置
const actions = [
  { label: '批量删除', type: 'danger', icon: Delete, action: 'batch-delete' },
  { label: '刷新', type: 'primary', icon: Refresh, action: 'refresh' }
]

// 获取剩余天数标签类型
const getRemainingDaysTag = (days) => {
  if (days <= 0) return 'danger'
  if (days <= 3) return 'danger'
  if (days <= 7) return 'warning'
  return 'success'
}

// 获取紧急程度标签类型
const getUrgencyLevelTag = (level) => {
  const levelMap = {
    'urgent': 'danger',
    'warning': 'warning',
    'normal': 'success'
  }
  return levelMap[level] || 'info'
}

// 获取状态标签类型
const getStatusTagType = (status) => {
  const statusMap = {
    'unprocessed': 'danger',
    'processing': 'warning',
    'processed': 'success'
  }
  return statusMap[status] || 'info'
}

// 处理搜索
const handleSearch = (params) => {
  // 处理日期范围
  if (params.reply_date_range && params.reply_date_range.length === 2) {
    params.reply_date_start = params.reply_date_range[0]
    params.reply_date_end = params.reply_date_range[1]
    delete params.reply_date_range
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
  router.push({ path: '/notices/detail', query: { id: row.id } })
}

// 处理自定义操作
const handleCustomAction = (action, row) => {
  switch (action) {
    case 'mark-processed':
      handleMarkProcessed(row)
      break
    case 'set-reminder':
      handleSetReminder(row)
      break
    default:
      break
  }
}

// 处理标记已处理
const handleMarkProcessed = async (row) => {
  try {
    await noticeApi.markAsProcessed(row.id)
    ElMessage.success('已标记为已处理')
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

// 批量标记已处理
const markAsProcessed = async () => {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请选择要标记的记录')
    return
  }
  
  try {
    const ids = selectedRows.value.map(row => row.id)
    await noticeApi.batchMarkAsProcessed(ids)
    ElMessage.success('批量标记成功')
    loadData()
  } catch (error) {
    ElMessage.error('操作失败')
  }
}

// 导出到期数据
const exportExpired = async () => {
  try {
    const response = await noticeApi.exportExpiredNotices(searchParams.value)
    // 处理导出逻辑
    ElMessage.success('导出成功')
  } catch (error) {
    ElMessage.error('导出失败')
  }
}

// 加载统计数据
const loadStats = async () => {
  try {
    const response = await noticeApi.getExpiredStats()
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
.urgent-banner {
  background: linear-gradient(135deg, #ff6b6b 0%, #ee5a24 100%);
  color: white;
  padding: 20px;
  border-radius: 12px;
  margin-bottom: 24px;
  box-shadow: 0 4px 20px rgba(255, 107, 107, 0.3);
}

.banner-content {
  display: flex;
  align-items: center;
  gap: 16px;
}

.banner-icon {
  font-size: 32px;
  animation: pulse 2s infinite;
}

@keyframes pulse {
  0% { transform: scale(1); }
  50% { transform: scale(1.1); }
  100% { transform: scale(1); }
}

.banner-text h3 {
  margin: 0 0 8px 0;
  font-size: 20px;
  font-weight: 600;
}

.banner-text p {
  margin: 0;
  font-size: 16px;
  opacity: 0.9;
}
</style> 