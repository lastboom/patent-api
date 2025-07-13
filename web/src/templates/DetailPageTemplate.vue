<template>
  <div class="macos-page">
    <div class="macos-card" v-loading="loading">
      <div class="macos-card-header">
        <el-button @click="goBack" :icon="ArrowLeft" circle class="back-button" />
        <el-icon v-if="headerIcon">
          <component :is="headerIcon" />
        </el-icon>
        <span>{{ title }}</span>
        <div class="macos-actions">
          <ActionButtons
            :actions="actions"
            @action="handleAction"
          />
          <slot name="actions" />
        </div>
      </div>

      <div class="macos-card-body">
        <!-- 主要内容 -->
        <div class="detail-content">
          <slot />
        </div>

        <!-- 信息区域 -->
        <div v-if="showInfo" class="info-section">
          <h3 class="section-title">
            <el-icon><InfoFilled /></el-icon>
            基本信息
          </h3>
          <el-descriptions :column="2" border class="macos-descriptions">
            <slot name="info" />
          </el-descriptions>
        </div>

        <!-- 附件区域 -->
        <div v-if="showAttachments" class="attachments-section">
          <h3 class="section-title">
            <el-icon><Paperclip /></el-icon>
            附件列表 (共{{ attachments.length }}个)
          </h3>
          <slot name="attachments" :attachments="attachments" />
        </div>

        <!-- 操作历史 -->
        <div v-if="showHistory" class="history-section">
          <h3 class="section-title">
            <el-icon><Clock /></el-icon>
            操作历史
          </h3>
          <el-timeline>
            <el-timeline-item
              v-for="item in history"
              :key="item.id"
              :timestamp="formatDate(item.created_at)"
              :type="item.type"
            >
              <div class="history-item">
                <div class="history-title">{{ item.title }}</div>
                <div class="history-content">{{ item.content }}</div>
                <div class="history-user">操作人：{{ item.user }}</div>
              </div>
            </el-timeline-item>
          </el-timeline>
        </div>

        <!-- 相关数据 -->
        <div v-if="showRelated" class="related-section">
          <h3 class="section-title">
            <el-icon><Connection /></el-icon>
            相关数据
          </h3>
          <slot name="related" />
        </div>

        <!-- 额外内容 -->
        <slot name="extra" />
      </div>
    </div>

    <!-- 编辑对话框 -->
    <FormDialog
      v-model="dialogVisible"
      :title="entityName"
      :form-data="formData"
      :rules="formRules"
      :loading="dialogLoading"
      :is-edit="true"
      @confirm="onSaveData"
      @cancel="onCloseDialog"
    >
      <template #form="{ formData }">
        <slot name="form" :formData="formData" />
      </template>
    </FormDialog>

    <!-- 图片预览模态框 -->
    <el-dialog
      v-model="imageModalVisible"
      title="图片预览"
      width="80%"
      :destroy-on-close="true"
      class="image-preview-dialog"
    >
      <div class="image-preview-container">
        <img
          v-if="currentImage"
          :src="currentImage.url"
          :alt="currentImage.name"
          class="preview-image-large"
        />
      </div>
    </el-dialog>

    <!-- PDF预览模态框 -->
    <el-dialog
      v-model="pdfModalVisible"
      title="PDF预览"
      width="90%"
      :destroy-on-close="true"
      class="pdf-preview-dialog"
    >
      <div class="pdf-preview-container">
        <iframe
          v-if="currentPdf"
          :src="currentPdf.url"
          class="pdf-preview-iframe"
        />
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowLeft, InfoFilled, Paperclip, Clock, Connection } from '@element-plus/icons-vue'
import ActionButtons from '@/components/base/ActionButtons.vue'
import FormDialog from '@/components/base/FormDialog.vue'
import { formatDate } from '@/utils/common'
import { useCRUD } from '@/composables/useCRUD'

