<template>
  <div class="macos-stat-card" :class="type">
    <div class="macos-stat-icon" :class="type">
      <el-icon v-if="icon">
        <component :is="icon" />
      </el-icon>
    </div>
    <div class="macos-stat-content">
      <div class="macos-stat-number">{{ formatNumber(value) }}</div>
      <div class="macos-stat-label">{{ label }}</div>
    </div>
    <div v-if="showTrend" class="macos-stat-trend" :class="trendType">
      <el-icon>
        <ArrowUp v-if="trendType === 'up'" />
        <ArrowDown v-if="trendType === 'down'" />
        <Minus v-if="trendType === 'stable'" />
      </el-icon>
      <span>{{ trendValue }}</span>
    </div>
  </div>
</template>

<script setup>
import { ArrowUp, ArrowDown, Minus } from '@element-plus/icons-vue'
import { formatNumber } from '@/utils/common'

defineProps({
  icon: {
    type: [String, Object],
    required: true
  },
  value: {
    type: [Number, String],
    required: true
  },
  label: {
    type: String,
    required: true
  },
  type: {
    type: String,
    default: 'default',
    validator: (value) => ['default', 'primary', 'success', 'warning', 'danger', 'info'].includes(value)
  },
  showTrend: {
    type: Boolean,
    default: false
  },
  trendType: {
    type: String,
    default: 'stable',
    validator: (value) => ['up', 'down', 'stable'].includes(value)
  },
  trendValue: {
    type: String,
    default: ''
  }
})
</script>

<style scoped>
.macos-stat-card {
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 10px; /* 减少圆角 */
  padding: 10px 14px; /* 大幅减少内边距 */
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  display: flex;
  align-items: center;
  gap: 8px; /* 减少图标和文字间距 */
  transition: all 0.3s ease;
  position: relative;
  overflow: hidden;
  min-height: 48px; /* 大幅减少最小高度，缩小约30% */
  width: 100%;
}

.macos-stat-card::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.1) 0%, rgba(255, 255, 255, 0.05) 100%);
  pointer-events: none;
}

.macos-stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.15);
}

.macos-stat-icon {
  width: 36px; /* 减少图标尺寸 */
  height: 36px;
  border-radius: 8px; /* 减少图标圆角 */
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 18px; /* 减少图标字体大小 */
  color: white;
  flex-shrink: 0;
}

.macos-stat-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  gap: 2px; /* 减少数字和标签间距 */
  min-width: 0;
}

.macos-stat-number {
  font-size: 22px; /* 减少数字字体大小 */
  font-weight: 700;
  color: #1f2937;
  line-height: 1.0;
  white-space: nowrap;
}

.macos-stat-label {
  font-size: 12px; /* 减少标签字体大小 */
  color: #6b7280;
  font-weight: 500;
  line-height: 1.1;
  white-space: nowrap;
}

.macos-stat-trend {
  display: flex;
  align-items: center;
  gap: 4px;
  font-size: 12px;
  font-weight: 600;
  padding: 6px 10px; /* 增加内边距 */
  border-radius: 8px; /* 增大圆角 */
  background: rgba(255, 255, 255, 0.8);
  flex-shrink: 0; /* 确保趋势指示器不会缩小 */
  margin-left: auto; /* 将趋势推到右边 */
}

.macos-stat-trend.up {
  color: #10b981;
  background: rgba(16, 185, 129, 0.1);
}

.macos-stat-trend.down {
  color: #ef4444;
  background: rgba(239, 68, 68, 0.1);
}

.macos-stat-trend.stable {
  color: #6b7280;
  background: rgba(107, 114, 128, 0.1);
}

/* 不同类型的图标背景色 */
.macos-stat-icon.default {
  background: linear-gradient(135deg, #6b7280 0%, #4b5563 100%);
}

.macos-stat-icon.primary {
  background: linear-gradient(135deg, #3b82f6 0%, #1d4ed8 100%);
}

.macos-stat-icon.success {
  background: linear-gradient(135deg, #10b981 0%, #059669 100%);
}

.macos-stat-icon.warning {
  background: linear-gradient(135deg, #f59e0b 0%, #d97706 100%);
}

.macos-stat-icon.danger {
  background: linear-gradient(135deg, #ef4444 0%, #dc2626 100%);
}

.macos-stat-icon.info {
  background: linear-gradient(135deg, #06b6d4 0%, #0891b2 100%);
}

/* 响应式设计 */
@media (max-width: 1200px) {
  .macos-stat-card {
    min-height: 44px; /* 减少中屏高度 */
    padding: 9px 12px;
  }
  
  .macos-stat-icon {
    width: 32px;
    height: 32px;
    font-size: 16px;
  }
  
  .macos-stat-number {
    font-size: 20px;
  }
  
  .macos-stat-label {
    font-size: 11px;
  }
}

@media (max-width: 768px) {
  .macos-stat-card {
    min-height: 40px; /* 减少小屏高度 */
    padding: 8px 10px;
    gap: 6px;
  }
  
  .macos-stat-icon {
    width: 28px;
    height: 28px;
    font-size: 14px;
    border-radius: 6px;
  }
  
  .macos-stat-number {
    font-size: 18px;
  }
  
  .macos-stat-label {
    font-size: 10px;
  }
  
  .macos-stat-trend {
    padding: 3px 6px;
    font-size: 10px;
  }
}

@media (max-width: 480px) {
  .macos-stat-card {
    min-height: 36px; /* 减少极小屏高度 */
    padding: 6px 8px;
    gap: 4px;
  }
  
  .macos-stat-icon {
    width: 24px;
    height: 24px;
    font-size: 12px;
    border-radius: 4px;
  }
  
  .macos-stat-number {
    font-size: 16px;
  }
  
  .macos-stat-label {
    font-size: 9px;
  }
}
</style> 