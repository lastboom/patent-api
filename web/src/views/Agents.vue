<template>
  <div class="macos-page">
    <!-- 统计卡片 -->
    <el-row :gutter="20" style="margin-bottom: 24px;">
      <el-col :xs="24" :sm="12" :md="8" :lg="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><UserFilled /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.totalAgents || 0) }}</div>
          <div class="macos-stat-label">代理人总数</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="8" :lg="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Check /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.activeAgents || 0) }}</div>
          <div class="macos-stat-label">活跃代理人</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="8" :lg="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Medal /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.seniorAgents || 0) }}</div>
          <div class="macos-stat-label">高级代理人</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="8" :lg="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Plus /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.newAgents || 0) }}</div>
          <div class="macos-stat-label">本月新增</div>
        </div>
      </el-col>
    </el-row>

    <!-- 操作区域 -->
    <div class="macos-card" style="margin-bottom: 24px;">
      <div class="macos-card-header">
        <el-icon><UserFilled /></el-icon>
        代理人管理
        <div style="margin-left: auto; display: flex; gap: 12px;">
          <el-button type="primary" class="macos-button" @click="showAddDialog" :icon="Plus">
            新增代理人
          </el-button>
          <el-button class="macos-button" @click="refreshData" :icon="Refresh">
            刷新
          </el-button>
          <el-button class="macos-button" @click="exportData" :icon="Download">
            导出
          </el-button>
        </div>
      </div>
      
      <div class="macos-card-body">
        <!-- 搜索筛选区域 -->
        <el-form ref="searchForm" :model="searchParams" inline class="macos-form" style="margin-bottom: 20px;">
          <el-form-item label="搜索代理人">
            <el-input
              v-model="searchParams.query"
              placeholder="请输入代理人姓名或执业证号..."
              @keyup.enter="searchAgents"
              clearable
              style="width: 250px;"
            >
              <template #append>
                <el-button @click="searchAgents" :icon="Search" />
              </template>
            </el-input>
          </el-form-item>
          <el-form-item label="状态筛选">
            <el-select v-model="searchParams.status" placeholder="请选择状态" clearable style="width: 150px;">
              <el-option label="活跃" value="active" />
              <el-option label="停用" value="inactive" />
            </el-select>
          </el-form-item>
          <el-form-item label="级别筛选">
            <el-select v-model="searchParams.level" placeholder="请选择级别" clearable style="width: 150px;">
              <el-option label="初级" value="junior" />
              <el-option label="中级" value="intermediate" />
              <el-option label="高级" value="senior" />
            </el-select>
          </el-form-item>
        </el-form>

        <!-- 代理人列表表格 -->
        <el-table 
          :data="filteredAgents" 
          class="macos-table"
          v-loading="loading"
          element-loading-text="正在加载代理人数据..."
          stripe
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="55" />
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column prop="name" label="姓名" width="120" />
          <el-table-column prop="license_number" label="执业证号" width="150" />
          <el-table-column prop="phone" label="联系电话" width="130" />
          <el-table-column prop="email" label="邮箱" width="180" />
          <el-table-column prop="level" label="级别" width="100">
            <template #default="scope">
              <el-tag :type="getLevelTagType(scope.row.level)" class="macos-tag">
                {{ getLevelText(scope.row.level) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag :type="getStatusTagType(scope.row.status)" class="macos-tag">
                {{ getStatusText(scope.row.status) }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column prop="created_at" label="创建时间" width="180">
            <template #default="scope">
              {{ formatDate(scope.row.created_at) }}
            </template>
          </el-table-column>
          <el-table-column label="操作" width="200" fixed="right">
            <template #default="scope">
              <el-button size="small" class="macos-button" @click="viewAgent(scope.row)" :icon="View">
                查看
              </el-button>
              <el-button size="small" class="macos-button" @click="editAgent(scope.row)" :icon="Edit">
                编辑
              </el-button>
              <el-button size="small" type="danger" class="macos-button" @click="deleteAgent(scope.row)" :icon="Delete">
                删除
              </el-button>
            </template>
          </el-table-column>
        </el-table>

        <!-- 分页 -->
        <div class="macos-pagination">
          <el-pagination
            v-model:current-page="currentPage"
            v-model:page-size="pageSize"
            :page-sizes="[10, 20, 50, 100]"
            :total="total"
            layout="total, sizes, prev, pager, next, jumper"
            @size-change="handleSizeChange"
            @current-change="handleCurrentChange"
          />
        </div>
      </div>
    </div>

    <!-- 新增/编辑代理人对话框 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="600px"
      class="macos-dialog"
      @closed="resetForm"
    >
      <el-form
        ref="formRef"
        :model="formData"
        :rules="formRules"
        label-width="100px"
        class="macos-form"
      >
        <el-form-item label="姓名" prop="name">
          <el-input v-model="formData.name" placeholder="请输入代理人姓名" />
        </el-form-item>
        <el-form-item label="执业证号" prop="license_number">
          <el-input v-model="formData.license_number" placeholder="请输入执业证号" />
        </el-form-item>
        <el-form-item label="联系电话" prop="phone">
          <el-input v-model="formData.phone" placeholder="请输入联系电话" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="formData.email" placeholder="请输入邮箱地址" />
        </el-form-item>
        <el-form-item label="级别" prop="level">
          <el-select v-model="formData.level" placeholder="请选择级别">
            <el-option label="初级" value="junior" />
            <el-option label="中级" value="intermediate" />
            <el-option label="高级" value="senior" />
          </el-select>
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-select v-model="formData.status" placeholder="请选择状态">
            <el-option label="活跃" value="active" />
            <el-option label="停用" value="inactive" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注" prop="notes">
          <el-input 
            v-model="formData.notes" 
            type="textarea" 
            :rows="4"
            placeholder="请输入备注信息"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <div style="display: flex; justify-content: flex-end; gap: 12px;">
          <el-button class="macos-button" @click="dialogVisible = false">取消</el-button>
          <el-button type="primary" class="macos-button" @click="submitForm" :loading="submitting">
            {{ isEdit ? '更新' : '创建' }}
          </el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { agentApi } from '@/services/api'
import { 
  formatDate, 
  formatNumber, 
  getStatusTagType, 
  getStatusText, 
  getLevelTagType,
  getLevelText,
  confirmDelete, 
  showSuccess, 
  showError, 
  showInfo,
  isValidEmail,
  isValidPhone
} from '@/utils/common'
import { 
  Plus, 
  Refresh, 
  Download, 
  Search, 
  UserFilled, 
  Check,
  Medal,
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
const stats = ref({})
const currentPage = ref(1)
const pageSize = ref(20)

// 搜索参数
const searchParams = reactive({
  query: '',
  status: '',
  level: ''
})

// 分页
const pagination = reactive({
  page: 1,
  pageSize: 20
})

// 对话框
const dialogVisible = ref(false)
const viewDialogVisible = ref(false)
const selectedAgent = ref(null)
const isEdit = ref(false)

// 计算属性
const dialogTitle = computed(() => {
  return isEdit.value ? '编辑代理人' : '新增代理人'
})

// 表单
const formRef = ref()
const formData = reactive({
  name: '',
  license_number: '',
  phone: '',
  email: '',
  level: 'junior',
  status: 'active',
  notes: ''
})

const formRules = {
  name: [
    { required: true, message: '请输入代理人姓名', trigger: 'blur' }
  ],
  license_number: [
    { required: true, message: '请输入执业证号', trigger: 'blur' }
  ],
  phone: [
    { required: true, message: '请输入联系电话', trigger: 'blur' },
    { validator: (rule, value, callback) => {
      if (value && !isValidPhone(value)) {
        callback(new Error('请输入正确的手机号码'))
      } else {
        callback()
      }
    }, trigger: 'blur' }
  ],
  email: [
    { validator: (rule, value, callback) => {
      if (value && !isValidEmail(value)) {
        callback(new Error('请输入正确的邮箱地址'))
      } else {
        callback()
      }
    }, trigger: 'blur' }
  ]
}

// 获取代理人列表
const getAgents = async () => {
  loading.value = true
  try {
    const res = await agentApi.getAgents({
      page: pagination.page,
      pageSize: pagination.pageSize,
      search: searchParams.query
    })
    agents.value = res.data || []
    total.value = res.total || 0
    pagination.page = res.page || 1
    pagination.pageSize = res.pageSize || 20
  } catch (error) {
    console.error('获取代理人列表失败:', error)
    showError('获取代理人列表失败')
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
  showInfo('导出功能开发中...')
}

// 显示新增对话框
const showAddDialog = () => {
  isEdit.value = false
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
  isEdit.value = true
  Object.assign(formData, row)
  dialogVisible.value = true
}

// 删除代理人
const deleteAgent = async (row) => {
  try {
    await confirmDelete(row.name, '代理人')
    await agentApi.deleteAgent(row.id)
    showSuccess('删除成功')
    refreshData()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除代理人失败:', error)
      showError('删除代理人失败')
    }
  }
}

// 提交表单
const submitForm = async () => {
  if (!formRef.value) return
  
  try {
    await formRef.value.validate()
    submitting.value = true
    
    if (isEdit.value) {
      await agentApi.updateAgent(formData.id, formData)
      showSuccess('更新代理人成功')
    } else {
      await agentApi.createAgent(formData)
      showSuccess('新增代理人成功')
    }
    
    dialogVisible.value = false
    refreshData()
  } catch (error) {
    if (error.message) {
      console.error('提交表单失败:', error)
      showError('操作失败')
    }
  } finally {
    submitting.value = false
  }
}

// 重置表单
const resetForm = () => {
  Object.assign(formData, {
    name: '',
    license_number: '',
    phone: '',
    email: '',
    level: 'junior',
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

// 过滤代理人
const filteredAgents = computed(() => {
  let filtered = agents.value
  if (searchParams.query) {
    filtered = filtered.filter(agent => 
      (agent.name && agent.name.includes(searchParams.query)) || 
      (agent.license_number && agent.license_number.includes(searchParams.query))
    )
  }
  if (searchParams.status) {
    filtered = filtered.filter(agent => agent.status === searchParams.status)
  }
  if (searchParams.level) {
    filtered = filtered.filter(agent => agent.level === searchParams.level)
  }
  return filtered
})

// 初始化
onMounted(() => {
  getAgents()
  getStats()
})
</script>

<style scoped>
/* 这里只保留页面特有的样式，公共样式已经在 macos-common.css 中定义 */
</style> 