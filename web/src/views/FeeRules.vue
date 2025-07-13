<template>
  <ListPageTemplate
    title="费用规则管理"
    :header-icon="Setting"
    entity-name="费用规则"
    :api-service="feeRulesApi"
    :columns="columns"
    :search-filters="searchFilters"
    :default-form-data="defaultFormData"
    :form-rules="formRules"
    :actions="actions"
  >
    <!-- 统计卡片 -->
    <template #stats>
      <StatCard
        :icon="Setting"
        :value="stats.totalRules"
        label="规则总数"
        type="default"
      />
      <StatCard
        :icon="Check"
        :value="stats.activeRules"
        label="有效规则"
        type="success"
      />
      <StatCard
        :icon="Document"
        :value="stats.inventionRules"
        label="发明专利规则"
        type="primary"
      />
      <StatCard
        :icon="Tools"
        :value="stats.utilityRules"
        label="实用新型规则"
        type="info"
      />
    </template>

    <!-- 表单字段 -->
    <template #form="{ formData }">
      <el-form-item label="规则名称" prop="name">
        <el-input v-model="formData.name" placeholder="请输入规则名称" />
      </el-form-item>
      <el-form-item label="专利类型" prop="patent_type">
        <el-select v-model="formData.patent_type" placeholder="请选择专利类型">
          <el-option label="发明专利" value="invention" />
          <el-option label="实用新型" value="utility_model" />
          <el-option label="外观设计" value="design" />
        </el-select>
      </el-form-item>
      <el-form-item label="费用类型" prop="fee_type">
        <el-input v-model="formData.fee_type" placeholder="请输入费用类型" />
      </el-form-item>
      <el-form-item label="费用金额" prop="amount">
        <el-input-number
          v-model="formData.amount"
          :min="0"
          :precision="2"
          placeholder="请输入费用金额"
        />
      </el-form-item>
      <el-form-item label="生效日期" prop="effective_date">
        <el-date-picker
          v-model="formData.effective_date"
          type="date"
          placeholder="请选择生效日期"
          value-format="YYYY-MM-DD"
        />
      </el-form-item>
      <el-form-item label="失效日期" prop="expiry_date">
        <el-date-picker
          v-model="formData.expiry_date"
          type="date"
          placeholder="请选择失效日期"
          value-format="YYYY-MM-DD"
        />
      </el-form-item>
      <el-form-item label="状态" prop="status">
        <el-radio-group v-model="formData.status">
          <el-radio label="active">有效</el-radio>
          <el-radio label="inactive">无效</el-radio>
        </el-radio-group>
      </el-form-item>
      <el-form-item label="备注" prop="notes">
        <el-input
          v-model="formData.notes"
          type="textarea"
          :rows="3"
          placeholder="请输入备注"
        />
      </el-form-item>
    </template>
  </ListPageTemplate>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { Setting, Check, Document, Tools, Plus, Refresh, Download } from '@element-plus/icons-vue'
import ListPageTemplate from '@/templates/ListPageTemplate.vue'
import StatCard from '@/components/base/StatCard.vue'
import { feeRulesApi } from '@/services/api'
import { formatDate, formatNumber } from '@/utils/common'

// 统计数据
const stats = ref({
  totalRules: 0,
  activeRules: 0,
  inventionRules: 0,
  utilityRules: 0
})

// 表格列配置
const columns = [
  {
    type: 'selection',
    width: 55
  },
  {
    prop: 'name',
    label: '规则名称',
    width: 200,
    showOverflowTooltip: true
  },
  {
    prop: 'patent_type',
    label: '专利类型',
    width: 120,
    formatter: (value) => {
      const typeMap = {
        'invention': '发明专利',
        'utility_model': '实用新型',
        'design': '外观设计'
      }
      return typeMap[value] || value
    }
  },
  {
    prop: 'fee_type',
    label: '费用类型',
    width: 120
  },
  {
    prop: 'amount',
    label: '费用金额',
    width: 120,
    formatter: (value) => `¥${formatNumber(value)}`
  },
  {
    prop: 'effective_date',
    label: '生效日期',
    width: 120,
    formatter: (value) => formatDate(value)
  },
  {
    prop: 'expiry_date',
    label: '失效日期',
    width: 120,
    formatter: (value) => formatDate(value)
  },
  {
    prop: 'status',
    label: '状态',
    width: 100,
    type: 'tag',
    tagMap: [
      { value: 'active', label: '有效', type: 'success' },
      { value: 'inactive', label: '无效', type: 'danger' }
    ]
  },
  {
    prop: 'created_at',
    label: '创建时间',
    width: 150,
    formatter: (value) => formatDate(value)
  },
  {
    label: '操作',
    type: 'actions',
    width: 150,
    actions: [
      {
        key: 'edit',
        label: '编辑',
        type: 'primary',
        size: 'small'
      },
      {
        key: 'delete',
        label: '删除',
        type: 'danger',
        size: 'small'
      }
    ]
  }
]

