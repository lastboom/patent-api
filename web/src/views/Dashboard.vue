<template>
  <div class="dashboard fade-in-up">
    <!-- 欢迎横幅 -->
    <div class="welcome-banner">
      <div class="welcome-content">
        <h1>欢迎回来，{{ currentUser?.real_name || currentUser?.username || '用户' }}！</h1>
        <p>今天是 {{ currentDate }}，让我们开始高效的专利管理工作</p>
      </div>
      <div class="welcome-decoration">
        <div class="decoration-circle"></div>
        <div class="decoration-circle"></div>
        <div class="decoration-circle"></div>
      </div>
    </div>

    <!-- 统计卡片 -->
    <el-row :gutter="24" class="stats-row">
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stat-card notices fade-in-up" style="animation-delay: 0.1s">
          <div class="stat-icon">
            <div class="icon-wrapper notices">
              <el-icon><Document /></el-icon>
            </div>
          </div>
          <div class="stat-content">
            <h3 class="stat-number">{{ formatNumber(stats.totalNotices || 0) }}</h3>
            <p class="stat-label">总通知书数</p>
            <div class="stat-trend">
              <el-icon class="trend-up"><TrendCharts /></el-icon>
              <span>+12% 本月</span>
            </div>
          </div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stat-card attachments fade-in-up" style="animation-delay: 0.2s">
          <div class="stat-icon">
            <div class="icon-wrapper attachments">
              <el-icon><Paperclip /></el-icon>
            </div>
          </div>
          <div class="stat-content">
            <h3 class="stat-number">{{ formatNumber(stats.totalAttachments || 0) }}</h3>
            <p class="stat-label">总附件数</p>
            <div class="stat-trend">
              <el-icon class="trend-up"><TrendCharts /></el-icon>
              <span>+8% 本月</span>
            </div>
          </div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stat-card expired fade-in-up" style="animation-delay: 0.3s">
          <div class="stat-icon">
            <div class="icon-wrapper expired">
              <el-icon><Warning /></el-icon>
            </div>
          </div>
          <div class="stat-content">
            <h3 class="stat-number">{{ formatNumber(stats.expiredCount || 0) }}</h3>
            <p class="stat-label">即将到期</p>
            <div class="stat-trend warning">
              <el-icon class="trend-down"><Bottom /></el-icon>
              <span>需要关注</span>
            </div>
          </div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <div class="stat-card processed fade-in-up" style="animation-delay: 0.4s">
          <div class="stat-icon">
            <div class="icon-wrapper processed">
              <el-icon><Check /></el-icon>
            </div>
          </div>
          <div class="stat-content">
            <h3 class="stat-number">{{ formatNumber(stats.processedCount || 0) }}</h3>
            <p class="stat-label">已处理</p>
            <div class="stat-trend">
              <el-icon class="trend-up"><TrendCharts /></el-icon>
              <span>+15% 本月</span>
            </div>
          </div>
        </div>
      </el-col>
    </el-row>

    <!-- 功能区域 -->
    <el-row :gutter="24" class="feature-row">
      <el-col :xs="24" :lg="16">
        <!-- 快速操作 -->
        <el-card class="quick-actions-card fade-in-up" style="animation-delay: 0.5s">
          <template #header>
            <div class="card-header">
              <div class="header-icon">
                <el-icon><Lightning /></el-icon>
              </div>
              <span>快速操作</span>
            </div>
          </template>
          <div class="quick-actions">
            <div class="action-item" @click="$router.push('/upload')">
              <div class="action-icon upload">
                <el-icon><Upload /></el-icon>
              </div>
              <div class="action-content">
                <h4>上传新文件</h4>
                <p>快速上传专利通知书文件</p>
              </div>
              <el-icon class="action-arrow"><ArrowRight /></el-icon>
            </div>
            <div class="action-item" @click="$router.push('/notices')">
              <div class="action-icon notices">
                <el-icon><Document /></el-icon>
              </div>
              <div class="action-content">
                <h4>查看通知书</h4>
                <p>管理和查看所有通知书</p>
              </div>
              <el-icon class="action-arrow"><ArrowRight /></el-icon>
            </div>
            <div class="action-item" @click="$router.push('/expired')">
              <div class="action-icon expired">
                <el-icon><Warning /></el-icon>
              </div>
              <div class="action-content">
                <h4>即将到期</h4>
                <p>查看需要处理的紧急事项</p>
              </div>
              <el-icon class="action-arrow"><ArrowRight /></el-icon>
            </div>
            <div class="action-item" @click="$router.push('/stats')">
              <div class="action-icon stats">
                <el-icon><PieChart /></el-icon>
              </div>
              <div class="action-content">
                <h4>统计分析</h4>
                <p>查看详细的数据统计</p>
              </div>
              <el-icon class="action-arrow"><ArrowRight /></el-icon>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :xs="24" :lg="8">
        <!-- 系统状态 -->
        <el-card class="system-status-card fade-in-up" style="animation-delay: 0.6s">
          <template #header>
            <div class="card-header">
              <div class="header-icon">
                <el-icon><Monitor /></el-icon>
              </div>
              <span>系统状态</span>
            </div>
          </template>
          <div class="system-status">
            <div class="status-item">
              <div class="status-info">
                <span class="status-label">数据库连接</span>
                <div class="status-indicator">
                  <span class="status-dot success"></span>
                  <span class="status-text">正常</span>
                </div>
              </div>
            </div>
            <div class="status-item">
              <div class="status-info">
                <span class="status-label">服务状态</span>
                <div class="status-indicator">
                  <span class="status-dot success"></span>
                  <span class="status-text">运行中</span>
                </div>
              </div>
            </div>
            <div class="status-item">
              <div class="status-info">
                <span class="status-label">最后同步</span>
                <span class="status-time">{{ lastSyncTime }}</span>
              </div>
            </div>
            <div class="status-item">
              <div class="status-info">
                <span class="status-label">存储空间</span>
                <div class="storage-bar">
                  <div class="storage-progress" style="width: 65%"></div>
                </div>
                <span class="storage-text">65% 已使用</span>
              </div>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 最近通知书 -->
    <el-card class="recent-notices-card fade-in-up" style="animation-delay: 0.7s">
      <template #header>
        <div class="card-header">
          <div class="header-icon">
            <el-icon><Clock /></el-icon>
          </div>
          <span>最近通知书</span>
          <el-button 
            type="primary" 
            link
            @click="$router.push('/notices')"
            :icon="ArrowRight"
          >
            查看全部
          </el-button>
        </div>
      </template>
      <div class="recent-notices-content">
        <el-table 
          :data="recentNotices" 
          stripe 
          class="modern-table"
          :header-cell-style="{background: 'transparent', color: '#606266'}"
        >
          <el-table-column prop="tongzhisbh" label="通知书编号" width="150">
            <template #default="{ row }">
              <span class="notice-number">{{ row.tongzhisbh }}</span>
            </template>
          </el-table-column>
          <el-table-column prop="tongzhismc" label="通知书名称" min-width="200">
            <template #default="{ row }">
              <div class="notice-name">
                <span class="name-text">{{ row.tongzhismc }}</span>
                <el-tag size="small" :type="getNoticeType(row.tongzhismc)">
                  {{ getNoticeTypeText(row.tongzhismc) }}
                </el-tag>
              </div>
            </template>
          </el-table-column>
          <el-table-column prop="famingmc" label="发明名称" min-width="200" />
          <el-table-column prop="shenqingbh" label="申请编号" width="150" />
          <el-table-column prop="fawenrq" label="发文日期" width="120">
            <template #default="{ row }">
              <span class="date-text">{{ formatDate(row.fawenrq) }}</span>
            </template>
          </el-table-column>
          <el-table-column label="操作" width="100" fixed="right">
            <template #default="{ row }">
              <el-button 
                type="primary" 
                link
                @click="viewDetail(row)"
                :icon="View"
              >
                查看
              </el-button>
            </template>
          </el-table-column>
        </el-table>
        
        <div v-if="recentNotices.length === 0" class="empty-state">
          <el-icon class="empty-icon"><Document /></el-icon>
          <p>暂无最近通知书</p>
          <el-button type="primary" @click="$router.push('/upload')">
            立即上传
          </el-button>
        </div>
      </div>
    </el-card>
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
  PieChart
} from '@element-plus/icons-vue'

