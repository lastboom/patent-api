<template>
  <div class="macos-page">
    <!-- 欢迎横幅 -->
    <div class="macos-card welcome-banner" style="margin-bottom: 24px;">
      <div class="macos-card-header">
        <el-icon><User /></el-icon>
        欢迎回来，{{ currentUser?.real_name || currentUser?.username || '用户' }}！
      </div>
      <div class="macos-card-body">
        <p style="color: #6c757d; font-size: 16px; margin: 0;">今天是 {{ currentDate }}，让我们开始高效的专利管理工作</p>
      </div>
    </div>

    <!-- 统计卡片 -->
    <el-row :gutter="24" style="margin-bottom: 24px;">
      <el-col :xs="24" :sm="12" :md="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Document /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.totalNotices || 0) }}</div>
          <div class="macos-stat-label">总通知书数</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Paperclip /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.totalAttachments || 0) }}</div>
          <div class="macos-stat-label">总附件数</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Warning /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.expiredCount || 0) }}</div>
          <div class="macos-stat-label">即将到期</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Check /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.processedCount || 0) }}</div>
          <div class="macos-stat-label">已处理</div>
        </div>
      </el-col>
    </el-row>

    <!-- 功能区域 -->
    <el-row :gutter="24">
      <el-col :xs="24" :lg="16">
        <!-- 快速操作 -->
        <div class="macos-card" style="margin-bottom: 24px;">
          <div class="macos-card-header">
            <el-icon><Lightning /></el-icon>
            快速操作
          </div>
          <div class="macos-card-body">
            <div class="macos-actions">
              <el-button type="primary" @click="goToUpload">
                <el-icon><Upload /></el-icon>
                上传文件
              </el-button>
              <el-button type="success" @click="goToNotices">
                <el-icon><Document /></el-icon>
                查看通知书
              </el-button>
              <el-button type="warning" @click="goToExpired">
                <el-icon><Warning /></el-icon>
                即将到期
              </el-button>
              <el-button type="info" @click="goToStats">
                <el-icon><PieChart /></el-icon>
                统计分析
              </el-button>
            </div>
          </div>
        </div>

        <!-- 最新通知书 -->
        <div class="macos-card">
          <div class="macos-card-header">
            <el-icon><Document /></el-icon>
            最新通知书
          </div>
          <div class="macos-card-body">
            <div v-if="loading" class="macos-loading">
              <el-icon class="is-loading"><Loading /></el-icon>
              <span>加载中...</span>
            </div>
            <div v-else-if="recentNotices.length === 0" class="macos-loading">
              <el-icon><Document /></el-icon>
              <span>暂无通知书数据</span>
            </div>
            <div v-else class="macos-table">
              <el-table :data="recentNotices" style="width: 100%">
                <el-table-column prop="tongzhisid" label="通知书ID" width="150" />
                <el-table-column prop="shenqingbh" label="申请号" width="150" />
                <el-table-column prop="faminmingcheng" label="发明名称" show-overflow-tooltip />
                <el-table-column prop="tongzhislx" label="通知书类型" width="120">
                  <template #default="scope">
                    <span class="macos-tag info">{{ scope.row.tongzhislx }}</span>
                  </template>
                </el-table-column>
                <el-table-column prop="created_at" label="创建时间" width="180">
                  <template #default="scope">
                    {{ formatDate(scope.row.created_at) }}
                  </template>
                </el-table-column>
                <el-table-column label="操作" width="100">
                  <template #default="scope">
                    <el-button type="primary" size="small" @click="viewNotice(scope.row)">
                      查看
                    </el-button>
                  </template>
                </el-table-column>
              </el-table>
            </div>
          </div>
        </div>
      </el-col>

      <el-col :xs="24" :lg="8">
        <!-- 系统状态 -->
        <div class="macos-card" style="margin-bottom: 24px;">
          <div class="macos-card-header">
            <el-icon><Monitor /></el-icon>
            系统状态
          </div>
          <div class="macos-card-body">
            <div class="system-status">
              <div class="status-item">
                <span class="status-label">API服务</span>
                <span class="status-value success">
                  <el-icon><Check /></el-icon>
                  正常
                </span>
              </div>
              <div class="status-item">
                <span class="status-label">数据库</span>
                <span class="status-value success">
                  <el-icon><Check /></el-icon>
                  正常
                </span>
              </div>
              <div class="status-item">
                <span class="status-label">存储空间</span>
                <span class="status-value warning">
                  <el-icon><Warning /></el-icon>
                  75%
                </span>
              </div>
            </div>
          </div>
        </div>

        <!-- 今日统计 -->
        <div class="macos-card">
          <div class="macos-card-header">
            <el-icon><Calendar /></el-icon>
            今日统计
          </div>
          <div class="macos-card-body">
            <div class="today-stats">
              <div class="stat-item">
                <span class="stat-label">新增通知书</span>
                <span class="stat-value">{{ stats.todayCount || 0 }}</span>
              </div>
              <div class="stat-item">
                <span class="stat-label">处理数量</span>
                <span class="stat-value">{{ stats.processedToday || 0 }}</span>
              </div>
              <div class="stat-item">
                <span class="stat-label">到期提醒</span>
                <span class="stat-value warning">{{ stats.expiredCount || 0 }}</span>
              </div>
            </div>
          </div>
        </div>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { noticeApi, healthApi } from '@/services/api'
