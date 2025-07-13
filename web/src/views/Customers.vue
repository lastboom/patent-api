<template>
  <div class="macos-page">
    <!-- 统计卡片 -->
    <div class="macos-stats-grid">
      <div class="macos-stat-card">
        <div class="stat-icon">
          <el-icon><User /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.totalCustomers || 0 }}</div>
          <div class="stat-label">客户总数</div>
        </div>
      </div>
      <div class="macos-stat-card">
        <div class="stat-icon">
          <el-icon><Check /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.activeCustomers || 0 }}</div>
          <div class="stat-label">活跃客户</div>
        </div>
      </div>
      <div class="macos-stat-card">
        <div class="stat-icon">
          <el-icon><Warning /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.inactiveCustomers || 0 }}</div>
          <div class="stat-label">非活跃客户</div>
        </div>
      </div>
      <div class="macos-stat-card">
        <div class="stat-icon">
          <el-icon><Plus /></el-icon>
        </div>
        <div class="stat-content">
          <div class="stat-number">{{ stats.newCustomers || 0 }}</div>
          <div class="stat-label">本月新增</div>
        </div>
      </div>
    </div>

    <!-- 操作区域 -->
    <div class="macos-card">
      <div class="macos-card-header">
        <h3>客户管理</h3>
        <div class="macos-actions">
          <el-button class="macos-button primary" @click="showAddDialog" :icon="Plus">
            新增客户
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
        <div class="search-filters">
          <div class="search-group">
            <label>搜索客户：</label>
            <el-input
              v-model="searchQuery"
              placeholder="请输入客户名称或联系人..."
              @keyup.enter="searchCustomers"
              clearable
              class="macos-input"
            >
              <template #append>
                <el-button @click="searchCustomers" :icon="Search" />
              </template>
            </el-input>
          </div>
          <div class="search-group">
            <label>状态筛选：</label>
            <el-select v-model="statusFilter" placeholder="请选择状态" clearable class="macos-input">
              <el-option label="活跃" value="active" />
              <el-option label="非活跃" value="inactive" />
            </el-select>
          </div>
          <div class="search-group">
            <label>地区筛选：</label>
            <el-select v-model="regionFilter" placeholder="请选择地区" clearable class="macos-input">
              <el-option label="北京" value="beijing" />
              <el-option label="上海" value="shanghai" />
              <el-option label="深圳" value="shenzhen" />
              <el-option label="广州" value="guangzhou" />
            </el-select>
          </div>
        </div>

        <!-- 客户列表表格 -->
        <el-table 
          :data="filteredCustomers" 
          class="macos-table"
          v-loading="loading"
          element-loading-text="正在加载客户数据..."
          stripe
          @selection-change="handleSelectionChange"
        >
          <el-table-column type="selection" width="55" />
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column prop="name" label="客户名称" min-width="150" />
          <el-table-column prop="contact_person" label="联系人" width="120" />
          <el-table-column prop="phone" label="联系电话" width="130" />
          <el-table-column prop="email" label="邮箱" width="180" />
          <el-table-column prop="address" label="地址" min-width="200" />
          <el-table-column prop="status" label="状态" width="100">
            <template #default="scope">
              <el-tag :type="scope.row.status === 'active' ? 'success' : 'warning'" class="macos-tag">
                {{ scope.row.status === 'active' ? '活跃' : '非活跃' }}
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
              <div class="macos-actions">
                <el-button class="macos-button small" @click="viewCustomer(scope.row)" :icon="View">
                  查看
                </el-button>
                <el-button class="macos-button small" @click="editCustomer(scope.row)" :icon="Edit">
                  编辑
                </el-button>
                <el-button class="macos-button small danger" @click="deleteCustomer(scope.row)" :icon="Delete">
                  删除
                </el-button>
              </div>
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

    <!-- 新增/编辑客户对话框 -->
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
        <el-form-item label="客户名称" prop="name">
          <el-input v-model="formData.name" placeholder="请输入客户名称" class="macos-input" />
        </el-form-item>
        <el-form-item label="联系人" prop="contact_person">
          <el-input v-model="formData.contact_person" placeholder="请输入联系人姓名" class="macos-input" />
        </el-form-item>
        <el-form-item label="联系电话" prop="phone">
          <el-input v-model="formData.phone" placeholder="请输入联系电话" class="macos-input" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="formData.email" placeholder="请输入邮箱地址" class="macos-input" />
        </el-form-item>
        <el-form-item label="地址" prop="address">
          <el-input 
            v-model="formData.address" 
            type="textarea" 
            :rows="3"
            placeholder="请输入详细地址" 
            class="macos-input"
          />
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-select v-model="formData.status" placeholder="请选择状态" class="macos-input">
            <el-option label="活跃" value="active" />
            <el-option label="非活跃" value="inactive" />
          </el-select>
        </el-form-item>
        <el-form-item label="备注" prop="notes">
          <el-input 
            v-model="formData.notes" 
            type="textarea" 
            :rows="4"
            placeholder="请输入备注信息" 
            class="macos-input"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <div class="macos-actions">
          <el-button class="macos-button" @click="dialogVisible = false">取消</el-button>
          <el-button class="macos-button primary" @click="submitForm" :loading="submitting">
            {{ isEdit ? '更新' : '创建' }}
          </el-button>
        </div>
      </template>
    </el-dialog>

    <!-- 客户详情对话框 -->
    <el-dialog
      v-model="detailDialogVisible"
      title="客户详情"
      width="800px"
      class="macos-dialog"
    >
      <div class="customer-detail" v-if="selectedCustomer">
        <div class="detail-grid">
          <div class="detail-item">
            <label>客户名称：</label>
            <span>{{ selectedCustomer.name }}</span>
          </div>
          <div class="detail-item">
            <label>联系人：</label>
            <span>{{ selectedCustomer.contact_person }}</span>
          </div>
          <div class="detail-item">
            <label>联系电话：</label>
            <span>{{ selectedCustomer.phone }}</span>
          </div>
          <div class="detail-item">
            <label>邮箱：</label>
            <span>{{ selectedCustomer.email }}</span>
          </div>
          <div class="detail-item">
            <label>地址：</label>
            <span>{{ selectedCustomer.address }}</span>
          </div>
          <div class="detail-item">
            <label>状态：</label>
            <el-tag :type="selectedCustomer.status === 'active' ? 'success' : 'warning'" class="macos-tag">
              {{ selectedCustomer.status === 'active' ? '活跃' : '非活跃' }}
            </el-tag>
          </div>
          <div class="detail-item">
            <label>创建时间：</label>
            <span>{{ formatDate(selectedCustomer.created_at) }}</span>
          </div>
          <div class="detail-item">
            <label>更新时间：</label>
            <span>{{ formatDate(selectedCustomer.updated_at) }}</span>
          </div>
          <div class="detail-item full-width">
            <label>备注：</label>
            <span>{{ selectedCustomer.notes || '暂无备注' }}</span>
          </div>
        </div>
      </div>
      <template #footer>
        <div class="macos-actions">
          <el-button class="macos-button" @click="detailDialogVisible = false">关闭</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { customerApi } from '@/services/api'