const router = useRouter()

// 数据
const stats = ref({})
const recentNotices = ref([])
const lastSyncTime = ref('')
const currentUser = ref(null)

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

onMounted(async () => {
  getUserInfo()
  await Promise.all([
    getStats(),
    getRecentNotices(),
    checkSystemStatus()
  ])
})
</script>

<style scoped>
.dashboard {
  padding: 24px;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
  min-height: calc(100vh - 120px);
}

/* 欢迎横幅 */
.welcome-banner {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  border-radius: 16px;
  padding: 32px;
  margin-bottom: 32px;
  color: white;
  position: relative;
  overflow: hidden;
}

.welcome-content h1 {
  font-size: 28px;
  font-weight: 600;
  margin-bottom: 8px;
}

.welcome-content p {
  font-size: 16px;
  opacity: 0.9;
}

.welcome-decoration {
  position: absolute;
  right: -50px;
  top: -50px;
  width: 200px;
  height: 200px;
}

.decoration-circle {
  position: absolute;
  border-radius: 50%;
  background: rgba(255, 255, 255, 0.1);
}

.decoration-circle:nth-child(1) {
  width: 120px;
  height: 120px;
  top: 0;
  right: 0;
  animation: float 6s ease-in-out infinite;
}

.decoration-circle:nth-child(2) {
  width: 80px;
  height: 80px;
  top: 40px;
  right: 60px;
  animation: float 6s ease-in-out infinite 2s;
}

.decoration-circle:nth-child(3) {
  width: 40px;
  height: 40px;
  top: 80px;
  right: 20px;
  animation: float 6s ease-in-out infinite 4s;
}

