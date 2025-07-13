import { ref, reactive, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { showSuccess, showError, confirmDelete } from '@/utils/common'

export function useCRUD(options = {}) {
  const {
    apiService,
    entityName = '记录',
    defaultFormData = {},
    validateRules = {}
  } = options

  // 数据列表
  const dataList = ref([])
  const loading = ref(false)
  const selectedRows = ref([])

  // 表单相关
  const formData = reactive({ ...defaultFormData })
  const formRules = reactive(validateRules)
  const dialogVisible = ref(false)
  const dialogLoading = ref(false)
  const isEdit = ref(false)
  const currentEditId = ref(null)

  // 对话框标题
  const dialogTitle = computed(() => {
    return isEdit.value ? `编辑${entityName}` : `新增${entityName}`
  })

  // 获取数据列表
  const fetchData = async (params = {}) => {
    if (!apiService?.getList) return

    try {
      loading.value = true
      const response = await apiService.getList(params)
      dataList.value = response.data || response.list || response
      return response
    } catch (error) {
      console.error('获取数据失败:', error)
      showError('获取数据失败')
      return []
    } finally {
      loading.value = false
    }
  }

  // 获取单条数据
  const fetchItem = async (id) => {
    if (!apiService?.getItem) return null

    try {
      const response = await apiService.getItem(id)
      return response.data || response
    } catch (error) {
      console.error('获取数据失败:', error)
      showError('获取数据失败')
      return null
    }
  }

  // 显示新增对话框
  const showAddDialog = () => {
    isEdit.value = false
    currentEditId.value = null
    Object.assign(formData, defaultFormData)
    dialogVisible.value = true
  }

  // 显示编辑对话框
  const showEditDialog = async (row) => {
    isEdit.value = true
    currentEditId.value = row.id
    
    // 如果有详细信息API，先获取完整数据
    if (apiService?.getItem) {
      const item = await fetchItem(row.id)
      if (item) {
        Object.assign(formData, item)
      } else {
        Object.assign(formData, row)
      }
    } else {
      Object.assign(formData, row)
    }
    
    dialogVisible.value = true
  }

  // 保存数据
  const saveData = async () => {
    if (!apiService) return

    try {
      dialogLoading.value = true
      
      let response
      if (isEdit.value) {
        // 编辑
        if (apiService.update) {
          response = await apiService.update(currentEditId.value, formData)
        } else {
          throw new Error('未提供更新API')
        }
      } else {
        // 新增
        if (apiService.create) {
          response = await apiService.create(formData)
        } else {
          throw new Error('未提供创建API')
        }
      }

      showSuccess(`${isEdit.value ? '编辑' : '新增'}${entityName}成功`)
      dialogVisible.value = false
      await fetchData() // 刷新列表
      return response
    } catch (error) {
      console.error('保存数据失败:', error)
      showError(`${isEdit.value ? '编辑' : '新增'}${entityName}失败`)
      return null
    } finally {
      dialogLoading.value = false
    }
  }

  // 删除数据
  const deleteData = async (id, name = '') => {
    if (!apiService?.delete) {
      showError('未提供删除API')
      return
    }

    try {
      await confirmDelete(`确定要删除${name ? `"${name}"` : '这条记录'}吗？`)
      
      await apiService.delete(id)
      showSuccess(`删除${entityName}成功`)
      await fetchData() // 刷新列表
    } catch (error) {
      if (error !== 'cancel') {
        console.error('删除数据失败:', error)
        showError(`删除${entityName}失败`)
      }
    }
  }

  // 批量删除
  const batchDelete = async () => {
    if (!apiService?.batchDelete) {
      showError('未提供批量删除API')
      return
    }

    if (selectedRows.value.length === 0) {
      showError('请选择要删除的记录')
      return
    }

    try {
      await confirmDelete(`确定要删除选中的 ${selectedRows.value.length} 条记录吗？`)
      
      const ids = selectedRows.value.map(row => row.id)
      await apiService.batchDelete(ids)
      showSuccess(`批量删除${entityName}成功`)
      selectedRows.value = []
      await fetchData() // 刷新列表
    } catch (error) {
      if (error !== 'cancel') {
        console.error('批量删除失败:', error)
        showError(`批量删除${entityName}失败`)
      }
    }
  }

  // 导出数据
  const exportData = async (params = {}) => {
    if (!apiService?.export) {
      showError('未提供导出API')
      return
    }

    try {
      const response = await apiService.export(params)
      showSuccess('导出成功')
      return response
    } catch (error) {
      console.error('导出失败:', error)
      showError('导出失败')
    }
  }

  // 刷新数据
  const refreshData = () => {
    fetchData()
  }

  // 处理选择变化
  const handleSelectionChange = (selection) => {
    selectedRows.value = selection
  }

  // 关闭对话框
  const closeDialog = () => {
    dialogVisible.value = false
    Object.assign(formData, defaultFormData)
  }

  // 重置表单
  const resetForm = () => {
    Object.assign(formData, defaultFormData)
  }

  return {
    // 数据
    dataList,
    loading,
    selectedRows,
    
    // 表单
    formData,
    formRules,
    dialogVisible,
    dialogLoading,
    isEdit,
    currentEditId,
    dialogTitle,
    
    // 方法
    fetchData,
    fetchItem,
    showAddDialog,
    showEditDialog,
    saveData,
    deleteData,
    batchDelete,
    exportData,
    refreshData,
    handleSelectionChange,
    closeDialog,
    resetForm
  }
} 