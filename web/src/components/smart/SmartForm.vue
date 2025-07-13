<template>
  <el-form
    ref="formRef"
    :model="formData"
    :rules="rules"
    :label-width="labelWidth"
    :inline="inline"
    class="macos-form smart-form"
  >
    <template v-for="field in fields" :key="field.key">
      <el-form-item
        v-if="!field.hidden"
        :prop="field.key"
        :label="field.label"
        :required="field.required"
        :class="field.class"
      >
        <!-- 文本输入 -->
        <el-input
          v-if="field.type === 'text' || !field.type"
          v-model="formData[field.key]"
          :placeholder="field.placeholder"
          :disabled="field.disabled"
          :clearable="field.clearable !== false"
          :maxlength="field.maxlength"
          :show-word-limit="field.showWordLimit"
          :class="field.inputClass"
        />
        
        <!-- 密码输入 -->
        <el-input
          v-else-if="field.type === 'password'"
          v-model="formData[field.key]"
          type="password"
          :placeholder="field.placeholder"
          :disabled="field.disabled"
          :clearable="field.clearable !== false"
          :show-password="field.showPassword !== false"
          :class="field.inputClass"
        />
        
        <!-- 文本域 -->
        <el-input
          v-else-if="field.type === 'textarea'"
          v-model="formData[field.key]"
          type="textarea"
          :placeholder="field.placeholder"
          :disabled="field.disabled"
          :rows="field.rows || 3"
          :maxlength="field.maxlength"
          :show-word-limit="field.showWordLimit"
          :class="field.inputClass"
        />
        
        <!-- 数字输入 -->
        <el-input-number
          v-else-if="field.type === 'number'"
          v-model="formData[field.key]"
          :placeholder="field.placeholder"
          :disabled="field.disabled"
          :min="field.min"
          :max="field.max"
          :step="field.step"
          :precision="field.precision"
          :class="field.inputClass"
        />
        
        <!-- 下拉选择 -->
        <el-select
          v-else-if="field.type === 'select'"
          v-model="formData[field.key]"
          :placeholder="field.placeholder"
          :disabled="field.disabled"
          :clearable="field.clearable !== false"
          :multiple="field.multiple"
          :filterable="field.filterable"
          :class="field.inputClass"
        >
          <el-option
            v-for="option in field.options"
            :key="option.value"
            :label="option.label"
            :value="option.value"
            :disabled="option.disabled"
          />
        </el-select>
        
        <!-- 单选框组 -->
        <el-radio-group
          v-else-if="field.type === 'radio'"
          v-model="formData[field.key]"
          :disabled="field.disabled"
          :class="field.inputClass"
        >
          <el-radio
            v-for="option in field.options"
            :key="option.value"
            :label="option.value"
            :disabled="option.disabled"
          >
            {{ option.label }}
          </el-radio>
        </el-radio-group>
        
        <!-- 复选框组 -->
        <el-checkbox-group
          v-else-if="field.type === 'checkbox'"
          v-model="formData[field.key]"
          :disabled="field.disabled"
          :class="field.inputClass"
        >
          <el-checkbox
            v-for="option in field.options"
            :key="option.value"
            :label="option.value"
            :disabled="option.disabled"
          >
            {{ option.label }}
          </el-checkbox>
        </el-checkbox-group>
        
        <!-- 开关 -->
        <el-switch
          v-else-if="field.type === 'switch'"
          v-model="formData[field.key]"
          :disabled="field.disabled"
          :active-text="field.activeText"
          :inactive-text="field.inactiveText"
          :class="field.inputClass"
        />
        
        <!-- 日期选择 -->
        <el-date-picker
          v-else-if="field.type === 'date'"
          v-model="formData[field.key]"
          :type="field.dateType || 'date'"
          :placeholder="field.placeholder"
          :disabled="field.disabled"
          :clearable="field.clearable !== false"
          :format="field.format"
          :value-format="field.valueFormat"
          :class="field.inputClass"
        />
        
        <!-- 时间选择 -->
        <el-time-picker
          v-else-if="field.type === 'time'"
          v-model="formData[field.key]"
          :placeholder="field.placeholder"
          :disabled="field.disabled"
          :clearable="field.clearable !== false"
          :format="field.format"
          :value-format="field.valueFormat"
          :class="field.inputClass"
        />
        
        <!-- 文件上传 -->
        <el-upload
          v-else-if="field.type === 'upload'"
          :action="field.action"
          :disabled="field.disabled"
          :multiple="field.multiple"
          :accept="field.accept"
          :limit="field.limit"
          :file-list="formData[field.key]"
          :class="field.inputClass"
          @change="handleFileChange($event, field)"
        >
          <el-button type="primary" :icon="field.icon">
            {{ field.buttonText || '选择文件' }}
          </el-button>
          <template #tip>
            <div v-if="field.tip" class="el-upload__tip">
              {{ field.tip }}
            </div>
          </template>
        </el-upload>
        
        <!-- 自定义插槽 -->
        <slot
          v-else-if="field.type === 'slot'"
          :name="field.slot"
          :field="field"
          :formData="formData"
        />
        
        <!-- 帮助文本 -->
        <div v-if="field.help" class="field-help">
          {{ field.help }}
        </div>
      </el-form-item>
    </template>
    
    <!-- 表单按钮 -->
    <el-form-item v-if="showButtons" :class="buttonClass">
      <el-button v-if="showCancel" @click="handleCancel">
        {{ cancelText }}
      </el-button>
      <el-button
        type="primary"
        :loading="loading"
        @click="handleSubmit"
      >
        {{ submitText }}
      </el-button>
    </el-form-item>
  </el-form>
</template>

<script setup>
import { ref, watch } from 'vue'

const props = defineProps({
  formData: {
    type: Object,
    required: true
  },
  fields: {
    type: Array,
    required: true
  },
  rules: {
    type: Object,
    default: () => ({})
  },
  labelWidth: {
    type: String,
    default: '100px'
  },
  inline: {
    type: Boolean,
    default: false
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
  loading: {
    type: Boolean,
    default: false
  },
  buttonClass: {
    type: String,
    default: ''
  }
})

const emit = defineEmits(['submit', 'cancel', 'file-change'])

const formRef = ref()

const handleSubmit = async () => {
  try {
    await formRef.value.validate()
    emit('submit', props.formData)
  } catch (error) {
    console.error('表单验证失败:', error)
  }
}

const handleCancel = () => {
  emit('cancel')
}

const handleFileChange = (file, field) => {
  emit('file-change', file, field)
}

const validate = () => {
  return formRef.value.validate()
}

const resetFields = () => {
  formRef.value.resetFields()
}

const clearValidate = () => {
  formRef.value.clearValidate()
}

defineExpose({
  formRef,
  validate,
  resetFields,
  clearValidate
})
</script>

<style scoped>
.smart-form .field-help {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}
</style> 