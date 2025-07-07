<template>
  <div class="stats">
    <el-card>
      <template #header>
        <span>统计信息</span>
      </template>
      <el-row :gutter="20">
        <el-col :span="8">
          <div class="stat-item">
            <h3>总通知书数</h3>
            <p class="stat-number">{{ stats.totalNotices || 0 }}</p>
          </div>
        </el-col>
        <el-col :span="8">
          <div class="stat-item">
            <h3>总附件数</h3>
            <p class="stat-number">{{ stats.totalAttachments || 0 }}</p>
          </div>
        </el-col>
        <el-col :span="8">
          <div class="stat-item">
            <h3>处理进度</h3>
            <el-progress :percentage="processPercentage" />
          </div>
        </el-col>
      </el-row>
    </el-card>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { noticeApi } from '@/services/api'

const stats = ref({})

const processPercentage = computed(() => {
  if (!stats.value.totalNotices) return 0
  return Math.round((stats.value.processedCount || 0) / stats.value.totalNotices * 100)
})

const getStats = async () => {
  try {
    const response = await noticeApi.getStats()
    stats.value = response.data || response
  } catch (error) {
    console.error('获取统计数据失败:', error)
  }
}

onMounted(() => {
  getStats()
})
</script>

<style scoped>
.stat-item {
  text-align: center;
  padding: 20px;
}

.stat-number {
  font-size: 32px;
  font-weight: bold;
  color: #409eff;
  margin: 10px 0;
}
</style> 