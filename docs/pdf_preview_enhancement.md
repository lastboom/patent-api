# 新版通知书PDF预览功能改进

## 问题描述

用户反馈在前端页面 `http://localhost:3000/notices` 中，新版通知书结构的PDF文件（如 `uploads/extracted/1752226030/2023042200293440/processed/2023042200293440_210401.pdf`）无法直接预览，需要像专利一样支持PDF文件的直接预览功能。

## 问题分析

### 1. 新版通知书结构特点
- 采用嵌套ZIP文件结构
- 解压后形成：`uploads/extracted/timestamp/发文序列号/processed/` 目录结构
- PDF文件命名格式：`发文序列号_通知书编码.pdf`

### 2. 原有预览系统的局限性
- 主要基于数据库附件记录进行文件查找
- 对新版结构的PDF文件路径识别不完整
- 缺少对新版目录结构的扫描支持

## 解决方案

### 1. 后端API改进

#### 1.1 更新预览服务方法
在 `api/service/notice_service.go` 中增强 `GetNoticePreview` 方法：

```go
// 新增：扫描新版通知书结构的文件
additionalFiles := s.scanNewStructureFiles(notice)
if len(additionalFiles["pdfFiles"].([]map[string]interface{})) > 0 {
    pdfFiles = append(pdfFiles, additionalFiles["pdfFiles"].([]map[string]interface{})...)
}
```

#### 1.2 新增文件扫描方法
```go
// scanNewStructureFiles 扫描新版通知书结构的文件
func (s *NoticeService) scanNewStructureFiles(notice *model.PatentNotice) map[string]interface{}

// scanDirectoryForFiles 扫描目录中的文件
func (s *NoticeService) scanDirectoryForFiles(dirPath string, imageFiles, pdfFiles, otherFiles *[]map[string]interface{})
```

#### 1.3 支持的扫描路径
- 新版结构路径：`uploads/extracted/*/发文序列号`
- 处理目录路径：`uploads/extracted/*/发文序列号/processed`
- 传统结构路径：`uploads/extracted/*/通知书编号`

### 2. 文件服务支持

#### 2.1 现有文件服务
- `/api/files/serve?path=文件路径` - 直接文件访问
- `/api/files/serve?path=文件路径&convert=png` - TIF转PNG
- `/api/files/serve?path=文件路径&disposition=attachment` - 文件下载

#### 2.2 PDF文件预览支持
- 直接返回PDF文件，浏览器原生支持预览
- 支持iframe嵌入预览
- 支持下载功能

### 3. 前端预览改进

#### 3.1 现有预览逻辑
前端 `Notices.vue` 中的预览功能已经支持：
- 全屏预览对话框
- PDF文件iframe预览
- 多文件轮播预览
- 下载功能

#### 3.2 文件URL生成
```javascript
// 获取文件预览URL
const getFilePreviewUrl = (file) => {
  const filePath = file.file_path || file.path || file.FilePath
  const ext = filePath.toLowerCase().split('.').pop()
  
  if (ext === 'pdf') {
    return `/api/files/serve?path=${encodeURIComponent(filePath)}`
  }
  // ... 其他文件类型处理
}
```

## 实现细节

### 1. 文件扫描逻辑

#### 1.1 扫描策略
```go
// 扫描可能的目录路径
possiblePaths := []string{
    // 新版结构路径
    filepath.Join(baseDir, "*", serialNumber),
    filepath.Join(baseDir, "*", serialNumber, "processed"),
    // 传统结构路径
    filepath.Join(baseDir, "*", notice.TONGZHISBH),
}
```

#### 1.2 文件分类
- PDF文件：`.pdf` 扩展名
- 图片文件：`.tif`, `.tiff`, `.jpg`, `.jpeg`, `.png`, `.gif`, `.bmp`
- 其他文件：除XML、TXT、ZIP外的文件

### 2. 错误处理

