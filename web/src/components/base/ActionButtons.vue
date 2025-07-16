<template>
  <div class="macos-actions" :class="{ 'vertical': vertical }">
    <template v-for="action in actions" :key="action.key">
      <el-button
        v-if="!action.hidden"
        :type="action.type || 'default'"
        :size="action.size || size"
        :icon="action.icon"
        :loading="action.loading"
        :disabled="action.disabled"
        :class="['macos-button', action.class]"
        @click="handleAction(action)"
      >
        {{ action.label }}
      </el-button>
    </template>
    
    <!-- 自定义按钮插槽 -->
    <slot />
  </div>
</template>

<script setup>
const props = defineProps({
  actions: {
    type: Array,
    default: () => []
  },
  size: {
    type: String,
    default: 'small'
  },
  vertical: {
    type: Boolean,
    default: false
  }
})

const emit = defineEmits(['action'])

const handleAction = (action) => {
  if (action.handler) {
    action.handler()
  }
  emit('action', action)
}
</script>

<style scoped>
.macos-actions {
  display: flex;
  gap: 4px; /* 进一步减少按钮间距 */
  align-items: center;
  flex-wrap: nowrap; /* 禁止换行 */
  min-height: 24px; /* 减少最小高度 */
}

.macos-actions.vertical {
  flex-direction: column;
  align-items: stretch;
}

.macos-actions.vertical .macos-button {
  margin-bottom: 6px; /* 减少垂直间距 */
  margin-right: 0;
}

.macos-actions.vertical .macos-button:last-child {
  margin-bottom: 0;
}

.macos-button {
  height: 26px; /* 减少按钮高度 */
  padding: 0 10px; /* 减少按钮内边距 */
  font-size: 12px; /* 减小字体大小 */
  border-radius: 6px;
  transition: all 0.2s ease;
}

.macos-button:not(:last-child) {
  margin-right: 0; /* 移除右边距，使用gap代替 */
}

/* 响应式设计 */
@media (max-width: 768px) {
  .macos-actions {
    gap: 4px; /* 减少移动端按钮间距 */
  }
  
  .macos-button {
    height: 24px; /* 减少移动端按钮高度 */
    padding: 0 8px; /* 减少移动端按钮内边距 */
    font-size: 11px; /* 减小移动端字体大小 */
  }
}
</style> 