# 统一组件系统使用指南

## 概述

本项目已经完成了全面的组件化重构，提供了一套完整的统一组件系统，包括基础组件、智能组件、页面模板和组合式函数，大大简化了页面开发流程。

## 组件架构

### 1. 基础组件 (`/components/base/`)

#### PageContainer
页面容器组件，提供统一的页面布局结构。

```vue
<template>
  <PageContainer
    title="页面标题"
    :header-icon="SomeIcon"
    :show-stats="true"
    :show-search="true"
  >
    <template #banner>横幅内容</template>
    <template #stats>统计卡片</template>
    <template #actions>操作按钮</template>
    <template #search>搜索区域</template>
    <template #extra>额外内容</template>
    <!-- 主要内容 -->
  </PageContainer>
</template>
```

#### StatCard
统计卡片组件，显示数据统计信息。

```vue
<StatCard
  :icon="DocumentIcon"
  :value="1234"
  label="总数量"
  type="primary"
  :show-trend="true"
  trend-type="up"
  trend-value="+12%"
/>
```

#### SearchSection
搜索区域组件，提供搜索和筛选功能。

```vue
<SearchSection
  search-placeholder="请输入关键词..."
  :show-search-input="true"
  :default-search-form="defaultForm"
  @search="handleSearch"
  @reset="handleReset"
>
  <template #filters="{ searchForm }">
    <!-- 自定义筛选器 -->
  </template>
</SearchSection>
```

#### TableContainer
表格容器组件，包含表格和分页功能。

```vue
<TableContainer
  :data="tableData"
  :loading="loading"
  :show-pagination="true"
  :total="total"
  :current-page="currentPage"
  :page-size="pageSize"
  @selection-change="handleSelectionChange"
  @page-change="handlePageChange"
>
  <!-- 表格列定义 -->
</TableContainer>
```

#### ActionButtons
操作按钮组组件，统一管理操作按钮。

```vue
<ActionButtons
  :actions="actions"
  size="default"
  :vertical="false"
  @action="handleAction"
/>
```

#### FormDialog
表单对话框组件，用于新增和编辑数据。

```vue
<FormDialog
  v-model="dialogVisible"
  title="数据"
  :form-data="formData"
  :rules="formRules"
  :loading="loading"
  :is-edit="isEdit"
  @confirm="handleConfirm"
  @cancel="handleCancel"
>
  <template #form="{ formData }">
    <!-- 表单字段 -->
  </template>
</FormDialog>
```

### 2. 智能组件 (`/components/smart/`)

#### SmartSearch
智能搜索组件，支持动态筛选器和高级搜索。

```vue
<SmartSearch
  :filters="searchFilters"
  :show-advanced="true"
  :show-export="true"
  @search="handleSearch"
  @reset="handleReset"
  @export="handleExport"
/>
```

筛选器配置示例：
```javascript
const searchFilters = [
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
    label: '日期范围',
    type: 'daterange',
    placeholder: '请选择日期范围',
    valueFormat: 'YYYY-MM-DD',
    advanced: true
  }
]
```

#### SmartTable
智能表格组件，支持动态列配置和多种列类型。

```vue
<SmartTable
  :data="tableData"
  :columns="columns"
  :loading="loading"
  @action-click="handleActionClick"
/>
```

列配置示例：
```javascript
const columns = [
  {
    type: 'selection',
    width: 55
  },
  {
    prop: 'name',
    label: '名称',
    width: 200,
    showOverflowTooltip: true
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
```

#### SmartForm
智能表单组件，支持动态字段配置。

```vue
<SmartForm
  :form-data="formData"
  :fields="formFields"
  :rules="formRules"
  @submit="handleSubmit"
  @cancel="handleCancel"
/>
```

字段配置示例：
```javascript
const formFields = [
  {
    key: 'name',
    label: '名称',
    type: 'text',
    placeholder: '请输入名称',
    required: true
  },
  {
    key: 'type',
    label: '类型',
    type: 'select',
    placeholder: '请选择类型',
    options: [
      { value: 'type1', label: '类型1' },
      { value: 'type2', label: '类型2' }
    ]
  },
  {
    key: 'date',
    label: '日期',
    type: 'date',
    placeholder: '请选择日期',
    valueFormat: 'YYYY-MM-DD'
  }
]
```

