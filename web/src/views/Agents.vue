<template>
  <div class="agents">
    <!-- 头部操作栏 -->
    <el-card class="header-card">
      <div class="header-actions">
        <div class="left-actions">
          <el-button type="primary" @click="showAddDialog" :icon="Plus">
            新增代理人
          </el-button>
          <el-button @click="refreshData" :icon="Refresh">
            刷新
          </el-button>
          <el-button @click="exportData" :icon="Download">
            导出
          </el-button>
        </div>
        <div class="right-actions">
          <el-input
            v-model="searchQuery"
            placeholder="搜索代理人姓名..."
            @keyup.enter="searchAgents"
            clearable
            style="width: 300px"
          >
            <template #append>
              <el-button @click="searchAgents" :icon="Search" />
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
              <el-icon><UserFilled /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.totalAgents || 0 }}</h3>
              <p>代理人总数</p>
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
              <h3>{{ stats.activeCount || 0 }}</h3>
              <p>活跃代理人</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon certified">
              <el-icon><Medal /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.certifiedCount || 0 }}</h3>
              <p>持证代理人</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon cases">
              <el-icon><Document /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.totalCases || 0 }}</h3>
              <p>代理案件数</p>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 代理人列表 -->
    <el-card class="table-card">
      <template #header>
        <div class="card-header">
          <span>代理人列表</span>
          <el-tag type="info">共 {{ total }} 条记录</el-tag>
        </div>
      </template>

      <el-table 
        :data="agents" 
        v-loading="loading"
        stripe
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="agent_name" label="代理人姓名" min-width="120" />
        <el-table-column prop="agent_code" label="代理人代码" width="120" />
        <el-table-column prop="agency_name" label="所属机构" min-width="150" show-overflow-tooltip />
        <el-table-column prop="customer_relationships" label="客户关系" min-width="200" show-overflow-tooltip />
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">
            {{ formatDateTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column prop="updated_at" label="更新时间" width="160">
          <template #default="{ row }">
            {{ formatDateTime(row.updated_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button type="text" @click="viewAgent(row)" :icon="View" size="small">
              查看
            </el-button>
            <el-button type="text" @click="editAgent(row)" :icon="Edit" size="small">
              编辑
            </el-button>
            <el-button 
              type="text" 
              @click="deleteAgent(row)" 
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
      :title="dialogMode === 'add' ? '新增代理人' : '编辑代理人'"
      width="700px"
      @close="resetForm"
    >
      <el-form 
        ref="formRef" 
        :model="formData" 
        :rules="formRules" 
        label-width="120px"
      >
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="代理人姓名" prop="agent_name">
              <el-input v-model="formData.agent_name" placeholder="请输入代理人姓名" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="代理人代码" prop="agent_code">
              <el-input v-model="formData.agent_code" placeholder="请输入代理人代码" />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="联系电话" prop="phone">
              <el-input v-model="formData.phone" placeholder="请输入联系电话" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="邮箱" prop="email">
              <el-input v-model="formData.email" placeholder="请输入邮箱地址" />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="执业证号" prop="license_number">
              <el-input v-model="formData.license_number" placeholder="请输入执业证号" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="执业开始日期" prop="license_start_date">
              <el-date-picker
                v-model="formData.license_start_date"
                type="date"
                placeholder="选择执业开始日期"
                style="width: 100%"
              />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-form-item label="所属机构" prop="agency_name">
          <el-input v-model="formData.agency_name" placeholder="请输入所属机构名称" />
        </el-form-item>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="专业领域" prop="specialization">
              <el-select v-model="formData.specialization" placeholder="请选择专业领域" multiple>
                <el-option label="发明专利" value="invention" />
                <el-option label="实用新型" value="utility_model" />
                <el-option label="外观设计" value="design" />
                <el-option label="商标" value="trademark" />
                <el-option label="版权" value="copyright" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="状态" prop="status">
              <el-select v-model="formData.status" placeholder="请选择状态">
                <el-option label="活跃" value="active" />
                <el-option label="停用" value="inactive" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-form-item label="工作地址" prop="work_address">
          <el-input 
            v-model="formData.work_address" 
            type="textarea" 
            :rows="2"
            placeholder="请输入工作地址" 
          />
        </el-form-item>
        
        <el-form-item label="备注" prop="notes">
          <el-input 
            v-model="formData.notes" 
            type="textarea" 
            :rows="3"
            placeholder="请输入备注信息" 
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
    <el-dialog v-model="viewDialogVisible" title="代理人详情" width="700px">
      <div v-if="selectedAgent" class="agent-detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="代理人ID">{{ selectedAgent.id }}</el-descriptions-item>
          <el-descriptions-item label="代理人姓名">{{ selectedAgent.agent_name }}</el-descriptions-item>
          <el-descriptions-item label="代理人代码">{{ selectedAgent.agent_code }}</el-descriptions-item>
          <el-descriptions-item label="联系电话">{{ selectedAgent.phone }}</el-descriptions-item>
          <el-descriptions-item label="邮箱">{{ selectedAgent.email }}</el-descriptions-item>
          <el-descriptions-item label="执业证号">{{ selectedAgent.license_number }}</el-descriptions-item>
          <el-descriptions-item label="执业开始日期">{{ selectedAgent.license_start_date }}</el-descriptions-item>
          <el-descriptions-item label="所属机构">{{ selectedAgent.agency_name }}</el-descriptions-item>
          <el-descriptions-item label="专业领域" :span="2">
            <el-tag 
              v-for="field in getSpecializationArray(selectedAgent.specialization)" 
              :key="field"
              style="margin-right: 8px"
            >
              {{ getSpecializationText(field) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="selectedAgent.status === 'active' ? 'success' : 'info'">
              {{ selectedAgent.status === 'active' ? '活跃' : '停用' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="工作地址" :span="2">{{ selectedAgent.work_address || '未填写' }}</el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ selectedAgent.created_at }}</el-descriptions-item>
          <el-descriptions-item label="更新时间">{{ selectedAgent.updated_at }}</el-descriptions-item>
          <el-descriptions-item label="备注" :span="2">{{ selectedAgent.notes || '无' }}</el-descriptions-item>
        </el-descriptions>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { agentApi } from '@/services/api'
import { formatDateTime } from '@/utils/format'
import { 
  Plus, 
  Refresh, 
  Download, 
  Search, 
  UserFilled, 
  Check,
  Medal,
  Document,
  View,
  Edit,
  Delete
} from '@element-plus/icons-vue'

// 数据
const loading = ref(false)
const submitting = ref(false)
const agents = ref([])
const selectedRows = ref([])
const total = ref(0)
const searchQuery = ref('')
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
const selectedAgent = ref(null)

// 表单
const formRef = ref()
const formData = reactive({
  agent_name: '',
  agent_code: '',
  phone: '',
  email: '',
  license_number: '',
  license_start_date: '',
  agency_name: '',
  specialization: [],
  work_address: '',
  status: 'active',
  notes: ''
})

const formRules = {
  agent_name: [
    { required: true, message: '请输入代理人姓名', trigger: 'blur' }
  ],
  agent_code: [
    { required: true, message: '请输入代理人代码', trigger: 'blur' }
  ],
  phone: [
    { required: true, message: '请输入联系电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号码', trigger: 'blur' }
  ],
  email: [
    { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
  ],
  license_number: [
    { required: true, message: '请输入执业证号', trigger: 'blur' }
  ]
}

// 获取代理人列表
const getAgents = async () => {
  loading.value = true
  try {
    const res = await agentApi.getAgents({
      page: pagination.page,
      pageSize: pagination.pageSize,
      search: searchQuery.value
    })
    // 修正：后端返回的数据在 res.data，不是 res.data.list
    agents.value = res.data || []
    total.value = res.total || 0
    pagination.page = res.page || 1
    pagination.pageSize = res.pageSize || 20
  } catch (error) {
    console.error('获取代理人列表失败:', error)
    ElMessage.error('获取代理人列表失败')
    agents.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

// 获取统计信息
const getStats = async () => {
  try {
    const response = await agentApi.getAgentStats()
    stats.value = response.data || response
  } catch (error) {
    console.error('获取统计信息失败:', error)
  }
}

// 搜索代理人
const searchAgents = () => {
  pagination.page = 1
  getAgents()
}

// 刷新数据
const refreshData = () => {
  getAgents()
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

// 查看代理人
const viewAgent = (row) => {
  selectedAgent.value = row
  viewDialogVisible.value = true
}

// 编辑代理人
const editAgent = (row) => {
  dialogMode.value = 'edit'
  Object.assign(formData, {
    ...row,
    specialization: getSpecializationArray(row.specialization)
  })
  dialogVisible.value = true
}

// 删除代理人
const deleteAgent = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除代理人 "${row.agent_name}" 吗？`,
      '删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await agentApi.deleteAgent(row.id)
    ElMessage.success('删除成功')
    refreshData()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除代理人失败:', error)
      ElMessage.error('删除代理人失败')
    }
  }
}

// 提交表单
const submitForm = async () => {
  if (!formRef.value) return
  
  try {
    await formRef.value.validate()
    submitting.value = true
    
    // 处理专业领域数组
    const submitData = {
      ...formData,
      specialization: Array.isArray(formData.specialization) 
        ? formData.specialization.join(',') 
        : formData.specialization
    }
    
    if (dialogMode.value === 'add') {
      await agentApi.createAgent(submitData)
      ElMessage.success('新增代理人成功')
    } else {
      await agentApi.updateAgent(formData.id, submitData)
      ElMessage.success('更新代理人成功')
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
    agent_name: '',
    agent_code: '',
    phone: '',
    email: '',
    license_number: '',
    license_start_date: '',
    agency_name: '',
    specialization: [],
    work_address: '',
    status: 'active',
    notes: ''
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
  getAgents()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  getAgents()
}

// 获取专业领域数组
const getSpecializationArray = (specialization) => {
  if (!specialization) return []
  if (Array.isArray(specialization)) return specialization
  return specialization.split(',').filter(item => item.trim())
}

// 获取专业领域文本
const getSpecializationText = (field) => {
  const textMap = {
    'invention': '发明专利',
    'utility_model': '实用新型',
    'design': '外观设计',
    'trademark': '商标',
    'copyright': '版权'
  }
  return textMap[field] || field
}

// 初始化
onMounted(() => {
  getAgents()
  getStats()
})
</script>

<style scoped>
.agents {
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

.stat-icon.certified {
  background: linear-gradient(45deg, #e6a23c, #f7ba2a);
}

.stat-icon.cases {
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

.agent-detail {
  padding: 20px 0;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style> 