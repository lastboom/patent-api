<template>
  <div class="macos-page">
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

    <!-- 统计卡片 -->
    <el-row :gutter="24" style="margin-bottom: 24px;">
      <el-col :xs="24" :sm="8">
        <div class="macos-stat-card urgent">
          <div class="macos-stat-icon">
            <el-icon><Warning /></el-icon>
          </div>
          <div class="macos-stat-number">{{ urgentCount }}</div>
          <div class="macos-stat-label">紧急到期 (≤3天)</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="8">
        <div class="macos-stat-card warning">
          <div class="macos-stat-icon">
            <el-icon><Clock /></el-icon>
          </div>
          <div class="macos-stat-number">{{ warningCount }}</div>
          <div class="macos-stat-label">即将到期 (≤7天)</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="8">
        <div class="macos-stat-card info">
          <div class="macos-stat-icon">
            <el-icon><Calendar /></el-icon>
          </div>
          <div class="macos-stat-number">{{ totalCount }}</div>
          <div class="macos-stat-label">总计到期</div>
        </div>
      </el-col>
    </el-row>

    <!-- 筛选区域 -->
    <div class="macos-card" style="margin-bottom: 24px;">
      <div class="macos-card-header">
        <el-icon><Filter /></el-icon>
        筛选条件
      </div>
      <div class="macos-card-body">
        <el-form :model="filterForm" inline class="macos-form">
          <el-form-item label="到期时间">
            <el-select v-model="filterForm.daysRange" placeholder="选择时间范围">
              <el-option label="3天内" value="3" />
              <el-option label="7天内" value="7" />
              <el-option label="15天内" value="15" />
              <el-option label="30天内" value="30" />
              <el-option label="全部" value="all" />
            </el-select>
          </el-form-item>
          <el-form-item label="通知书类型">
            <el-select v-model="filterForm.type" placeholder="选择类型" clearable>
              <el-option label="审查意见通知书" value="审查意见通知书" />
              <el-option label="缴费通知书" value="缴费通知书" />
              <el-option label="补正通知书" value="补正通知书" />
              <el-option label="其他" value="其他" />
            </el-select>
          </el-form-item>
          <el-form-item>
            <div class="macos-actions">
              <el-button type="primary" @click="applyFilter">
                <el-icon><Search /></el-icon>
                筛选
              </el-button>
              <el-button @click="resetFilter">
                <el-icon><Refresh /></el-icon>
                重置
              </el-button>
            </div>
          </el-form-item>
        </el-form>
      </div>
    </div>

    <!-- 到期通知书列表 -->
    <div class="macos-card">
      <div class="macos-card-header">
        <el-icon><Document /></el-icon>
        即将到期的通知书
        <div style="margin-left: auto;">
          <el-button type="primary" @click="refreshData" size="small">
            <el-icon><Refresh /></el-icon>
            刷新
          </el-button>
        </div>
      </div>
      <div class="macos-card-body">
        <div class="macos-table">
          <el-table :data="filteredNotices" style="width: 100%" v-loading="loading">
            <el-table-column prop="tongzhisbh" label="通知书编号" width="150" />
            <el-table-column prop="tongzhismc" label="通知书类型" width="180">
              <template #default="scope">
                <span class="macos-tag info">{{ scope.row.tongzhismc }}</span>
              </template>
            </el-table-column>
            <el-table-column prop="famingmc" label="发明名称" min-width="200" show-overflow-tooltip />
            <el-table-column prop="shenqingbh" label="申请编号" width="150" />
            <el-table-column prop="fawenrq" label="发文日期" width="120">
              <template #default="scope">
                {{ formatDate(scope.row.fawenrq) }}
              </template>
            </el-table-column>
            <el-table-column prop="dafurq" label="答复期限" width="120">
              <template #default="scope">
                {{ formatDate(scope.row.dafurq) }}
              </template>
            </el-table-column>
            <el-table-column prop="daysLeft" label="剩余天数" width="100">
              <template #default="scope">
                <span :class="getDaysLeftClass(scope.row.daysLeft)">
                  {{ scope.row.daysLeft }}天
                </span>
              </template>
            </el-table-column>
            <el-table-column label="紧急程度" width="100">
              <template #default="scope">
                <div class="urgency-indicator">
                  <el-icon :class="getUrgencyClass(scope.row.daysLeft)">
                    <Warning v-if="scope.row.daysLeft <= 3" />
                    <Clock v-else-if="scope.row.daysLeft <= 7" />
                    <Calendar v-else />
                  </el-icon>
                </div>
              </template>
            </el-table-column>
            <el-table-column label="操作" width="200" fixed="right">
              <template #default="scope">
                <div class="table-actions">
                  <el-button type="primary" size="small" @click="viewDetail(scope.row)">
                    查看详情
                  </el-button>
                  <el-button type="warning" size="small" @click="markAsHandled(scope.row)">
                    标记处理
                  </el-button>
                  <el-button type="success" size="small" @click="setReminder(scope.row)">
                    设置提醒
                  </el-button>
                </div>
              </template>
            </el-table-column>
          </el-table>
        </div>
        
        <div v-if="filteredNotices.length === 0 && !loading" class="macos-loading">
          <el-icon><Document /></el-icon>
          <span>暂无即将到期的通知书</span>
        </div>
        
        <!-- 分页 -->
        <div class="macos-pagination">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50]"
            :total="totalCount"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { noticeApi } from '@/services/api'
