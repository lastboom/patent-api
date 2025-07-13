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