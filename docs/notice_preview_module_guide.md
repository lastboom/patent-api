# 通知书预览模块使用指南

## 概述
通知书预览模块是一个独立的、可复用的组件，用于在多个页面中预览通知书的附件文件。该模块支持图片、PDF等多种文件格式的预览，并提供了统一的用户界面和交互体验。

## 模块结构

### 1. 核心组件
- **NoticePreview.vue** - 预览对话框组件
- **useNoticePreview.js** - 预览功能的组合式函数

### 2. 文件位置
```
web/src/
├── components/
│   └── NoticePreview.vue          # 预览组件
├── composables/
│   └── useNoticePreview.js        # 组合式函数
└── views/
    ├── Notices.vue                # 通知书列表页
    └── NoticeDetail.vue           # 通知书详情页
```

## 使用方法

### 1. 基本使用

#### 导入组件和组合式函数
```javascript
import { NoticePreview } from '@/components'
import { useNoticePreview } from '@/composables/useNoticePreview'
```

#### 在模板中使用
```vue
<template>
  <!-- 其他内容 -->
  
  <!-- 预览组件 -->
  <NoticePreview 
    v-model:visible="previewVisible" 
    :preview-data="previewData" 
    @closed="handlePreviewClosed"
  />
</template>
```

#### 在脚本中使用
```javascript
// 使用预览组合式函数
const { 
  visible: previewVisible, 
  previewData, 
  openPreview,
  closePreview,
  handleDialogClose: handlePreviewClosed
} = useNoticePreview()
```

### 2. 在通知书列表页中使用

#### 从表格行数据打开预览
```javascript
// 在Notices.vue中
const handlePDFPreview = (row) => {
  openPreview(row)
}
```

#### 表格操作按钮
```javascript
{
  key: 'preview',
  label: '预览',
  type: 'success',
  size: 'small',
  icon: Document
}
```

### 3. 在通知书详情页中使用

#### 从附件数据打开预览
```javascript
// 在NoticeDetail.vue中
const openPreview = () => {
  if (!notice.value || !attachments.value || attachments.value.length === 0) {
    ElMessage.warning('暂无附件可预览')
    return
  }
  
  // 使用openPreviewFromAttachments方法
  openPreviewFromAttachments(notice.value, attachments.value)
}
```

#### 头部预览按钮
```vue
<div class="header-actions">
  <el-button type="primary" :icon="View" size="small" @click="openPreview">
    预览
  </el-button>
</div>
```

## API 参考

### NoticePreview 组件

#### Props
- `visible` (Boolean) - 控制对话框显示/隐藏
- `previewData` (Object) - 预览数据对象

#### Events
- `update:visible` - 更新visible状态
- `closed` - 对话框关闭时触发

#### 预览数据格式
```javascript
{
  noticeTitle: '通知书标题',
  noticeType: '通知书类型',
  issueDate: '发文日期',
  status: '状态',
  files: [
    {
      name: '文件名',
      url: '文件URL',
      size: 文件大小,
      type: '文件类型'
    }
  ]
}
```

### useNoticePreview 组合式函数

#### 返回值
- `visible` (Ref<Boolean>) - 对话框可见性
- `previewData` (Ref<Object>) - 预览数据
- `loading` (Ref<Boolean>) - 加载状态
- `openPreview` (Function) - 打开预览
- `closePreview` (Function) - 关闭预览
- `handleDialogClose` (Function) - 处理对话框关闭
- `openPreviewFromAttachments` (Function) - 从附件数据打开预览
- `openPreviewFromTableRow` (Function) - 从表格行数据打开预览
- `refreshPreviewData` (Function) - 刷新预览数据

#### 方法详解

##### openPreview(noticeData)
从通知书数据打开预览，会自动检查是否有附件数据，如果没有则从API获取。

##### openPreviewFromAttachments(noticeData, attachments)
从已有的附件数据打开预览，适用于详情页面。

##### openPreviewFromTableRow(rowData)
从表格行数据打开预览，适用于列表页面。

## 文件类型支持

### 图片文件
- 支持格式：JPG, JPEG, PNG, GIF, BMP, WEBP, SVG, TIF, TIFF
- 预览方式：直接显示图片
- 图标颜色：蓝色

### PDF文件
- 支持格式：PDF
- 预览方式：iframe嵌入
- 图标颜色：绿色

### 其他文件
- 不支持预览的文件类型
- 显示下载选项
- 图标颜色：灰色

## 功能特性

### 1. 文件分类
- 自动将文件分为图片、PDF、其他三类
- 显示每类文件的数量统计

### 2. 预览功能
- 图片文件：直接显示，支持缩放
- PDF文件：iframe嵌入预览
- 其他文件：显示下载选项

### 3. 操作功能
- 下载单个文件
- 批量下载所有文件
- 刷新预览内容
- 全屏预览

### 4. 响应式设计
- 桌面端：左右分栏布局
- 移动端：上下布局
- 自适应不同屏幕尺寸

## 样式定制

### 主题色彩
- 主色调：蓝色渐变 (#667eea 到 #764ba2)
- 毛玻璃效果：backdrop-filter: blur(10px)
- 半透明背景：rgba(255, 255, 255, 0.95)

### 响应式断点
- 大屏幕（>1024px）：完整功能
- 中屏幕（768px-1024px）：调整尺寸
- 小屏幕（≤768px）：垂直布局

## 最佳实践

### 1. 数据准备
确保通知书数据包含必要的字段：
- `notice_type` - 通知书类型
- `issue_date` - 发文日期
- `status` - 状态
- `attachments` - 附件数组

### 2. 错误处理
- 检查附件数据是否存在
- 处理文件加载失败的情况
- 提供适当的用户反馈

### 3. 性能优化
- 使用懒加载减少初始加载时间
- 对话框关闭时清理状态
- 避免重复的API请求

## 故障排除

### 1. 预览不显示
- 检查文件URL是否正确
- 确认后端API是否正常
- 验证文件类型是否支持

### 2. 样式问题
- 检查CSS类名是否正确
- 确认响应式断点设置
- 验证毛玻璃效果兼容性

### 3. 功能异常
- 检查组件导入是否正确
- 确认事件监听器是否正常
- 验证数据格式是否符合预期

## 版本更新

### v1.0.0
- 初始版本
- 基本预览功能
- 支持图片和PDF文件
- 响应式设计

### 后续计划
- 支持更多文件类型
- 增加文件编辑功能
- 优化预览体验
- 增强移动端适配 