const props = defineProps({
  id: {
    type: [String, Number],
    required: true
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
  actions: {
    type: Array,
    default: () => []
  },
  showInfo: {
    type: Boolean,
    default: true
  },
  showAttachments: {
    type: Boolean,
    default: false
  },
  showHistory: {
    type: Boolean,
    default: false
  },
  showRelated: {
    type: Boolean,
    default: false
  },
  defaultFormData: {
    type: Object,
    default: () => ({})
  },
  formRules: {
    type: Object,
    default: () => ({})
  }
})

const emit = defineEmits([
  'action',
  'save-data',
  'close-dialog',
  'data-loaded'
])

const router = useRouter()

// 数据
const data = ref({})
const loading = ref(false)
const attachments = ref([])
const history = ref([])

// 图片和PDF预览
const imageModalVisible = ref(false)
const pdfModalVisible = ref(false)
const currentImage = ref(null)
const currentPdf = ref(null)

// 使用CRUD功能
const {
  formData,
  formRules,
  dialogVisible,
  dialogLoading,
  saveData,
  closeDialog
} = useCRUD({
  apiService: props.apiService,
  entityName: props.entityName,
  defaultFormData: props.defaultFormData,
  validateRules: props.formRules
})

// 加载数据
const loadData = async () => {
  if (!props.apiService?.getItem) return

  try {
    loading.value = true
    const response = await props.apiService.getItem(props.id)
    data.value = response.data || response
    
    // 加载附件
    if (props.showAttachments && props.apiService.getAttachments) {
      const attachmentResponse = await props.apiService.getAttachments(props.id)
      attachments.value = attachmentResponse.data || attachmentResponse
    }
    
    // 加载历史
    if (props.showHistory && props.apiService.getHistory) {
      const historyResponse = await props.apiService.getHistory(props.id)
      history.value = historyResponse.data || historyResponse
    }
    
    emit('data-loaded', data.value)
  } catch (error) {
    console.error('加载数据失败:', error)
  } finally {
    loading.value = false
  }
}

// 返回上一页
const goBack = () => {
  router.go(-1)
}

// 处理操作按钮点击
const handleAction = (action) => {
  switch (action.key) {
    case 'edit':
      showEditDialog()
      break
    case 'delete':
      handleDelete()
      break
    case 'refresh':
      loadData()
      break
    default:
      emit('action', action, data.value)
  }
}

// 显示编辑对话框
const showEditDialog = () => {
  Object.assign(formData, data.value)
  dialogVisible.value = true
}

// 处理删除
const handleDelete = async () => {
  try {
    await props.apiService.delete(props.id)
    router.go(-1)
  } catch (error) {
    console.error('删除失败:', error)
  }
}

// 处理保存数据
const onSaveData = async (data) => {
  const result = await saveData()
  if (result) {
    await loadData() // 重新加载数据
    emit('save-data', data, result)
  }
}

// 处理关闭对话框
const onCloseDialog = () => {
  closeDialog()
  emit('close-dialog')
}

// 打开图片预览
const openImageModal = (image) => {
  currentImage.value = image
  imageModalVisible.value = true
}

// 打开PDF预览
const openPdfModal = (pdf) => {
  currentPdf.value = pdf
  pdfModalVisible.value = true
}

// 初始化
onMounted(() => {
  loadData()
})

// 暴露方法给父组件
defineExpose({
  loadData,
  showEditDialog,
  openImageModal,
  openPdfModal,
  data,
  loading,
  attachments,
  history
})
</script>

<style scoped>
.back-button {
  margin-right: 16px;
}

.detail-content {
  margin-bottom: 24px;
}

.info-section,
.attachments-section,
.history-section,
.related-section {
  margin-bottom: 24px;
}

.section-title {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-bottom: 16px;
  font-size: 16px;
  font-weight: 600;
  color: #303133;
}

.history-item {
  padding: 12px;
  background: #f8f9fa;
  border-radius: 8px;
  margin-bottom: 8px;
}

.history-title {
  font-weight: 600;
  margin-bottom: 4px;
}

.history-content {
  color: #606266;
  margin-bottom: 4px;
}

.history-user {
  font-size: 12px;
  color: #909399;
}

.image-preview-container {
  text-align: center;
}

.preview-image-large {
  max-width: 100%;
  max-height: 70vh;
  object-fit: contain;
}

.pdf-preview-container {
  height: 70vh;
}

.pdf-preview-iframe {
  width: 100%;
  height: 100%;
  border: none;
}
</style> 