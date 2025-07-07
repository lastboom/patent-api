<template>
  <div class="customers">
    <!-- 头部操作栏 -->
    <el-card class="header-card">
      <div class="header-actions">
        <div class="left-actions">
          <el-button type="primary" @click="showAddDialog" :icon="Plus">
            新增客户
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
            placeholder="搜索客户名称..."
            @keyup.enter="searchCustomers"
            clearable
            style="width: 300px"
          >
            <template #append>
              <el-button @click="searchCustomers" :icon="Search" />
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
              <el-icon><User /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.totalCustomers || 0 }}</h3>
              <p>客户总数</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon company">
              <el-icon><OfficeBuilding /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.companyCount || 0 }}</h3>
              <p>企业客户</p>
            </div>
          </div>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card class="stat-card">
          <div class="stat-content">
            <div class="stat-icon individual">
              <el-icon><UserFilled /></el-icon>
            </div>
            <div class="stat-info">
              <h3>{{ stats.individualCount || 0 }}</h3>
              <p>个人客户</p>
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
              <p>活跃客户</p>
            </div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 客户列表 -->
    <el-card class="table-card">
      <template #header>
        <div class="card-header">
          <span>客户列表</span>
          <el-tag type="info">共 {{ total }} 条记录</el-tag>
        </div>
      </template>

      <el-table 
        :data="customers" 
        v-loading="loading"
        stripe
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column prop="customer_name" label="客户名称" min-width="150" />
        <el-table-column prop="customer_type" label="客户类型" width="120">
          <template #default="{ row }">
            <el-tag :type="getCustomerTypeTag(row.customer_type)">
              {{ getCustomerTypeText(row.customer_type) }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="contact_info" label="联系信息" min-width="200" show-overflow-tooltip />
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
            <el-button type="text" @click="viewCustomer(row)" :icon="View" size="small">
              查看
            </el-button>
            <el-button type="text" @click="editCustomer(row)" :icon="Edit" size="small">
              编辑
            </el-button>
            <el-button 
              type="text" 
              @click="deleteCustomer(row)" 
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
      :title="dialogMode === 'add' ? '新增客户' : '编辑客户'"
      width="600px"
      @close="resetForm"
    >
      <el-form 
        ref="formRef" 
        :model="formData" 
        :rules="formRules" 
        label-width="100px"
      >
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="客户名称" prop="customer_name">
              <el-input v-model="formData.customer_name" placeholder="请输入客户名称" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="客户类型" prop="customer_type">
              <el-select v-model="formData.customer_type" placeholder="请选择客户类型">
                <el-option label="企业" value="company" />
                <el-option label="个人" value="individual" />
                <el-option label="机构" value="institution" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="联系人" prop="contact_person">
              <el-input v-model="formData.contact_person" placeholder="请输入联系人" />
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="联系电话" prop="phone">
              <el-input v-model="formData.phone" placeholder="请输入联系电话" />
            </el-form-item>
          </el-col>
        </el-row>
        
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="formData.email" placeholder="请输入邮箱地址" />
        </el-form-item>
        
        <el-form-item label="地址" prop="address">
          <el-input 
            v-model="formData.address" 
            type="textarea" 
            :rows="3"
            placeholder="请输入详细地址" 
          />
        </el-form-item>
        
        <el-row :gutter="20">
          <el-col :span="12">
            <el-form-item label="状态" prop="status">
              <el-select v-model="formData.status" placeholder="请选择状态">
                <el-option label="活跃" value="active" />
                <el-option label="停用" value="inactive" />
              </el-select>
            </el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="信用等级" prop="credit_level">
              <el-select v-model="formData.credit_level" placeholder="请选择信用等级">
                <el-option label="A级" value="A" />
                <el-option label="B级" value="B" />
                <el-option label="C级" value="C" />
                <el-option label="D级" value="D" />
              </el-select>
            </el-form-item>
          </el-col>
        </el-row>
        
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
    <el-dialog v-model="viewDialogVisible" title="客户详情" width="600px">
      <div v-if="selectedCustomer" class="customer-detail">
        <el-descriptions :column="2" border>
          <el-descriptions-item label="客户ID">{{ selectedCustomer.id }}</el-descriptions-item>
          <el-descriptions-item label="客户名称">{{ selectedCustomer.customer_name }}</el-descriptions-item>
          <el-descriptions-item label="客户类型">
            <el-tag :type="getCustomerTypeTag(selectedCustomer.customer_type)">
              {{ getCustomerTypeText(selectedCustomer.customer_type) }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="联系人">{{ selectedCustomer.contact_person }}</el-descriptions-item>
          <el-descriptions-item label="联系电话">{{ selectedCustomer.phone }}</el-descriptions-item>
          <el-descriptions-item label="邮箱">{{ selectedCustomer.email }}</el-descriptions-item>
          <el-descriptions-item label="地址" :span="2">{{ selectedCustomer.address }}</el-descriptions-item>
          <el-descriptions-item label="状态">
            <el-tag :type="selectedCustomer.status === 'active' ? 'success' : 'info'">
              {{ selectedCustomer.status === 'active' ? '活跃' : '停用' }}
            </el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="信用等级">
            <el-tag>{{ selectedCustomer.credit_level || '未设置' }}</el-tag>
          </el-descriptions-item>
          <el-descriptions-item label="创建时间">{{ selectedCustomer.created_at }}</el-descriptions-item>
          <el-descriptions-item label="更新时间">{{ selectedCustomer.updated_at }}</el-descriptions-item>
          <el-descriptions-item label="备注" :span="2">{{ selectedCustomer.notes || '无' }}</el-descriptions-item>
        </el-descriptions>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { customerApi } from '@/services/api'
import { formatDateTime } from '@/utils/format'
import { 
  Plus, 
  Refresh, 
  Download, 
  Search, 
  User, 
  OfficeBuilding, 
  UserFilled, 
  Check,
  View,
  Edit,
  Delete
} from '@element-plus/icons-vue'

// 数据
const loading = ref(false)
const submitting = ref(false)
const customers = ref([])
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
const selectedCustomer = ref(null)

// 表单
const formRef = ref()
const formData = reactive({
  customer_name: '',
  customer_type: '',
  contact_person: '',
  phone: '',
  email: '',
  address: '',
  status: 'active',
  credit_level: '',
  notes: ''
})

const formRules = {
  customer_name: [
    { required: true, message: '请输入客户名称', trigger: 'blur' }
  ],
  customer_type: [
    { required: true, message: '请选择客户类型', trigger: 'change' }
  ],
  contact_person: [
    { required: true, message: '请输入联系人', trigger: 'blur' }
  ],
  phone: [
    { required: true, message: '请输入联系电话', trigger: 'blur' },
    { pattern: /^1[3-9]\d{9}$/, message: '请输入正确的手机号码', trigger: 'blur' }
  ],
  email: [
    { type: 'email', message: '请输入正确的邮箱地址', trigger: 'blur' }
  ]
}

// 获取客户列表
const getCustomers = async () => {
  loading.value = true
  try {
    const res = await customerApi.getCustomers({
      page: pagination.page,
      pageSize: pagination.pageSize,
      search: searchQuery.value
    })
    // 修正：后端返回的数据在 res.data，不是 res.data.list
    customers.value = res.data || []
    total.value = res.total || 0
    pagination.page = res.page || 1
    pagination.pageSize = res.pageSize || 20
  } catch (error) {
    console.error('获取客户列表失败:', error)
    ElMessage.error('获取客户列表失败')
    customers.value = []
    total.value = 0
  } finally {
    loading.value = false
  }
}

// 获取统计信息
const getStats = async () => {
  try {
    const response = await customerApi.getCustomerStats()
    stats.value = response.data || response
  } catch (error) {
    console.error('获取统计信息失败:', error)
  }
}

// 搜索客户
const searchCustomers = () => {
  pagination.page = 1
  getCustomers()
}

// 刷新数据
const refreshData = () => {
  getCustomers()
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

// 查看客户
const viewCustomer = (row) => {
  selectedCustomer.value = row
  viewDialogVisible.value = true
}

// 编辑客户
const editCustomer = (row) => {
  dialogMode.value = 'edit'
  Object.assign(formData, row)
  dialogVisible.value = true
}

// 删除客户
const deleteCustomer = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除客户 "${row.customer_name}" 吗？`,
      '删除确认',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    await customerApi.deleteCustomer(row.id)
    ElMessage.success('删除成功')
    refreshData()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除客户失败:', error)
      ElMessage.error('删除客户失败')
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
      await customerApi.createCustomer(formData)
      ElMessage.success('新增客户成功')
    } else {
      await customerApi.updateCustomer(formData.id, formData)
      ElMessage.success('更新客户成功')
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
    customer_name: '',
    customer_type: '',
    contact_person: '',
    phone: '',
    email: '',
    address: '',
    status: 'active',
    credit_level: '',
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
  getCustomers()
}

const handleCurrentChange = (page) => {
  pagination.page = page
  getCustomers()
}

// 获取客户类型标签
const getCustomerTypeTag = (type) => {
  const tagMap = {
    'company': 'primary',
    'individual': 'success',
    'institution': 'warning'
  }
  return tagMap[type] || 'info'
}

// 获取客户类型文本
const getCustomerTypeText = (type) => {
  const textMap = {
    'company': '企业',
    'individual': '个人',
    'institution': '机构'
  }
  return textMap[type] || type
}

// 初始化
onMounted(() => {
  getCustomers()
  getStats()
})
</script>

<style scoped>
.customers {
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

.stat-icon.company {
  background: linear-gradient(45deg, #67c23a, #85ce61);
}

.stat-icon.individual {
  background: linear-gradient(45deg, #e6a23c, #f7ba2a);
}

.stat-icon.active {
  background: linear-gradient(45deg, #67c23a, #95d475);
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

.customer-detail {
  padding: 20px 0;
}

.dialog-footer {
  display: flex;
  justify-content: flex-end;
  gap: 12px;
}
</style> 