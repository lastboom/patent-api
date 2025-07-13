<template>
  <div class="macos-page">
    <slot name="banner" />
    
    <!-- 统计卡片区域 -->
    <div v-if="showStats" class="macos-stats-grid">
      <slot name="stats" />
    </div>
    
    <!-- 主要内容区域 -->
    <div class="macos-card">
      <div class="macos-card-header">
        <slot name="header">
          <el-icon v-if="headerIcon">
            <component :is="headerIcon" />
          </el-icon>
          <span>{{ title }}</span>
        </slot>
        <div class="macos-actions">
          <slot name="actions" />
        </div>
      </div>
      
      <!-- 搜索筛选区域 -->
      <div v-if="showSearch" class="macos-search-section">
        <slot name="search" />
      </div>
      
      <div class="macos-card-body">
        <slot />
      </div>
    </div>
    
    <!-- 额外内容区域 -->
    <slot name="extra" />
  </div>
</template>

<script setup>
defineProps({
  title: {
    type: String,
    default: ''
  },
  headerIcon: {
    type: [String, Object],
    default: null
  },
  showStats: {
    type: Boolean,
    default: true
  },
  showSearch: {
    type: Boolean,
    default: true
  }
})
</script>

<style scoped>
.macos-page {
  padding: 20px;
  background: #f5f7fa;
  min-height: 100vh;
}

.macos-stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 20px;
  margin-bottom: 24px;
}

/* 响应式布局 */
@media (max-width: 1200px) {
  .macos-stats-grid {
    grid-template-columns: repeat(2, 1fr);
  }
}

@media (max-width: 768px) {
  .macos-stats-grid {
    grid-template-columns: 1fr;
  }
}

.macos-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  overflow: hidden;
}

.macos-card-header {
  display: flex;
  align-items: center;
  justify-content: flex-start;
  gap: 16px;
  padding: 20px 24px;
  background: #f8f9fa;
  color: #333;
  font-weight: 600;
  font-size: 18px;
  border-bottom: 1px solid #e5e7eb;
}

.macos-card-header .el-icon {
  margin-right: 8px;
  font-size: 20px;
}

.macos-actions {
  display: flex;
  gap: 12px;
  margin-left: auto;
}

.macos-search-section {
  padding: 24px;
  background: #f8f9fa;
  border-bottom: 1px solid #e5e7eb;
}

.macos-card-body {
  padding: 24px;
}
</style> 