import { 
  Warning, 
  Clock, 
  Calendar, 
  Filter, 
  Search, 
  Refresh, 
  Document 
} from '@element-plus/icons-vue'

const router = useRouter()
const loading = ref(false)
const expiredNotices = ref([])
const currentPage = ref(1)
const pageSize = ref(20)

// 筛选表单
const filterForm = ref({
  daysRange: '30',
  type: ''
})

// 统计数据
const urgentCount = computed(() => {
  return expiredNotices.value.filter(item => item.daysLeft <= 3).length
})

const warningCount = computed(() => {
  return expiredNotices.value.filter(item => item.daysLeft <= 7).length
})

const totalCount = computed(() => {
  return expiredNotices.value.length
})

// 筛选后的数据
const filteredNotices = computed(() => {
  let filtered = [...expiredNotices.value]
  
  // 按天数范围筛选
  if (filterForm.value.daysRange !== 'all') {
    const days = parseInt(filterForm.value.daysRange)
    filtered = filtered.filter(item => item.daysLeft <= days)
  }
  
  // 按类型筛选
  if (filterForm.value.type) {
    filtered = filtered.filter(item => item.tongzhismc === filterForm.value.type)
  }
  
  // 按剩余天数排序（紧急的在前）
  filtered.sort((a, b) => a.daysLeft - b.daysLeft)
  
  return filtered
})

// 获取到期通知书数据
const getExpiredNotices = async () => {
  loading.value = true
  try {
    const response = await noticeApi.getExpiredNotices()
    expiredNotices.value = response.data || response.items || []
    
    // 模拟数据
    if (expiredNotices.value.length === 0) {
      expiredNotices.value = [
        {
          id: 1,
          tongzhisbh: 'TZ202401001',
          tongzhismc: '审查意见通知书',
          famingmc: '一种新型智能传感器及其制造方法',
          shenqingbh: 'CN202410001234.5',
          fawenrq: '2024-06-01',
          dafurq: '2024-07-16',
          daysLeft: 2
        },
        {
          id: 2,
          tongzhisbh: 'TZ202401002',
          tongzhismc: '缴费通知书',
          famingmc: '基于人工智能的图像识别系统',
          shenqingbh: 'CN202410001235.6',
          fawenrq: '2024-06-05',
          dafurq: '2024-07-18',
          daysLeft: 5
        },
        {
          id: 3,
          tongzhisbh: 'TZ202401003',
          tongzhismc: '补正通知书',
          famingmc: '环保型新材料的制备工艺',
          shenqingbh: 'CN202410001236.7',
          fawenrq: '2024-06-10',
          dafurq: '2024-07-20',
          daysLeft: 7
        }
      ]
    }
  } catch (error) {
    console.error('获取即将到期通知书失败:', error)
    ElMessage.error('获取数据失败')
  } finally {
    loading.value = false
  }
}

