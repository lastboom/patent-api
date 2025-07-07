<template>
  <div class="fee-rules">
    <!-- 头部操作栏 -->
    <el-card class="header-card">
      <div class="header-actions">
        <div class="left-actions">
          <el-button type="primary" @click="showAddDialog" :icon="Plus">
            新增规则
          </el-button>
          <el-button @click="refreshData" :icon="Refresh">
            刷新
          </el-button>
          <el-button @click="exportData" :icon="Download">
            导出
          </el-button>
          <el-button type="success" @click="getActiveRules" :icon="Check">
            查看有效规则
          </el-button>
        </div>
        <div class="right-actions">
          <el-select v-model="filterType" placeholder="筛选类型" style="width: 120px; margin-right: 10px">
            <el-option label="全部" value="" />
            <el-option label="发明专利" value="invention" />
            <el-option label="实用新型" value="utility_model" />
            <el-option label="外观设计" value="design" />
          </el-select>
          <el-input
            v-model="searchQuery"
            placeholder="搜索规则名称..."
            @keyup.enter="searchRules"
            clearable
            style="width: 250px"
          >
            <template #append>
              <el-button @click="searchRules" :icon="Search" />
            </template>
          </el-input>
        </div>
      </div>
    </el-card>

    <!-- 统计卡片 -->
    <el-row :gutter="20" class="stats-row">
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon total">
              <el-icon><Setting /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.totalRules || 0 }}</h3>
              <p>规则总数</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon active">
              <el-icon><Check /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.activeRules || 0 }}</h3>
              <p>有效规则</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon invention">
              <el-icon><Document /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.inventionRules || 0 }}</h3>
              <p>发明专利规则</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon utility">
              <el-icon><Tools /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.utilityRules || 0 }}</h3>
              <p>实用新型规则</p>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 费用规则列表 -->
    <el-card class="table-card">
      <template #header>
        <div class="card-header">
          <span>费用计算规则列表</span>
          <el-tag type="info">共 {{ total }} 条记录</el-tag>
        </div>
      </template>

      <el-table 
        :data="feeRules" 
        v-loading="loading"
        stripe
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="rule_name" label="规则名称" min-width="150" />
        <el-table-column prop="patent_type" label="专利类型" width="120">
          <template #default="{ row }">
            <el-tag :type="getPatentTypeTag(row.patent_type)">
              {{ getPatentTypeText(row.patent_type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="fee_type" label="费用类型" width="120">
          <template #default="{ row }">
            <el-tag type="primary">{{ getFeeTypeText(row.fee_type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="fee_amount" label="基础费用" width="100">
          <template #default="{ row }">
            ¥{{ (row.fee_amount || 0).toFixed(2) }}
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="is_active" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.is_active ? 'success' : 'info'">
              {{ row.is_active ? '有效' : '无效' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="text" @click="viewRule(row)" :icon="View" size="small">
              查看
            </el-button>
            <el-button type="text" @click="editRule(row)" :icon="Edit" size="small">
              编辑
            </el-button>
            <el-button 
              type="text" 
              @click="deleteRule(row)" 
              :icon="Delete" 
              size="small"
              style="color: #f56c6c"
            >
              删除
            </el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <div class="pagination">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :page-sizes="[10, 20, 50, 100]"
          :total="total"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSizeChange"
          @current-change="handleCurrentChange"
        />
      </div>
    </el-card>

    <!-- 新增/编辑对话框 -->
    <el-dialog 
      v-model="dialogVisible" 
      :title="dialogMode === 'add' ? '新增费用规则' : '编辑费用规则'"
      width="700px"
      @close="resetForm"
    >
      <el-form 
        ref="formRef" 
        :model="formData" 
        :rules="formRules" 
        label-width="120px"
      >
        <el-form-item label="规则名称" prop="rule_name">
          <el-input v-model="formData.rule_name" placeholder="请输入规则名称" />
        </el-form-item>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="专利类型" prop="patent_type">
              <el-select v-model="formData.patent_type" placeholder="请选择专利类型">
                <el-option label="发明专利" value="invention" />
                <el-option label="实用新型" value="utility_model" />
                <el-option label="外观设计" value="design" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="费用类型" prop="fee_type">
              <el-select v-model="formData.fee_type" placeholder="请选择费用类型">
                <el-option label="申请费" value="application" />
                <el-option label="实质审查费" value="examination" />
                <el-option label="年费" value="annual" />
                <el-option label="印花税" value="stamp" />
                <el-option label="登记费" value="registration" />
                <el-option label="公告费" value="publication" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="基础费用" prop="fee_amount">
              <el-input-number 
                v-model="formData.fee_amount" 
                :min="0" 
                :precision="2"
                placeholder="请输入基础费用"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="生效日期" prop="effective_date">
              <el-date-picker
                v-model="formData.effective_date"
                type="date"
                placeholder="选择生效日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="失效日期" prop="expiry_date">
              <el-date-picker
                v-model="formData.expiry_date"
                type="date"
                placeholder="选择失效日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="是否有效" prop="is_active">
              <el-switch v-model="formData.is_active" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="优先级" prop="priority">
              <el-input-number 
                v-model="formData.priority" 
                :min="1" 
                :max="100"
                placeholder="请输入优先级"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-form-item label="规则描述" prop="description">
          <el-input 
            v-model="formData.description" 
            type="textarea" 
            :rows="3"
            placeholder="请输入规则描述" 
          />
        </el-form-item>
        
        <el-form-item label="计算公式" prop="formula">
          <el-input 
            v-model="formData.formula" 
            type="textarea" 
            :rows="2"
            placeholder="请输入计算公式（可选）" 
          />
        </el-form-item>
      </el-form>
      
      <template #footer>
        <span class="dialog-footer">
          <el-button @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" @click="submitForm" :loading="submitting">
            {{ dialogMode === 'add' ? '新增' : '更新' }}
          </el-button>
        </span>
      </template>
    </el-dialog>

    <!-- 查看详情对话框 -->
    <el-dialog v-model="viewDialogVisible" title="费用规则详情" width="700px">
      <div v-if="selectedRule" class="rule-detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="规则ID">{{ selectedRule.id }}</el-descriptions-item>
          <el-descriptions-item label="规则名称">{{ selectedRule.rule_name }}</el-descriptions-item>
          <el-descriptions-item label="专利类型">
            <el-tag :type="getPatentTypeTag(selectedRule.patent_type)">
              {{ getPatentTypeText(selectedRule.patent_type) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="费用类型">
            <el-tag type="primary">{{ getFeeTypeText(selectedRule.fee_type) }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="基础费用">¥{{ (selectedRule.fee_amount || 0).toFixed(2) }}</el-descriptions-item>
          <el-descriptions-item label="生效日期">{{ selectedRule.effective_date }}</el-descriptions-item>
          <el-descriptions-item label="失效日期">{{ selectedRule.expiry_date || '永久有效' }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="selectedRule.is_active ? 'success' : 'info'">
              {{ selectedRule.is_active ? '有效' : '无效' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="优先级">{{ selectedRule.priority || 1 }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ selectedRule.created_at }}</el-descriptions-item>
          <el-descriptions-item label="更新时间">{{ selectedRule.updated_at }}</el-descriptions-item>
          <el-descriptions-item label="规则描述" :span="2">{{ selectedRule.description || '无' }}</el-descriptions-item>
          <el-descriptions-item label="计算公式" :span="2">{{ selectedRule.formula || '无' }}</el-descriptions-item>
        </el-descriptions>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { feeRuleApi } from '@/services/api'
import { formatDateTime } from '@/utils/format'
import { 
  Plus, 
  Refresh, 
  Download, 
  Search, 
  Check,
  Setting,
  Document,
  Tools,
  View,
  Edit,
  Delete
} from '@element-plus/icons-vue'

// 数据
const loading = ref(false)
const submitting = ref(false)
const feeRules = ref([])
const selectedRows = ref([])
const total = ref(0)
const searchQuery = ref('')
const filterType = ref('')
const stats = ref({})

// 分页
const pagination = reactive({
  page: 1,
  pageSize: 20
})

// 对话框
const dialogVisible = ref(false)
const viewDialogVisible = ref(false)
const dialogMode = ref('add') // add | edit
const selectedRule = ref(null)

// 表单
const formRef = ref()
const formData = reactive({
  rule_name: '',
  patent_type: '',
  fee_type: '',
  fee_amount: 0,
  effective_date: '',
  expiry_date: '',
  is_active: true,
  priority: 1,
  description: '',
  formula: ''
})

const formRules = {
  rule_name: [
    { required: true, message: '请输入规则名称', trigger: 'blur' }
  ],
  patent_type: [
    { required: true, message: '请选择专利类型', trigger: 'change' }
  ],
  fee_type: [
    { required: true, message: '请选择费用类型', trigger: 'change' }
  ],
  fee_amount: [
    { required: true, message: '请输入基础费用', trigger: 'blur' }
  ],
  effective_date: [
    { required: true, message: '请选择生效日期', trigger: 'change' }
  ]
}

// 获取费用规则列表
const getFeeRules = async () => {
  loading.value = true
  try {
    const params = {
      page: pagination.page,
      pageSize: pagination.pageSize
    }
    if (searchQuery.value) {
      params.search = searchQuery.value
    }
    if (filterType.value) {
      params.patent_type = filterType.value
    }
    
    const response = await feeRuleApi.getFeeRules(params)
    feeRules.value = response.data?.items || response.items || []
    total.value = response.data?.total || response.total || 0
  } catch (error) {
    console.error('获取费用规则列表失败:', error)
    ElMessage.error('获取费用规则列表失败')
  } finally {
    loading.value = false
  }
}

// 获取统计信息
const getStats = async () => {
  try {
    const response = await feeRuleApi.getFeeRuleStats()
    stats.value = response.data || response
  } catch (error) {
    console.error('获取统计信息失败:', error)
  }
}

// 获取有效规则
const getActiveRules = async () => {
  try {
    const response = await feeRuleApi.getActiveFeeRules({
      page: 1,
      pageSize: 100
    })
    const activeRules = response.data?.items || response.items || []
    
    ElMessage.success(`当前有 ${activeRules.length} 条有效规则`)
    // 可以在这里显示有效规则的详细信息
  } catch (error) {
    console.error('获取有效规则失败:', error)
    ElMessage.error('获取有效规则失败')
  }
}

// 搜索费用规则
const searchRules = () => {
  pagination.page = 1
  getFeeRules()
}

// 刷新数据
const refreshData = () => {
  getFeeRules()
  getStats()
}

// 导出数据
const exportData = () => {
  ElMessage.info('导出功能开发中...')
}

// 显示新增对话框
const showAddDialog = () => {
  dialogMode.value = 'add'
  resetForm()
  dialogVisible.value = true
}

// 查看费用规则
const viewRule = (row) => {
  selectedRule.value = row
  viewDialogVisible.value = true
}

// 编辑费用规则
const editRule = (row) => {
  dialogMode.value = 'edit'
  Object.assign(formData, row)
  dialogVisible.value = true
}

// 删除费用规则
const deleteRule = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除规则 "${row.rule_name}" 吗？`,
      '删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await feeRuleApi.deleteFeeRule(row.id)
    ElMessage.success('删除成功')
    refreshData()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除费用规则失败:', error)
      ElMessage.error('删除费用规则失败')
    }
  }
}

// 提交表单
const submitForm = async () => {
  if (!formRef.value) return
  
  try {
    await formRef.value.validate()
    submitting.value = true
    
    if (dialogMode.value === 'add') {
      await feeRuleApi.createFeeRule(formData)
      ElMessage.success('新增费用规则成功')
    } else {
      await feeRuleApi.updateFeeRule(formData.id, formData)
      ElMessage.success('更新费用规则成功')
    }
    
    dialogVisible.value = false
    refreshData()
  } catch (error) {
    if (error.message) {
      console.error('提交表单失败:', error)
      ElMessage.error('操作失败')
    }
  } finally {
    submitting.value = false
  }
}

// 重置表单
const resetForm = () => {
  Object.assign(formData, {
    rule_name: '',
    patent_type: '',
    fee_type: '',
    fee_amount: 0,
    effective_date: '',
    expiry_date: '',
    is_active: true,
    priority: 1,
    description: '',
    formula: ''
  })
  formRef.value?.clearValidate()
}

// 选择变化
const handleSelectionChange = (selection) => {
  selectedRows.value = selection
}

// 分页变化
const handleSizeChange = (size) => {
  pagination.pageSize = size
  pagination.page = 1
  getFeeRules()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  getFeeRules()
}

// 获取专利类型标签
const getPatentTypeTag = (type) => {
  const tagMap = {
    'invention': 'primary',
    'utility_model': 'success',
    'design': 'warning'
  }
  return tagMap[type] || 'info'
}

// 获取专利类型文本
const getPatentTypeText = (type) => {
  const textMap = {
    'invention': '发明专利',
    'utility_model': '实用新型',
    'design': '外观设计'
  }
  return textMap[type] || type
}

// 获取费用类型文本
const getFeeTypeText = (type) => {
  const textMap = {
    'application': '申请费',
    'examination': '实质审查费',
    'annual': '年费',
    'stamp': '印花税',
    'registration': '登记费',
    'publication': '公告费'
  }
  return textMap[type] || type
}

// 初始化
onMounted(() => {
  getFeeRules()
  getStats()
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