### 3. 页面模板 (`/templates/`)

#### ListPageTemplate
列表页面模板，适用于大多数数据管理页面。

```vue
<template>
  <ListPageTemplate
    title="数据管理"
    :header-icon="DocumentIcon"
    entity-name="数据"
    :api-service="apiService"
    :columns="columns"
    :search-filters="searchFilters"
    :default-form-data="defaultFormData"
    :form-rules="formRules"
    :actions="actions"
    @action="handleAction"
    @action-click="handleActionClick"
  >
    <template #stats>
      <StatCard :icon="DocumentIcon" :value="stats.total" label="总数" />
    </template>
    
    <template #form="{ formData }">
      <!-- 表单字段 -->
    </template>
  </ListPageTemplate>
</template>
```

#### DetailPageTemplate
详情页面模板，用于显示单条数据的详细信息。

```vue
<template>
  <DetailPageTemplate
    :id="route.params.id"
    title="数据详情"
    :header-icon="DocumentIcon"
    :api-service="apiService"
    entity-name="数据"
    :actions="actions"
    :show-attachments="true"
    :show-history="true"
    @action="handleAction"
  >
    <template #info>
      <el-descriptions-item label="名称">{{ data.name }}</el-descriptions-item>
      <!-- 更多信息字段 -->
    </template>
  </DetailPageTemplate>
</template>
```

#### FormPageTemplate
表单页面模板，用于新增或编辑数据。

```vue
<template>
  <FormPageTemplate
    :id="route.params.id"
    title="数据管理"
    :header-icon="DocumentIcon"
    :api-service="apiService"
    entity-name="数据"
    :fields="formFields"
    :rules="formRules"
    :default-form-data="defaultFormData"
    @submit="handleSubmit"
  />
</template>
```

### 4. 组合式函数 (`/composables/`)

#### usePagination
分页功能组合式函数。

```javascript
import { usePagination } from '@/composables/usePagination'

const {
  pagination,
  paginationInfo,
  handlePageChange,
  handleSizeChange,
  resetPagination,
  updateTotal
} = usePagination({ defaultPageSize: 20 })
```

#### useSearch
搜索功能组合式函数。

```javascript
import { useSearch } from '@/composables/useSearch'

const {
  searchForm,
  searchHistory,
  handleSearch,
  handleReset,
  toggleAdvancedSearch
} = useSearch({ defaultSearchForm: {} })
```

#### useCRUD
CRUD操作组合式函数。

```javascript
import { useCRUD } from '@/composables/useCRUD'

const {
  dataList,
  formData,
  dialogVisible,
  isEdit,
  showAddDialog,
  showEditDialog,
  saveData,
  deleteData,
  batchDelete
} = useCRUD({
  apiService,
  entityName: '数据',
  defaultFormData: {},
  validateRules: {}
})
```

#### useTable
表格功能组合式函数。

```javascript
import { useTable } from '@/composables/useTable'

const {
  tableData,
  loading,
  selectedRows,
  tableConfig,
  searchConfig,
  loadData,
  refresh,
  onSearch,
  onReset
} = useTable({
  apiService,
  columns,
  searchFilters,
  defaultSearchForm: {}
})
```

## 使用示例

### 创建一个完整的列表页面

