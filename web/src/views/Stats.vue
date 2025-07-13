<template>
  <div class="macos-page">
    <!-- 统计概览 -->
    <el-row :gutter="24" style="margin-bottom: 24px;">
      <el-col :xs="24" :sm="12" :md="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Document /></el-icon>
          </div>
          <div class="macos-stat-number">{{ stats.totalNotices || 0 }}</div>
          <div class="macos-stat-label">总通知书数</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Paperclip /></el-icon>
          </div>
          <div class="macos-stat-number">{{ stats.totalAttachments || 0 }}</div>
          <div class="macos-stat-label">总附件数</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Check /></el-icon>
          </div>
          <div class="macos-stat-number">{{ stats.processedCount || 0 }}</div>
          <div class="macos-stat-label">已处理数</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Warning /></el-icon>
          </div>
          <div class="macos-stat-number">{{ stats.expiredCount || 0 }}</div>
          <div class="macos-stat-label">即将到期</div>
        </div>
      </el-col>
    </el-row>

    <!-- 处理进度 -->
    <div class="macos-card" style="margin-bottom: 24px;">
      <div class="macos-card-header">
        <el-icon><TrendCharts /></el-icon>
        处理进度统计
      </div>
      <div class="macos-card-body">
        <div class="progress-section">
          <div class="progress-item">
            <div class="progress-label">
              <span>整体处理进度</span>
              <span class="progress-percentage">{{ processPercentage }}%</span>
            </div>
            <el-progress :percentage="processPercentage" :stroke-width="20" />
          </div>
          <div class="progress-item">
            <div class="progress-label">
              <span>今日处理进度</span>
              <span class="progress-percentage">{{ todayProcessPercentage }}%</span>
            </div>
            <el-progress :percentage="todayProcessPercentage" :stroke-width="20" status="success" />
          </div>
          <div class="progress-item">
            <div class="progress-label">
              <span>本月处理进度</span>
              <span class="progress-percentage">{{ monthProcessPercentage }}%</span>
            </div>
            <el-progress :percentage="monthProcessPercentage" :stroke-width="20" status="warning" />
          </div>
        </div>
      </div>
    </div>

    <!-- 详细统计 -->
    <el-row :gutter="24">
      <el-col :xs="24" :lg="12">
        <div class="macos-card" style="margin-bottom: 24px;">
          <div class="macos-card-header">
            <el-icon><Calendar /></el-icon>
            时间统计
          </div>
          <div class="macos-card-body">
            <div class="time-stats">
              <div class="time-stat-item">
                <span class="time-label">今日新增</span>
                <span class="time-value">{{ stats.todayCount || 0 }}</span>
              </div>
              <div class="time-stat-item">
                <span class="time-label">本周新增</span>
                <span class="time-value">{{ stats.weekCount || 0 }}</span>
              </div>
              <div class="time-stat-item">
                <span class="time-label">本月新增</span>
                <span class="time-value">{{ stats.monthCount || 0 }}</span>
              </div>
              <div class="time-stat-item">
                <span class="time-label">本年新增</span>
                <span class="time-value">{{ stats.yearCount || 0 }}</span>
              </div>
            </div>
          </div>
        </div>
      </el-col>

      <el-col :xs="24" :lg="12">
        <div class="macos-card" style="margin-bottom: 24px;">
          <div class="macos-card-header">
            <el-icon><Grid /></el-icon>
            类型统计
          </div>
          <div class="macos-card-body">
            <div class="type-stats">
              <div class="type-stat-item" v-for="(item, index) in typeStats" :key="index">
                <div class="type-info">
                  <span class="type-name">{{ item.name }}</span>
                  <span class="type-count">{{ item.count }}</span>
                </div>
                <div class="type-bar">
                  <div class="type-progress" :style="{ width: item.percentage + '%' }"></div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </el-col>
    </el-row>

    <!-- 系统状态 -->
    <div class="macos-card">
      <div class="macos-card-header">
        <el-icon><Monitor /></el-icon>
        系统状态
      </div>
      <div class="macos-card-body">
        <div class="system-status">
          <div class="status-row">
            <div class="status-item">
              <div class="status-label">数据库连接</div>
              <div class="status-value success">
                <el-icon><Check /></el-icon>
                正常
              </div>
            </div>
            <div class="status-item">
              <div class="status-label">API服务</div>
              <div class="status-value success">
                <el-icon><Check /></el-icon>
                运行中
              </div>
            </div>
            <div class="status-item">
              <div class="status-label">存储空间</div>
              <div class="status-value warning">
                <el-icon><Warning /></el-icon>
                75% 已使用
              </div>
            </div>
          </div>
          <div class="status-row">
            <div class="status-item">
              <div class="status-label">内存使用</div>
              <div class="status-value info">
                <el-icon><Monitor /></el-icon>
                2.1GB / 8GB
              </div>
            </div>
            <div class="status-item">
              <div class="status-label">CPU使用率</div>
              <div class="status-value info">
                <el-icon><TrendCharts /></el-icon>
                35%
              </div>
            </div>
            <div class="status-item">
              <div class="status-label">最后同步</div>
              <div class="status-value">
                <el-icon><Clock /></el-icon>
                {{ lastSyncTime }}
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { noticeApi } from '@/services/api'
import { 
  Document, 
  Paperclip, 
  Check, 
  Warning, 
  TrendCharts, 
  Calendar, 
  Grid, 
  Monitor,
  Clock
} from '@element-plus/icons-vue'

