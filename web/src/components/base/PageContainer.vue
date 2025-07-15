<template>
  <div class="macos-page">
    <slot name="banner" />
    
    <!-- 统计卡片区域 -->
    <div v-if="showStats" class="macos-stats-grid">
      <!-- 如果有统计卡片配置，自动渲染StatCard组件 -->
      <template v-if="statCards && statCards.length > 0">
        <el-row :gutter="20">
          <el-col v-for="card in statCards" :key="card.title" :xs="24" :sm="12" :md="8" :lg="6">
            <StatCard
              :icon="card.icon"
              :value="card.value"
              :label="card.title"
              :type="card.color || 'default'"
              :show-trend="card.showTrend"
              :trend-type="card.trendType"
              :trend-value="card.trendValue"
            />
          </el-col>
        </el-row>
      </template>
      <!-- 如果没有配置，使用slot -->
      <slot v-else name="stats" />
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
import StatCard from './StatCard.vue'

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
  },
  statCards: {
    type: Array,
    default: () => []
  }
})
</script>

<style scoped>
.macos-page {
  padding: 4px; /* 大幅减少页面外边距 */
  background: #f5f7fa;
  min-height: 100vh;
}

.macos-stats-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 30px; /* 减少统计卡片间距 */
  margin-top: 28px; /* 移除统计栏上边距 */
  margin-bottom: 8px; /* 进一步减少统计栏底部间距 */
}

/* 响应式布局 */
@media (max-width: 1200px) {
  .macos-stats-grid {
    grid-template-columns: repeat(2, 1fr);
    gap: 8px;
    margin-top: 0px;
    margin-bottom: 4px;
  }
  
  /* 更新全局StatCard响应式样式 */
  :deep(.macos-stat-card) {
    min-height: 40px;
    padding: 8px 10px;
  }
  
  :deep(.macos-stat-icon) {
    width: 32px;
    height: 32px;
    font-size: 16px;
  }
  
  :deep(.macos-stat-number) {
    font-size: 20px;
  }
  
  :deep(.macos-stat-label) {
    font-size: 11px;
  }
}

@media (max-width: 768px) {
  .macos-stats-grid {
    grid-template-columns: 1fr;
    gap: 6px;
    margin-top: 0px;
    margin-bottom: 4px;
  }
  
  /* 更新全局StatCard响应式样式 */
  :deep(.macos-stat-card) {
    min-height: 40px;
    padding: 8px 10px;
    gap: 6px;
  }
  
  :deep(.macos-stat-icon) {
    width: 28px;
    height: 28px;
    font-size: 14px;
    border-radius: 6px;
  }
  
  :deep(.macos-stat-number) {
    font-size: 18px;
  }
  
  :deep(.macos-stat-label) {
    font-size: 10px;
  }
}

@media (max-width: 480px) {
  /* 更新全局StatCard小屏幕样式 */
  :deep(.macos-stat-card) {
    min-height: 36px;
    padding: 6px 8px;
    gap: 4px;
  }
  
  :deep(.macos-stat-icon) {
    width: 24px;
    height: 24px;
    font-size: 12px;
    border-radius: 4px;
  }
  
  :deep(.macos-stat-number) {
    font-size: 16px;
  }
  
  :deep(.macos-stat-label) {
    font-size: 9px;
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
  gap: 10px; /* 减少元素间距 */
  padding: 2px 10px; /* 进一步减少头部内边距 */
  background: #f8f9fa;
  color: #333;
  font-weight: 600;
  font-size: 13px; /* 减小标题字体大小 */
  border-bottom: 1px solid #e5e7eb;
  min-height: 24px; /* 进一步减少最小高度 */
}

.macos-card-header .el-icon {
  margin-right: 4px; /* 减少图标右边距 */
  font-size: 14px; /* 减小图标字体大小 */
}

.macos-actions {
  display: flex;
  gap: 3px; /* 进一步减少按钮间距 */
  margin-left: auto;
  align-items: center;
  min-height: 20px; /* 减少按钮区域的最小高度 */
}

.macos-search-section {
  padding: 1px 6px; /* 大幅减少搜索区域内边距 */
  background: #f8f9fa;
  border-bottom: 1px solid #e5e7eb;
}

.macos-card-body {
  padding: 8px 16px; /* 大幅减少卡片内容区域内边距 */
}

/* 全局 StatCard 样式优化 */
:deep(.macos-stat-card) {
  min-height: 44px; /* 更新为更紧凑的高度 */
  padding: 8px 12px; /* 更新内边距 */
  border-radius: 10px; /* 更新圆角 */
  gap: 6px; /* 更新内部间距 */
}

:deep(.macos-stat-icon) {
  width: 32px; /* 更新图标尺寸 */
  height: 32px;
  font-size: 16px; /* 更新图标字体大小 */
  border-radius: 8px; /* 更新图标圆角 */
}

:deep(.macos-stat-content) {
  gap: 2px; /* 更新内容间距 */
}

:deep(.macos-stat-number) {
  font-size: 20px; /* 更新数字字体大小 */
  line-height: 1.0;
  white-space: nowrap;
}

:deep(.macos-stat-label) {
  font-size: 11px; /* 更新标签字体大小 */
  line-height: 1.1;
  white-space: nowrap;
}

/* 全局按钮样式优化 */
:deep(.el-button--small) {
  height: 26px; /* 减少小按钮高度 */
  padding: 0 8px; /* 减少小按钮内边距 */
  font-size: 12px; /* 减小小按钮字体 */
}

:deep(.macos-actions .el-button) {
  margin-left: 0; /* 移除默认按钮间距 */
  line-height: 1; /* 减少行高 */
}
</style> 