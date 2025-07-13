<template>
  <div class="macos-page">
    <!-- 统计卡片 -->
    <el-row :gutter="20" style="margin-bottom: 24px;">
      <el-col :xs="24" :sm="12" :md="8" :lg="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><User /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.totalCustomers || 0) }}</div>
          <div class="macos-stat-label">客户总数</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="8" :lg="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Check /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.activeCustomers || 0) }}</div>
          <div class="macos-stat-label">活跃客户</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="8" :lg="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Warning /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.inactiveCustomers || 0) }}</div>
          <div class="macos-stat-label">非活跃客户</div>
        </div>
      </el-col>
      <el-col :xs="24" :sm="12" :md="8" :lg="6">
        <div class="macos-stat-card">
          <div class="macos-stat-icon">
            <el-icon><Plus /></el-icon>
          </div>
          <div class="macos-stat-number">{{ formatNumber(stats.newCustomers || 0) }}</div>
          <div class="macos-stat-label">本月新增</div>
        </div>
      </el-col>
    </el-row>

    <!-- 操作区域 -->
    <div class="macos-card" style="margin-bottom: 24px;">
      <div class="macos-card-header">
        <el-icon><User /></el-icon>
        客户管理
        <div style="margin-left: auto; display: flex; gap: 12px;">
          <el-button type="primary" class="macos-button" @click="showAddDialog" :icon="Plus">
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
        <el-form ref="searchForm" :model="searchParams" inline class="macos-form" style="margin-bottom: 20px;">
          <el-form-item label="搜索客户">
            <el-input
              v-model="searchParams.query"
              placeholder="请输入客户名称或联系人..."
              @keyup.enter="searchCustomers"
              clearable
              style="width: 250px;"
            >
              <template #append>
                <el-button @click="searchCustomers" :icon="Search" />
              </template>
            </el-input>
          </el-form-item>
          <el-form-item label="状态筛选">
            <el-select v-model="searchParams.status" placeholder="请选择状态" clearable style="width: 150px;">
              <el-option label="活跃" value="active" />
              <el-option label="非活跃" value="inactive" />
            </el-select>
          </el-form-item>
          <el-form-item label="地区筛选">
            <el-select v-model="searchParams.region" placeholder="请选择地区" clearable style="width: 150px;">
              <el-option label="北京" value="beijing" />
              <el-option label="上海" value="shanghai" />
              <el-option label="深圳" value="shenzhen" />
              <el-option label="广州" value="guangzhou" />
            </el-select>
          </el-form-item>
        </el-form>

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
              <el-button size="small" class="macos-button" @click="viewCustomer(scope.row)" :icon="View">
                查看
              </el-button>
              <el-button size="small" class="macos-button" @click="editCustomer(scope.row)" :icon="Edit">
                编辑
              </el-button>
              <el-button size="small" type="danger" class="macos-button" @click="deleteCustomer(scope.row)" :icon="Delete">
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
          <el-input v-model="formData.name" placeholder="请输入客户名称" />
        </el-form-item>
        <el-form-item label="联系人" prop="contact_person">
          <el-input v-model="formData.contact_person" placeholder="请输入联系人姓名" />
        </el-form-item>
        <el-form-item label="联系电话" prop="phone">
          <el-input v-model="formData.phone" placeholder="请输入联系电话" />
        </el-form-item>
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
        <el-form-item label="状态" prop="status">
          <el-select v-model="formData.status" placeholder="请选择状态">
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
            <el-tag :type="getStatusTagType(selectedCustomer.status)" class="macos-tag">
              {{ getStatusText(selectedCustomer.status) }}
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
        <div style="display: flex; justify-content: flex-end;">
          <el-button class="macos-button" @click="detailDialogVisible = false">关闭</el-button>
        </div>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { customerApi } from '@/services/api'
import { 
  formatDate, 
  formatNumber, 
  getStatusTagType, 
  getStatusText, 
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
  User, 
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
const currentPage = ref(1)
const pageSize = ref(20)

// 搜索参数
const searchParams = reactive({
  query: '',
  status: '',
  region: ''
})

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
  
  if (searchParams.query) {
    result = result.filter(customer => 
      customer.name?.toLowerCase().includes(searchParams.query.toLowerCase()) ||
      customer.contact_person?.toLowerCase().includes(searchParams.query.toLowerCase())
    )
  }
  
  if (searchParams.status) {
    result = result.filter(customer => customer.status === searchParams.status)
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

// 获取客户列表
const getCustomers = async () => {
  loading.value = true
  try {
    const res = await customerApi.getCustomers({
      page: currentPage.value,
      pageSize: pageSize.value,
      search: searchParams.query
    })
    customers.value = res.data || []
    total.value = res.total || 0
    pagination.page = res.page || 1
    pagination.pageSize = res.pageSize || 20
  } catch (error) {
    console.error('获取客户列表失败:', error)
    showError('获取客户列表失败')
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
  showInfo('导出功能开发中...')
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
    await confirmDelete(row.name, '客户')
    await customerApi.deleteCustomer(row.id)
    showSuccess('删除成功')
    refreshData()
  } catch (error) {
    if (error !== 'cancel') {
      console.error('删除客户失败:', error)
      showError('删除客户失败')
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
      showSuccess('更新客户成功')
    } else {
      await customerApi.createCustomer(formData)
      showSuccess('新增客户成功')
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

// 初始化
onMounted(() => {
  getCustomers()
  getStats()
})
</script>

<style scoped>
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
  border: 1px solid rgba(0, 0, 0, 0.05);
}

.detail-item.full-width {
  grid-column: 1 / -1;
  flex-direction: column;
  align-items: flex-start;
}

.detail-item label {
  font-weight: 500;
  color: #606266;
  min-width: 80px;
}

.detail-item span {
  color: #303133;
  flex: 1;
}
</style> 