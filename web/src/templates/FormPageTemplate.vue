<template>
  <div class="macos-page">
    <div class="macos-card" v-loading="loading">
      <div class="macos-card-header">
        <el-button v-if="showBackButton" @click="goBack" :icon="ArrowLeft" circle class="back-button" />
        <el-icon v-if="headerIcon">
          <component :is="headerIcon" />
        </el-icon>
        <span>{{ title }}</span>
      </div>

      <div class="macos-card-body">
        <!-- 表单内容 -->
        <SmartForm
          :form-data="formData"
          :fields="fields"
          :rules="rules"
          :label-width="labelWidth"
          :show-buttons="showButtons"
          :show-cancel="showCancel"
          :cancel-text="cancelText"
          :submit-text="submitText"
          :loading="submitLoading"
          @submit="onSubmit"
          @cancel="onCancel"
          @file-change="onFileChange"
        >
          <!-- 自定义字段插槽 -->
          <template v-for="field in fields" :key="field.key" #[field.slot]="slotProps">
            <slot :name="field.slot" v-bind="slotProps" />
          </template>
        </SmartForm>

        <!-- 额外内容 -->
        <slot name="extra" />
      </div>
    </div>

    <!-- 预览对话框 -->
    <el-dialog
      v-model="previewVisible"
      title="预览"
      width="80%"
      :destroy-on-close="true"
      class="preview-dialog"
    >
      <div class="preview-content">
        <slot name="preview" :data="formData" />
      </div>
      <template #footer>
        <div class="preview-actions">
          <el-button @click="previewVisible = false">关闭</el-button>
          <el-button type="primary" @click="submitFromPreview">确认提交</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowLeft } from '@element-plus/icons-vue'
import SmartForm from '@/components/smart/SmartForm.vue'
import { showSuccess, showError } from '@/utils/common'

const props = defineProps({
  id: {
    type: [String, Number],
    default: null
  },
  title: {
    type: String,
    required: true
  },
  headerIcon: {
    type: [String, Object],
    default: null
  },
  apiService: {
    type: Object,
    required: true
  },
  entityName: {
    type: String,
    default: '记录'
  },
  fields: {
    type: Array,
    required: true
  },
  rules: {
    type: Object,
    default: () => ({})
  },
  defaultFormData: {
    type: Object,
    default: () => ({})
  },
  labelWidth: {
    type: String,
    default: '120px'
  },
  showBackButton: {
    type: Boolean,
    default: true
  },
  showButtons: {
    type: Boolean,
    default: true
  },
  showCancel: {
    type: Boolean,
    default: true
  },
  cancelText: {
    type: String,
    default: '取消'
  },
  submitText: {
    type: String,
    default: '提交'
  },
  showPreview: {
    type: Boolean,
    default: false
  },
  autoLoad: {
    type: Boolean,
    default: true
  }
})

const emit = defineEmits([
  'submit',
  'cancel',
  'file-change',
  'data-loaded',
  'before-submit',
  'after-submit'
])

const router = useRouter()

// 数据
const formData = reactive({ ...props.defaultFormData })
const loading = ref(false)
const submitLoading = ref(false)
const previewVisible = ref(false)

// 是否编辑模式
const isEdit = computed(() => !!props.id)

// 动态标题
const dynamicTitle = computed(() => {
  return isEdit.value ? `编辑${props.entityName}` : `新增${props.entityName}`
})

// 加载数据（编辑模式）
const loadData = async () => {
  if (!props.id || !props.apiService?.getItem) return

  try {
    loading.value = true
    const response = await props.apiService.getItem(props.id)
    const data = response.data || response
    Object.assign(formData, data)
    emit('data-loaded', data)
  } catch (error) {
    console.error('加载数据失败:', error)
    showError('加载数据失败')
  } finally {
    loading.value = false
  }
}

// 提交表单
const onSubmit = async (data) => {
  if (!props.apiService) return

  try {
    emit('before-submit', data)
    
    submitLoading.value = true
    
    let response
    if (isEdit.value) {
      // 编辑模式
      if (props.apiService.update) {
        response = await props.apiService.update(props.id, data)
      } else {
        throw new Error('未提供更新API')
      }
    } else {
      // 新增模式
      if (props.apiService.create) {
        response = await props.apiService.create(data)
      } else {
        throw new Error('未提供创建API')
      }
    }

    showSuccess(`${isEdit.value ? '编辑' : '新增'}${props.entityName}成功`)
    emit('after-submit', response)
    emit('submit', data, response)
    
    // 如果是新增，可以选择跳转到编辑页面或返回列表
    if (!isEdit.value && response.data?.id) {
      router.replace({ 
        name: router.currentRoute.value.name,
        params: { id: response.data.id }
      })
    }
  } catch (error) {
    console.error('提交失败:', error)
    showError(`${isEdit.value ? '编辑' : '新增'}${props.entityName}失败`)
  } finally {
    submitLoading.value = false
  }
}

// 取消操作
const onCancel = () => {
  emit('cancel')
  goBack()
}

// 文件变化处理
const onFileChange = (file, field) => {
  emit('file-change', file, field)
}

// 返回上一页
const goBack = () => {
  router.go(-1)
}

// 显示预览
const showPreview = () => {
  previewVisible.value = true
}

// 从预览提交
const submitFromPreview = () => {
  previewVisible.value = false
  onSubmit(formData)
}

// 重置表单
const resetForm = () => {
  Object.assign(formData, props.defaultFormData)
}

// 验证表单
const validateForm = () => {
  return new Promise((resolve, reject) => {
    // 这里可以添加表单验证逻辑
    resolve(true)
  })
}

// 初始化
onMounted(() => {
  if (props.autoLoad) {
    loadData()
  }
})

// 暴露方法给父组件
defineExpose({
  loadData,
  resetForm,
  validateForm,
  showPreview,
  submitFromPreview,
  formData,
  loading,
  submitLoading
})
</script>

<style scoped>
.back-button {
  margin-right: 16px;
}

.preview-content {
  max-height: 60vh;
  overflow-y: auto;
  padding: 16px;
  background: #f8f9fa;
  border-radius: 8px;
}

.preview-actions {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style> 