// 格式化日期
const formatDate = (dateString) => {
  if (!dateString) return '-'
  const date = new Date(dateString)
  return date.toLocaleDateString('zh-CN')
}

// 获取剩余天数样式类
const getDaysLeftClass = (days) => {
  if (days <= 3) return 'macos-tag danger'
  if (days <= 7) return 'macos-tag warning'
  return 'macos-tag info'
}

// 获取紧急程度样式类
const getUrgencyClass = (days) => {
  if (days <= 3) return 'urgency-critical'
  if (days <= 7) return 'urgency-warning'
  return 'urgency-normal'
}

// 查看详情
const viewDetail = (row) => {
  router.push(`/notice/${row.id}`)
}

// 标记为已处理
const markAsHandled = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要标记通知书 ${row.tongzhisbh} 为已处理吗？`,
      '确认操作',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning',
      }
    )
    
    ElMessage.success('已标记为处理')
    // 从列表中移除
    expiredNotices.value = expiredNotices.value.filter(item => item.id !== row.id)
  } catch (error) {
    // 用户取消
  }
}

// 设置提醒
const setReminder = (row) => {
  ElMessage.info('提醒设置功能开发中...')
}

// 应用筛选
const applyFilter = () => {
  currentPage.value = 1
  ElMessage.success('筛选条件已应用')
}

// 重置筛选
const resetFilter = () => {
  filterForm.value = {
    daysRange: '30',
    type: ''
  }
  currentPage.value = 1
  ElMessage.success('筛选条件已重置')
}

// 刷新数据
const refreshData = () => {
  getExpiredNotices()
}

// 分页处理
const handleSizeChange = (val) => {
  pageSize.value = val
  currentPage.value = 1
}

const handleCurrentChange = (val) => {
  currentPage.value = val
}

onMounted(() => {
  getExpiredNotices()
})
</script>

<style scoped>
/* macOS风格样式 */
.macos-page {
  padding: 20px;
  background: #f5f7fa;
  min-height: 100vh;
}

.macos-stat-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 24px;
  text-align: center;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
  position: relative;
  overflow: hidden;
}

.macos-stat-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.1) 0%, rgba(255, 255, 255, 0.05) 100%);
  opacity: 0;
  transition: opacity 0.3s ease;
}

.macos-stat-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 12px 48px rgba(0, 0, 0, 0.15);
  background: rgba(255, 255, 255, 0.98);
}

.macos-stat-card:hover::before {
  opacity: 1;
}

.macos-stat-icon {
  width: 64px;
  height: 64px;
  border-radius: 18px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28px;
  color: #ffffff;
  margin-bottom: 16px;
  box-shadow: 0 4px 16px rgba(102, 126, 234, 0.3);
  position: relative;
  z-index: 1;
}

.macos-stat-card.urgent .macos-stat-icon {
  background: linear-gradient(135deg, #ff6b6b 0%, #ee5a52 100%);
  box-shadow: 0 4px 16px rgba(255, 107, 107, 0.3);
}

.macos-stat-card.warning .macos-stat-icon {
  background: linear-gradient(135deg, #feca57 0%, #ff9f43 100%);
  box-shadow: 0 4px 16px rgba(254, 202, 87, 0.3);
}

.macos-stat-card.info .macos-stat-icon {
  background: linear-gradient(135deg, #3742fa 0%, #2f3542 100%);
  box-shadow: 0 4px 16px rgba(55, 66, 250, 0.3);
}

.macos-stat-number {
  font-size: 32px;
  font-weight: 700;
  color: #2c3e50;
  margin-bottom: 8px;
  position: relative;
  z-index: 1;
}

.macos-stat-label {
  font-size: 14px;
  color: #7f8c8d;
  font-weight: 500;
  position: relative;
  z-index: 1;
}

.macos-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  overflow: hidden;
  display: flex;
  flex-direction: column;
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
}

.macos-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 12px 48px rgba(0, 0, 0, 0.15);
}

.macos-card-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 20px 24px;
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.8) 0%, rgba(248, 249, 250, 0.8) 100%);
  font-weight: 600;
  color: #2c3e50;
  font-size: 16px;
}

.macos-card-header .el-icon {
  color: #667eea;
  font-size: 20px;
}

.macos-card-body {
  padding: 24px;
  flex-grow: 1;
  background: rgba(255, 255, 255, 0.6);
}

/* 紧急横幅样式 */
.urgent-banner {
  background: linear-gradient(135deg, #ff6b6b 0%, #ee5a52 100%);
  border-radius: 16px;
  padding: 20px;
  margin-bottom: 24px;
  color: white;
  box-shadow: 0 8px 32px rgba(255, 107, 107, 0.3);
}

.banner-content {
  display: flex;
  align-items: center;
  gap: 16px;
}

.banner-icon {
  font-size: 32px;
  color: white;
}

.banner-text h3 {
  margin: 0 0 8px 0;
  font-size: 18px;
  font-weight: 600;
}

.banner-text p {
  margin: 0;
  font-size: 14px;
  opacity: 0.9;
}

/* 统一Element Plus组件的macOS风格 */
.el-input__wrapper {
  background: rgba(255, 255, 255, 0.9);
  backdrop-filter: blur(10px);
  border: 1px solid rgba(0, 0, 0, 0.1);
  border-radius: 12px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
}

.el-input__wrapper:hover {
  border-color: rgba(102, 126, 234, 0.3);
  box-shadow: 0 4px 12px rgba(102, 126, 234, 0.1);
}

.el-input__wrapper.is-focus {
  border-color: #667eea;
  box-shadow: 0 0 0 3px rgba(102, 126, 234, 0.1);
}

.el-select .el-input__wrapper {
  background: rgba(255, 255, 255, 0.9);
  backdrop-filter: blur(10px);
  border-radius: 12px;
}

.el-button {
  border-radius: 12px;
  font-weight: 500;
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
  backdrop-filter: blur(10px);
  position: relative;
  overflow: hidden;
}

.el-button::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.2) 0%, rgba(255, 255, 255, 0.1) 100%);
  opacity: 0;
  transition: opacity 0.3s ease;
}

.el-button:hover::before {
  opacity: 1;
}

.el-button--primary {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border: none;
  color: white;
  box-shadow: 0 4px 16px rgba(102, 126, 234, 0.3);
}

.el-button--primary:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 24px rgba(102, 126, 234, 0.4);
}

.el-button--default {
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid rgba(0, 0, 0, 0.1);
  color: #2c3e50;
  backdrop-filter: blur(10px);
}

.el-button--default:hover {
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.el-table {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 12px;
  overflow: hidden;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.05);
}

.el-table__header {
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.9) 0%, rgba(248, 249, 250, 0.9) 100%);
}

.el-table th {
  background: transparent;
  color: #2c3e50;
  font-weight: 600;
  border-bottom: 1px solid rgba(0, 0, 0, 0.05);
}

.el-table td {
  border-bottom: 1px solid rgba(0, 0, 0, 0.03);
}

.el-table__row:hover {
  background: rgba(102, 126, 234, 0.05);
}

.el-pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 8px;
  margin-top: 24px;
}

.el-pagination .el-pager li {
  background: rgba(255, 255, 255, 0.9);
  border: 1px solid rgba(0, 0, 0, 0.1);
  border-radius: 8px;
  backdrop-filter: blur(10px);
  transition: all 0.3s ease;
}

.el-pagination .el-pager li:hover {
  transform: translateY(-1px);
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.el-pagination .el-pager li.is-active {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  border: none;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .banner-content {
    flex-direction: column;
    text-align: center;
  }
  
  .table-actions {
    flex-direction: column;
    gap: 4px;
  }
  
  .table-actions .el-button {
    width: 100%;
  }
}
</style> 