import { formatDateTime } from '@/utils/format'

// 格式化日期
const formatDate = (date) => {
  if (!date) return '-'
  return new Date(date).toLocaleDateString('zh-CN')
}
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
  Delete,
  Warning
} from '@element-plus/icons-vue'

// 数据
const loading = ref(false)
const submitting = ref(false)
const customers = ref([])
const selectedRows = ref([])
const total = ref(0)
const searchQuery = ref('')
const statusFilter = ref('')
const regionFilter = ref('')
const currentPage = ref(1)
const pageSize = ref(20)

// 统计数据
const stats = ref({
  totalCustomers: 0,
  activeCustomers: 0,
  inactiveCustomers: 0,
  newCustomers: 0
})

// 对话框状态
const dialogVisible = ref(false)
const detailDialogVisible = ref(false)
const isEdit = ref(false)
const selectedCustomer = ref(null)

// 计算属性
const dialogTitle = computed(() => {
  return isEdit.value ? '编辑客户' : '新增客户'
})

const filteredCustomers = computed(() => {
  let result = customers.value
  
  if (searchQuery.value) {
    result = result.filter(customer => 
      customer.name?.toLowerCase().includes(searchQuery.value.toLowerCase()) ||
      customer.contact_person?.toLowerCase().includes(searchQuery.value.toLowerCase())
    )
  }
  
  if (statusFilter.value) {
    result = result.filter(customer => customer.status === statusFilter.value)
  }
  
  return result
})

// 分页
const pagination = reactive({
  page: 1,
  pageSize: 20
})

// 表单
const formRef = ref()
const formData = reactive({
  name: '',
  contact_person: '',
  phone: '',
  email: '',
  address: '',
  status: 'active',
  notes: ''
})