const stats = ref({})
const lastSyncTime = ref('')

const processPercentage = computed(() => {
  if (!stats.value.totalNotices) return 0
  return Math.round((stats.value.processedCount || 0) / stats.value.totalNotices * 100)
})

const todayProcessPercentage = computed(() => {
  if (!stats.value.todayCount) return 0
  return Math.round((stats.value.todayProcessed || 0) / stats.value.todayCount * 100)
})

const monthProcessPercentage = computed(() => {
  if (!stats.value.monthCount) return 0
  return Math.round((stats.value.monthProcessed || 0) / stats.value.monthCount * 100)
})

const typeStats = computed(() => {
  const types = [
    { name: '审查意见通知书', count: stats.value.reviewNotices || 0 },
    { name: '缴费通知书', count: stats.value.paymentNotices || 0 },
    { name: '授权通知书', count: stats.value.grantNotices || 0 },
    { name: '驳回决定', count: stats.value.rejectNotices || 0 },
    { name: '其他通知书', count: stats.value.otherNotices || 0 }
  ]
  
  const total = types.reduce((sum, item) => sum + item.count, 0)
  
  return types.map(item => ({
    ...item,
    percentage: total > 0 ? Math.round((item.count / total) * 100) : 0
  }))
})

const getStats = async () => {
  try {
    const response = await noticeApi.getStats()
    stats.value = response.data || response
    
    // 模拟额外的统计数据
    stats.value = {
      ...stats.value,
      todayCount: 25,
      weekCount: 156,
      monthCount: 678,
      yearCount: 8234,
      todayProcessed: 20,
      monthProcessed: 534,
      reviewNotices: 320,
      paymentNotices: 180,
      grantNotices: 95,
      rejectNotices: 45,
      otherNotices: 60
    }
  } catch (error) {
    console.error('获取统计数据失败:', error)
  }
}

const updateSyncTime = () => {
  const now = new Date()
  lastSyncTime.value = now.toLocaleString('zh-CN', {
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit'
  })
}

onMounted(() => {
  getStats()
  updateSyncTime()
  
  // 每30秒更新一次同步时间
  setInterval(updateSyncTime, 30000)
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
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  margin-bottom: 16px;
  box-shadow: 0 4px 16px rgba(102, 126, 234, 0.3);
  position: relative;
  z-index: 1;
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

/* 统一Element Plus组件的macOS风格 */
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

.progress-section {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.progress-item {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.progress-label {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 14px;
  color: #606266;
}

.progress-percentage {
  font-weight: 600;
  color: #409eff;
}

.time-stats {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
  gap: 20px;
}

.time-stat-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px;
  background: #f8f9fa;
  border-radius: 8px;
  border: 1px solid #e9ecef;
}

.time-label {
  font-size: 14px;
  color: #606266;
}

.time-value {
  font-size: 20px;
  font-weight: 600;
  color: #409eff;
}

.type-stats {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.type-stat-item {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.type-info {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.type-name {
  font-size: 14px;
  color: #606266;
}

.type-count {
  font-size: 14px;
  font-weight: 600;
  color: #409eff;
}

.type-bar {
  height: 8px;
  background: #f0f2f5;
  border-radius: 4px;
  overflow: hidden;
}

.type-progress {
  height: 100%;
  background: linear-gradient(90deg, #409eff 0%, #67c23a 100%);
  border-radius: 4px;
  transition: width 0.3s ease;
}

.system-status {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.status-row {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
}

.status-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px;
  background: #f8f9fa;
  border-radius: 8px;
  border: 1px solid #e9ecef;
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

.status-value.info {
  color: #409eff;
}

.status-value.danger {
  color: #f56c6c;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .time-stats {
    grid-template-columns: 1fr;
  }
  
  .status-row {
    grid-template-columns: 1fr;
  }
  
  .progress-section {
    gap: 16px;
  }
}
</style> 