import { 
  Document, 
  Paperclip, 
  Warning, 
  Check, 
  Upload, 
  Lock, 
  More,
  View,
  Lightning,
  Monitor,
  Clock,
  ArrowRight,
  TrendCharts,
  Bottom,
  PieChart,
  User,
  Loading,
  Calendar
} from '@element-plus/icons-vue'

const router = useRouter()

// 数据
const stats = ref({})
const recentNotices = ref([])
const lastSyncTime = ref('')
const currentUser = ref(null)
const loading = ref(true)

// 计算属性
const currentDate = computed(() => {
  return new Date().toLocaleDateString('zh-CN', {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
    weekday: 'long'
  })
})

// 格式化数字
const formatNumber = (num) => {
  if (num >= 10000) {
    return (num / 10000).toFixed(1) + 'w'
  } else if (num >= 1000) {
    return (num / 1000).toFixed(1) + 'k'
  }
  return num.toString()
}

// 格式化日期
const formatDate = (dateStr) => {
  if (!dateStr) return '-'
  return new Date(dateStr).toLocaleDateString('zh-CN')
}

// 获取通知书类型
const getNoticeType = (name) => {
  if (name.includes('授权')) return 'success'
  if (name.includes('驳回')) return 'danger'
  if (name.includes('审查')) return 'warning'
  return 'info'
}

// 获取通知书类型文本
const getNoticeTypeText = (name) => {
  if (name.includes('授权')) return '授权'
  if (name.includes('驳回')) return '驳回'
  if (name.includes('审查')) return '审查'
  return '其他'
}

// 获取统计数据
const getStats = async () => {
  try {
    const response = await noticeApi.getStats()
    stats.value = response.data || response
  } catch (error) {
    console.error('获取统计数据失败:', error)
  }
}

// 获取最近通知书
const getRecentNotices = async () => {
  try {
    const response = await noticeApi.getNotices({ page: 1, size: 5 })
    recentNotices.value = response.data?.notices || response.notices || []
  } catch (error) {
    console.error('获取最近通知书失败:', error)
  }
}

// 查看详情
const viewDetail = (row) => {
  router.push(`/notice/${row.id}`)
}

// 检查系统状态
const checkSystemStatus = async () => {
  try {
    await healthApi.check()
    lastSyncTime.value = new Date().toLocaleTimeString('zh-CN')
  } catch (error) {
    console.error('检查系统状态失败:', error)
  }
}

// 获取用户信息
const getUserInfo = () => {
  const userStr = localStorage.getItem('user')
  if (userStr) {
    try {
      currentUser.value = JSON.parse(userStr)
    } catch (error) {
      console.error('解析用户信息失败:', error)
    }
  }
}

const goToUpload = () => {
  router.push('/upload')
}

const goToNotices = () => {
  router.push('/notices')
}

const goToExpired = () => {
  router.push('/expired')
}

const goToStats = () => {
  router.push('/stats')
}

const viewNotice = (row) => {
  router.push(`/notice/${row.id}`)
}