const formRules = {
  name: [
    { required: true, message: '请输入客户名称', trigger: 'blur' }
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
      page: currentPage.value,
      pageSize: pageSize.value,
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
  currentPage.value = 1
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
  isEdit.value = false
  resetForm()
  dialogVisible.value = true
}

// 查看客户
const viewCustomer = (row) => {
  selectedCustomer.value = row
  detailDialogVisible.value = true
}

// 编辑客户
const editCustomer = (row) => {
  isEdit.value = true
  Object.assign(formData, row)
  dialogVisible.value = true
}

// 删除客户
const deleteCustomer = async (row) => {
  try {
    await ElMessageBox.confirm(
      `确定要删除客户 "${row.name}" 吗？`,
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
    
    if (isEdit.value) {
      await customerApi.updateCustomer(formData.id, formData)
      ElMessage.success('更新客户成功')
    } else {
      await customerApi.createCustomer(formData)
      ElMessage.success('新增客户成功')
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
    name: '',
    contact_person: '',
    phone: '',
    email: '',
    address: '',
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
  pageSize.value = size
  currentPage.value = 1
  getCustomers()
}

const handleCurrentChange = (page) => {
  currentPage.value = page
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
/* macOS风格页面容器 */
.macos-page {
  min-height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 20px;
}

/* 统计卡片网格 */
.macos-stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
  margin-bottom: 30px;
}

/* 统计卡片 */
.macos-stat-card {
  background: rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  padding: 24px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
  display: flex;
  align-items: center;
  gap: 16px;
}

.macos-stat-card:hover {
  transform: translateY(-2px);
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.15);
}

.stat-icon {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24px;
  color: #fff;
  background: linear-gradient(45deg, #667eea, #764ba2);
  box-shadow: 0 4px 16px rgba(102, 126, 234, 0.3);
}

.stat-content {
  flex: 1;
}

.stat-number {
  font-size: 32px;
  font-weight: 700;
  color: #fff;
  margin-bottom: 4px;
}

.stat-label {
  font-size: 14px;
  color: rgba(255, 255, 255, 0.8);
  font-weight: 500;
}

/* 主要卡片 */
.macos-card {
  background: rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.1);
  overflow: hidden;
}

.macos-card-header {
  padding: 24px;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.macos-card-header h3 {
  margin: 0;
  font-size: 24px;
  font-weight: 600;
  color: #fff;
}

.macos-card-body {
  padding: 24px;
}

/* 操作按钮 */
.macos-actions {
  display: flex;
  gap: 12px;
  align-items: center;
}

.macos-button {
  padding: 8px 16px;
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.2);
  background: rgba(255, 255, 255, 0.1);
  color: #fff;
  font-weight: 500;
  transition: all 0.3s ease;
  backdrop-filter: blur(10px);
}

.macos-button:hover {
  background: rgba(255, 255, 255, 0.2);
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

.macos-button.primary {
  background: linear-gradient(45deg, #667eea, #764ba2);
  border-color: transparent;
}

.macos-button.primary:hover {
  background: linear-gradient(45deg, #5a6fd8, #6a4190);
}

.macos-button.danger {
  background: linear-gradient(45deg, #ff6b6b, #ee5a24);
  border-color: transparent;
}

.macos-button.danger:hover {
  background: linear-gradient(45deg, #ff5252, #d63031);
}

.macos-button.small {
  padding: 4px 8px;
  font-size: 12px;
}

/* 搜索筛选区域 */
.search-filters {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 20px;
  margin-bottom: 24px;
  padding: 20px;
  background: rgba(255, 255, 255, 0.05);
  border-radius: 12px;
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.search-group {
  display: flex;
  flex-direction: column;
  gap: 8px;
}

.search-group label {
  font-size: 14px;
  font-weight: 500;
  color: rgba(255, 255, 255, 0.9);
}

/* 输入框样式 */
.macos-input {
  --el-input-bg-color: rgba(255, 255, 255, 0.1);
  --el-input-border-color: rgba(255, 255, 255, 0.2);
  --el-input-hover-border-color: rgba(255, 255, 255, 0.4);
  --el-input-focus-border-color: #667eea;
  --el-input-text-color: #fff;
  --el-input-placeholder-color: rgba(255, 255, 255, 0.6);
}

.macos-input :deep(.el-input__wrapper) {
  background-color: rgba(255, 255, 255, 0.1);
  border-radius: 8px;
  backdrop-filter: blur(10px);
}

.macos-input :deep(.el-input__inner) {
  color: #fff;
}

.macos-input :deep(.el-input__inner::placeholder) {
  color: rgba(255, 255, 255, 0.6);
}

/* 表格样式 */
.macos-table {
  --el-table-bg-color: transparent;
  --el-table-tr-bg-color: rgba(255, 255, 255, 0.03);
  --el-table-header-bg-color: rgba(255, 255, 255, 0.1);
  --el-table-header-text-color: #fff;
  --el-table-text-color: rgba(255, 255, 255, 0.9);
  --el-table-border-color: rgba(255, 255, 255, 0.1);
  border-radius: 12px;
  overflow: hidden;
}

.macos-table :deep(.el-table__header-wrapper) {
  background: rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(10px);
}

.macos-table :deep(.el-table__body-wrapper) {
  background: rgba(255, 255, 255, 0.05);
}

.macos-table :deep(.el-table__row:hover) {
  background-color: rgba(255, 255, 255, 0.08) !important;
}

/* 标签样式 */
.macos-tag {
  --el-tag-bg-color: rgba(255, 255, 255, 0.1);
  --el-tag-border-color: rgba(255, 255, 255, 0.2);
  --el-tag-text-color: #fff;
  backdrop-filter: blur(10px);
  border-radius: 6px;
}

/* 分页样式 */
.macos-pagination {
  margin-top: 24px;
  display: flex;
  justify-content: center;
}

.macos-pagination :deep(.el-pagination) {
  --el-pagination-bg-color: rgba(255, 255, 255, 0.1);
  --el-pagination-text-color: #fff;
  --el-pagination-border-radius: 8px;
}

.macos-pagination :deep(.el-pagination .el-pager li) {
  background: rgba(255, 255, 255, 0.1);
  color: #fff;
  border-radius: 6px;
  margin: 0 2px;
  backdrop-filter: blur(10px);
}

.macos-pagination :deep(.el-pagination .el-pager li.is-active) {
  background: linear-gradient(45deg, #667eea, #764ba2);
}

/* 对话框样式 */
.macos-dialog :deep(.el-dialog) {
  background: rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  border: 1px solid rgba(255, 255, 255, 0.2);
}

.macos-dialog :deep(.el-dialog__header) {
  background: rgba(255, 255, 255, 0.1);
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  border-radius: 16px 16px 0 0;
}

.macos-dialog :deep(.el-dialog__title) {
  color: #fff;
  font-weight: 600;
}

.macos-dialog :deep(.el-dialog__body) {
  background: rgba(255, 255, 255, 0.05);
}

/* 表单样式 */
.macos-form :deep(.el-form-item__label) {
  color: rgba(255, 255, 255, 0.9);
  font-weight: 500;
}

.macos-form :deep(.el-textarea__inner) {
  background-color: rgba(255, 255, 255, 0.1);
  border-color: rgba(255, 255, 255, 0.2);
  color: #fff;
  border-radius: 8px;
  backdrop-filter: blur(10px);
}

.macos-form :deep(.el-textarea__inner::placeholder) {
  color: rgba(255, 255, 255, 0.6);
}

.macos-form :deep(.el-select .el-select__wrapper) {
  background-color: rgba(255, 255, 255, 0.1);
  border-color: rgba(255, 255, 255, 0.2);
  border-radius: 8px;
  backdrop-filter: blur(10px);
}

/* 客户详情样式 */
.customer-detail {
  padding: 20px 0;
}

.detail-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 16px;
}

.detail-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px;
  background: rgba(255, 255, 255, 0.05);
  border-radius: 8px;
  border: 1px solid rgba(255, 255, 255, 0.1);
}

.detail-item.full-width {
  grid-column: 1 / -1;
  flex-direction: column;
  align-items: flex-start;
}

.detail-item label {
  font-weight: 500;
  color: rgba(255, 255, 255, 0.8);
  min-width: 80px;
}

.detail-item span {
  color: #fff;
  flex: 1;
}

/* 响应式设计 */
@media (max-width: 768px) {
  .macos-page {
    padding: 12px;
  }
  
  .macos-stats-grid {
    grid-template-columns: 1fr;
    gap: 12px;
  }
  
  .macos-card-header {
    flex-direction: column;
    gap: 16px;
    align-items: flex-start;
  }
  
  .search-filters {
    grid-template-columns: 1fr;
    gap: 12px;
  }
  
  .macos-actions {
    flex-wrap: wrap;
  }
}
</style> 