```vue
<template>
  <ListPageTemplate
    title="用户管理"
    :header-icon="User"
    entity-name="用户"
    :api-service="userApi"
    :columns="columns"
    :search-filters="searchFilters"
    :default-form-data="defaultFormData"
    :form-rules="formRules"
    :actions="actions"
  >
    <template #stats>
      <StatCard :icon="User" :value="stats.totalUsers" label="总用户数" />
      <StatCard :icon="Check" :value="stats.activeUsers" label="活跃用户" type="success" />
    </template>

    <template #form="{ formData }">
      <el-form-item label="用户名" prop="username">
        <el-input v-model="formData.username" placeholder="请输入用户名" />
      </el-form-item>
      <el-form-item label="邮箱" prop="email">
        <el-input v-model="formData.email" placeholder="请输入邮箱" />
      </el-form-item>
      <el-form-item label="状态" prop="status">
        <el-radio-group v-model="formData.status">
          <el-radio label="active">活跃</el-radio>
          <el-radio label="inactive">禁用</el-radio>
        </el-radio-group>
      </el-form-item>
    </template>
  </ListPageTemplate>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { User, Check, Plus, Refresh, Download } from '@element-plus/icons-vue'
import { ListPageTemplate, StatCard } from '@/components'
import { userApi } from '@/services/api'

const stats = ref({
  totalUsers: 0,
  activeUsers: 0
})

const columns = [
  { type: 'selection', width: 55 },
  { prop: 'username', label: '用户名', width: 150 },
  { prop: 'email', label: '邮箱', width: 200 },
  {
    prop: 'status',
    label: '状态',
    width: 100,
    type: 'tag',
    tagMap: [
      { value: 'active', label: '活跃', type: 'success' },
      { value: 'inactive', label: '禁用', type: 'danger' }
    ]
  },
  {
    label: '操作',
    type: 'actions',
    width: 150,
    actions: [
      { key: 'edit', label: '编辑', type: 'primary', size: 'small' },
      { key: 'delete', label: '删除', type: 'danger', size: 'small' }
    ]
  }
]

const searchFilters = [
  {
    key: 'status',
    label: '状态',
    type: 'select',
    options: [
      { value: '', label: '全部' },
      { value: 'active', label: '活跃' },
      { value: 'inactive', label: '禁用' }
    ]
  }
]

const defaultFormData = {
  username: '',
  email: '',
  status: 'active'
}

const formRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' }
  ],
  email: [
    { required: true, message: '请输入邮箱', trigger: 'blur' },
    { type: 'email', message: '请输入正确的邮箱格式', trigger: 'blur' }
  ]
}

const actions = [
  { key: 'add', label: '新增用户', type: 'primary', icon: Plus },
  { key: 'refresh', label: '刷新', icon: Refresh },
  { key: 'export', label: '导出', icon: Download }
]

const loadStats = async () => {
  try {
    const response = await userApi.getStats()
    stats.value = response.data || response
  } catch (error) {
    console.error('加载统计数据失败:', error)
  }
}

onMounted(() => {
  loadStats()
})
</script>
```

## 样式系统

### 主题变量

所有组件都使用统一的主题变量，在 `macos-common.css` 中定义：

- **主色调**: `#667eea` 到 `#764ba2` 的渐变
- **成功色**: `#67c23a` 到 `#85ce61` 的渐变
- **警告色**: `#e6a23c` 到 `#f7ba2a` 的渐变
- **危险色**: `#f56c6c` 到 `#ff7875` 的渐变

### 响应式设计

所有组件都支持响应式设计，在移动设备上会自动调整布局：

- 768px 以下：垂直布局，按钮堆叠
- 768px 以上：水平布局，按钮并排

### 动画效果

- **悬停效果**: 所有交互元素都有平滑的悬停动画
- **加载状态**: 统一的加载动画和骨架屏
- **过渡动画**: 页面切换和状态变化的平滑过渡

## 最佳实践

1. **统一使用模板**: 优先使用页面模板，减少重复代码
2. **组件复用**: 充分利用基础组件和智能组件
3. **配置驱动**: 通过配置对象而非硬编码来定义表格列和表单字段
4. **错误处理**: 使用统一的错误处理和用户反馈机制
5. **性能优化**: 利用组合式函数的缓存和防抖功能
6. **类型安全**: 使用 TypeScript 类型定义提高代码质量

## 扩展指南

### 添加新的列类型

在 `SmartTable.vue` 中添加新的列类型：

```javascript
// 在模板中添加新类型
<template v-else-if="column.type === 'custom'">
  <CustomComponent :data="scope.row[column.prop]" />
</template>
```

### 添加新的字段类型

在 `SmartForm.vue` 中添加新的字段类型：

```javascript
// 在模板中添加新类型
<CustomInput
  v-else-if="field.type === 'custom'"
  v-model="formData[field.key]"
  v-bind="field.props"
/>
```

### 自定义主题

修改 `macos-common.css` 中的 CSS 变量：

```css
:root {
  --primary-color: #your-color;
  --success-color: #your-color;
  /* 更多变量 */
}
```

这套统一组件系统大大简化了页面开发流程，提高了代码复用性和维护性，同时保持了良好的用户体验和视觉一致性。 