onMounted(async () => {
  getUserInfo()
  await Promise.all([
    getStats(),
    getRecentNotices(),
    // checkSystemStatus()
  ])
  loading.value = false
})
</script>

<style scoped>
.macos-page {
  padding: 24px;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
  min-height: calc(100vh - 120px);
}

.macos-card {
  background: #ffffff;
  border-radius: 12px;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
  border: 1px solid #e0e0e0;
  overflow: hidden;
  display: flex;
  flex-direction: column;
}

.macos-card-header {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 16px 20px;
  border-bottom: 1px solid #f0f0f0;
  background: #f8f9fa;
  font-weight: 600;
  color: #333;
}

.macos-card-body {
  padding: 20px;
  flex-grow: 1;
}

.macos-actions {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
}

.macos-actions .el-button {
  flex: 1;
  min-width: 120px;
  justify-content: flex-start;
  padding: 12px 16px;
}

.macos-actions .el-button .el-icon {
  margin-right: 8px;
}

.macos-loading {
  text-align: center;
  padding: 60px 20px;
  color: #909399;
}

.macos-loading .is-loading {
  font-size: 32px;
  color: #67c23a;
  margin-bottom: 16px;
}

.macos-table {
  width: 100%;
}

.macos-table .el-table {
  background: transparent;
}

.macos-table .el-table th {
  background: #f8f9fa;
  color: #606266;
  font-weight: 600;
}

.macos-table .el-table td {
  padding: 12px 0;
}

.macos-table .el-table .el-button {
  padding: 8px 12px;
}

.macos-stat-card {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 20px;
  text-align: center;
  background: #f8f9fa;
  border-radius: 12px;
  border: 1px solid #e0e0e0;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.05);
  transition: all 0.3s ease;
}

.macos-stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.macos-stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 28px;
  color: #67c23a;
  background: #e1f3d8;
  margin-bottom: 12px;
}

.macos-stat-number {
  font-size: 28px;
  font-weight: 700;
  color: #333;
  margin-bottom: 8px;
}

.macos-stat-label {
  font-size: 14px;
  color: #7f8c8d;
  margin-bottom: 12px;
}

.macos-tag {
  display: inline-block;
  padding: 4px 8px;
  border-radius: 6px;
  font-size: 12px;
  font-weight: 600;
  color: white;
}

.macos-tag.info {
  background-color: #409eff;
}

.macos-tag.success {
  background-color: #67c23a;
}

.macos-tag.warning {
  background-color: #e6a23c;
}

.macos-tag.danger {
  background-color: #f56c6c;
}

.system-status {
  display: flex;
  flex-direction: column;
  gap: 15px;
}

.status-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 0;
  border-bottom: 1px solid #f0f0f0;
}

.status-item:last-child {
  border-bottom: none;
}

.status-label {
  font-size: 14px;
  color: #606266;
  font-weight: 500;
}

.status-value {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 14px;
  font-weight: 600;
}

.status-value.success {
  color: #67c23a;
}

.status-value.warning {
  color: #e6a23c;
}

.today-stats {
  display: flex;
  justify-content: space-around;
  gap: 20px;
  flex-wrap: wrap;
}

.stat-item {
  text-align: center;
}

.stat-label {
  font-size: 12px;
  color: #909399;
  margin-bottom: 4px;
}

.stat-value {
  font-size: 20px;
  font-weight: 700;
  color: #333;
}

.stat-value.warning {
  color: #e6a23c;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .macos-page {
    padding: 16px;
  }
  
  .macos-card {
    margin-bottom: 16px;
  }

  .macos-actions {
    flex-direction: column;
  }

  .macos-actions .el-button {
    width: 100%;
    justify-content: center;
  }

  .macos-table {
    overflow-x: auto;
  }

  .macos-table .el-table {
    width: 100%;
  }

  .macos-table .el-table th,
  .macos-table .el-table td {
    padding: 8px 0;
  }

  .macos-table .el-table .el-button {
    padding: 6px 10px;
  }

  .today-stats {
    flex-direction: column;
    align-items: center;
  }

  .stat-item {
    width: 100%;
    text-align: center;
  }
}
</style> 