// 基础组件
export { default as PageContainer } from './base/PageContainer.vue'
export { default as StatCard } from './base/StatCard.vue'
export { default as SearchSection } from './base/SearchSection.vue'
export { default as TableContainer } from './base/TableContainer.vue'
export { default as ActionButtons } from './base/ActionButtons.vue'
export { default as FormDialog } from './base/FormDialog.vue'

// 智能组件
export { default as SmartSearch } from './smart/SmartSearch.vue'
export { default as SmartTable } from './smart/SmartTable.vue'
export { default as SmartForm } from './smart/SmartForm.vue'

// 通知书预览组件
export { default as NoticePreview } from './NoticePreview.vue'

// 页面模板
export { default as ListPageTemplate } from '../templates/ListPageTemplate.vue'
export { default as DetailPageTemplate } from '../templates/DetailPageTemplate.vue'
export { default as FormPageTemplate } from '../templates/FormPageTemplate.vue'

// 组合式函数
export { usePagination } from '../composables/usePagination'
export { useNoticePreview } from '../composables/useNoticePreview'
export { useSearch } from '../composables/useSearch'
export { useTable } from '../composables/useTable'
export { useCRUD } from '../composables/useCRUD' 