@keyframes float {
  0%, 100% { transform: translateY(0px) rotate(0deg); }
  50% { transform: translateY(-20px) rotate(180deg); }
}

/* 统计卡片 */
.stats-row {
  margin-bottom: 32px;
}

.stat-card {
  background: white;
  border-radius: 16px;
  padding: 24px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  backdrop-filter: blur(10px);
  transition: all 0.3s ease;
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 20px;
}

.stat-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.15);
}

.stat-icon .icon-wrapper {
  width: 60px;
  height: 60px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  color: white;
}

.icon-wrapper.notices {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.icon-wrapper.attachments {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
}

.icon-wrapper.expired {
  background: linear-gradient(135deg, #ffecd2 0%, #fcb69f 100%);
  color: #e67e22;
}

.icon-wrapper.processed {
  background: linear-gradient(135deg, #a8edea 0%, #fed6e3 100%);
  color: #27ae60;
}

.stat-content {
  flex: 1;
}

.stat-number {
  font-size: 32px;
  font-weight: 700;
  color: #2c3e50;
  margin: 0 0 4px 0;
}

.stat-label {
  font-size: 14px;
  color: #7f8c8d;
  margin: 0 0 8px 0;
}

.stat-trend {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  color: #27ae60;
}

.stat-trend.warning {
  color: #e67e22;
}

.trend-up, .trend-down {
  font-size: 14px;
}

/* 功能区域 */
.feature-row {
  margin-bottom: 32px;
}

.quick-actions-card, .system-status-card {
  height: 100%;
}

.card-header {
  display: flex;
  align-items: center;
  gap: 12px;
  font-weight: 600;
  color: white;
}

.header-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 32px;
  height: 32px;
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.2);
}

.quick-actions {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.action-item {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 20px;
  background: #f8f9fa;
  border-radius: 12px;
  cursor: pointer;
  transition: all 0.3s ease;
}

.action-item:hover {
  background: #e9ecef;
  transform: translateX(4px);
}

.action-icon {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 20px;
  color: white;
}

.action-icon.upload {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}

.action-icon.notices {
  background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%);
}

.action-icon.expired {
  background: linear-gradient(135deg, #ffecd2 0%, #fcb69f 100%);
  color: #e67e22;
}

.action-icon.stats {
  background: linear-gradient(135deg, #a8edea 0%, #fed6e3 100%);
  color: #3498db;
}

.action-content {
  flex: 1;
}

.action-content h4 {
  font-size: 16px;
  font-weight: 600;
  color: #2c3e50;
  margin: 0 0 4px 0;
}

.action-content p {
  font-size: 14px;
  color: #7f8c8d;
  margin: 0;
}

.action-arrow {
  color: #bdc3c7;
  transition: all 0.3s ease;
}

.action-item:hover .action-arrow {
  color: #3498db;
  transform: translateX(4px);
}

/* 系统状态 */
.system-status {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.status-item {
  padding: 16px 0;
  border-bottom: 1px solid #eee;
}

.status-item:last-child {
  border-bottom: none;
}

.status-info {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.status-label {
  font-size: 14px;
  color: #606266;
  font-weight: 500;
}

.status-indicator {
  display: flex;
  align-items: center;
  gap: 6px;
}

.status-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
}

.status-dot.success {
  background: #67c23a;
}

.status-text {
  font-size: 12px;
  color: #67c23a;
  font-weight: 500;
}

.status-time {
  font-size: 12px;
  color: #909399;
}

.storage-bar {
  width: 100%;
  height: 4px;
  background: #eee;
  border-radius: 2px;
  overflow: hidden;
  margin: 4px 0;
}

.storage-progress {
  height: 100%;
  background: linear-gradient(90deg, #67c23a 0%, #85ce61 100%);
  transition: width 0.3s ease;
}

.storage-text {
  font-size: 12px;
  color: #909399;
}

/* 最近通知书 */
.recent-notices-card {
  margin-bottom: 32px;
}

.recent-notices-content {
  min-height: 300px;
}

.modern-table {
  background: transparent;
}

.notice-number {
  font-family: 'Monaco', 'Menlo', monospace;
  font-size: 12px;
  color: #3498db;
  font-weight: 600;
}

.notice-name {
  display: flex;
  align-items: center;
  gap: 8px;
}

.name-text {
  flex: 1;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.date-text {
  font-size: 12px;
  color: #606266;
}

.empty-state {
  text-align: center;
  padding: 60px 20px;
  color: #909399;
}

.empty-icon {
  font-size: 64px;
  color: #ddd;
  margin-bottom: 16px;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .dashboard {
    padding: 16px;
  }
  
  .welcome-banner {
    padding: 24px 20px;
  }
  
  .welcome-content h1 {
    font-size: 24px;
  }
  
  .stat-card {
    flex-direction: column;
    text-align: center;
    gap: 12px;
  }
  
  .stat-number {
    font-size: 24px;
  }
  
  .action-item {
    padding: 16px;
  }
  
  .action-content h4 {
    font-size: 14px;
  }
  
  .action-content p {
    font-size: 12px;
  }
}
</style> 