#### 2.1 文件不存在处理
- 跳过不存在的文件
- 记录错误日志但不中断处理
- 返回空列表而非错误

#### 2.2 权限处理
- 检查文件读取权限
- 安全的文件路径验证
- 防止路径遍历攻击

### 3. 性能优化

#### 3.1 缓存机制
- 文件信息缓存
- 避免重复扫描
- 合理的扫描深度限制

#### 3.2 并发处理
- 支持多个预览请求
- 文件锁保护
- 资源清理

## 测试验证

### 1. 测试脚本
创建了 `scripts/test_pdf_preview.sh` 测试脚本：
- 自动创建新版通知书结构
- 模拟PDF文件
- 测试预览API
- 验证文件访问

### 2. 测试用例
```bash
# 运行完整测试
./scripts/test_pdf_preview.sh test

# 仅测试预览功能
./scripts/test_pdf_preview.sh preview

# 清理测试数据
./scripts/test_pdf_preview.sh cleanup
```

### 3. 预期结果
- API返回包含PDF文件的预览信息
- 前端能够正常显示PDF预览
- 文件下载功能正常工作

## 使用示例

### 1. API调用示例
```bash
# 获取通知书预览信息
curl "http://localhost:8080/api/notices/preview?id=1"

# 预览PDF文件
curl "http://localhost:8080/api/files/serve?path=uploads/extracted/1752226030/2023042200293440/processed/2023042200293440_210401.pdf"
```

### 2. 前端使用示例
```javascript
// 预览通知书
const previewNotice = async (row) => {
  const response = await noticeApi.previewNotice({ id: row.id })
  previewContent.value = response.data
  previewDialogVisible.value = true
}
```

### 3. 预览效果
- 全屏预览对话框
- PDF文件iframe嵌入显示
- 支持缩放和滚动
- 下载按钮功能

## 兼容性说明

### 1. 向后兼容
- 保持对传统通知书结构的支持
- 不影响现有功能
- 数据库结构无变化

### 2. 新版结构支持
- 自动识别新版结构
- 支持嵌套目录扫描
- 处理多种文件命名格式

### 3. 错误恢复
- 文件不存在时优雅降级
- 权限错误时跳过文件
- 网络错误时重试机制

## 部署说明

### 1. 代码更新
```bash
# 编译更新后的代码
go build -o patent-api-updated

# 启动服务
./patent-api-updated
```

### 2. 配置要求
- 确保uploads目录可读写
- 文件服务路径正确配置
- 前端API地址正确

### 3. 验证步骤
1. 上传新版通知书ZIP文件
2. 在通知书列表中点击预览
3. 确认PDF文件能正常显示
4. 测试下载功能

## 故障排除

### 1. 常见问题

#### 问题1：PDF文件无法预览
- 检查文件路径是否正确
- 确认文件权限设置
- 验证文件服务API状态

#### 问题2：预览API返回空结果
- 检查通知书ID是否正确
- 确认文件目录结构
- 查看服务器日志

#### 问题3：文件访问权限错误
- 检查uploads目录权限
- 确认文件所有者设置
- 验证服务运行用户权限

### 2. 调试方法

#### 2.1 后端调试
```bash
# 查看服务日志
tail -f logs/app.log

# 检查文件结构
ls -la uploads/extracted/*/
```

#### 2.2 前端调试
```javascript
// 浏览器控制台查看API响应
console.log('预览API响应:', response)

// 检查文件URL
console.log('文件URL:', getFilePreviewUrl(file))
```

### 3. 性能监控
- 文件扫描耗时
- 预览请求响应时间
- 文件服务并发数

## 总结

本次改进成功解决了新版通知书PDF预览的问题：

1. **功能完整性**：支持新版和传统两种结构
2. **用户体验**：无缝的PDF预览体验
3. **系统稳定性**：错误处理和性能优化
4. **易于维护**：清晰的代码结构和文档

用户现在可以在前端页面直接预览新版通知书的PDF文件，享受与专利文件相同的预览体验。 