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