// 搜索筛选配置
const searchFilters = [
  {
    key: 'patent_type',
    label: '专利类型',
    type: 'select',
    placeholder: '请选择专利类型',
    options: [
      { value: '', label: '全部' },
      { value: 'invention', label: '发明专利' },
      { value: 'utility_model', label: '实用新型' },
      { value: 'design', label: '外观设计' }
    ]
  },
  {
    key: 'status',
    label: '状态',
    type: 'select',
    placeholder: '请选择状态',
    options: [
      { value: '', label: '全部' },
      { value: 'active', label: '有效' },
      { value: 'inactive', label: '无效' }
    ]
  },
  {
    key: 'date_range',
    label: '生效日期',
    type: 'daterange',
    placeholder: '请选择日期范围',
    valueFormat: 'YYYY-MM-DD',
    advanced: true
  }
]

// 表单数据
const defaultFormData = {
  name: '',
  patent_type: '',
  fee_type: '',
  amount: 0,
  effective_date: '',
  expiry_date: '',
  status: 'active',
  notes: ''
}

// 表单验证规则
const formRules = {
  name: [
    { required: true, message: '请输入规则名称', trigger: 'blur' },
    { min: 2, max: 100, message: '规则名称长度在 2 到 100 个字符', trigger: 'blur' }
  ],
  patent_type: [
    { required: true, message: '请选择专利类型', trigger: 'change' }
  ],
  fee_type: [
    { required: true, message: '请输入费用类型', trigger: 'blur' }
  ],
  amount: [
    { required: true, message: '请输入费用金额', trigger: 'blur' },
    { type: 'number', min: 0, message: '费用金额必须大于等于0', trigger: 'blur' }
  ],
  effective_date: [
    { required: true, message: '请选择生效日期', trigger: 'change' }
  ],
  status: [
    { required: true, message: '请选择状态', trigger: 'change' }
  ]
}

// 操作按钮配置
const actions = [
  {
    key: 'add',
    label: '新增规则',
    type: 'primary',
    icon: Plus
  },
  {
    key: 'refresh',
    label: '刷新',
    icon: Refresh
  },
  {
    key: 'export',
    label: '导出',
    icon: Download
  }
]

// 加载统计数据
const loadStats = async () => {
  try {
    const response = await feeRulesApi.getStats()
    stats.value = response.data || response
  } catch (error) {
    console.error('加载统计数据失败:', error)
  }
}

// 初始化
onMounted(() => {
  loadStats()
})
</script>

<style scoped>
.fee-rules {
  padding: 0;
}

.header-card {
  margin-bottom: 20px;
}

.header-actions {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.left-actions {
  display: flex;
  gap: 12px;
}

.right-actions {
  display: flex;
  align-items: center;
  gap: 12px;
}

.stats-row {
  margin-bottom: 20px;
}

.stat-card {
  height: 120px;
}

.stat-content {
  display: flex;
  align-items: center;
  height: 100%;
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-right: 20px;
  font-size: 24px;
  color: #fff;
}

.stat-icon.total {
  background: linear-gradient(45deg, #409eff, #66d9ef);
}

.stat-icon.active {
  background: linear-gradient(45deg, #67c23a, #95d475);
}

.stat-icon.invention {
  background: linear-gradient(45deg, #e6a23c, #f7ba2a);
}

.stat-icon.utility {
  background: linear-gradient(45deg, #f56c6c, #ff7875);
}

.stat-info h3 {
  margin: 0 0 8px 0;
  font-size: 28px;
  font-weight: bold;
  color: #303133;
}

.stat-info p {
  margin: 0;
  color: #606266;
  font-size: 14px;
}

.table-card {
  margin-bottom: 20px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.pagination {
  margin-top: 20px;
  text-align: right;
}

.rule-detail {
  padding: 20px 0;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style> 