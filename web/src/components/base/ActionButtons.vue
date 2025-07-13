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
    default: 'default'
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
.macos-actions.vertical {
  flex-direction: column;
  align-items: stretch;
}

.macos-actions.vertical .macos-button {
  margin-bottom: 8px;
  margin-right: 0;
}

.macos-actions.vertical .macos-button:last-child {
  margin-bottom: 0;
}
</style> 