# 新版通知书结构处理指南

## 概述

本文档详细说明了专利通知书管理系统对新版通知书结构的支持和处理流程。新版通知书采用嵌套ZIP文件结构，与传统的单层ZIP结构有所不同。

## 新版通知书结构特点

### 1. 嵌套ZIP结构
```
外层ZIP文件 (例如: 20230504115144.zip)
├── 2023041800367300.zip (发文序列号命名的内层ZIP)
├── 2023041800367301.zip
└── 2023041800367302.zip
```

### 2. 内层ZIP内容
每个以发文序列号命名的ZIP文件解压后包含：
```
2023041800367300/
├── list文件 (通知书清单)
└── 200101.pdf (通知书编码+.pdf格式的正文)
```

### 3. 通知书编码规则
根据 `utils/guize.txt` 文件中的映射关系：
- `200101` → 专利申请受理通知书
- `200021` → 费用减缴审批通知书
- `200602` → 办理登记手续通知书
- `210401` → 第一次审查意见通知书
- 等等...

## 系统处理流程

### 1. ZIP文件结构检测

系统会自动检测ZIP文件的结构类型：

```go
// 检测逻辑
func (p *PatentParserUtil) detectZipStructure(zipFilePath string) (bool, error) {
    // 检查是否包含纯数字命名的ZIP文件
    // 检查是否包含直接的XML文件
    // 返回是否为新版嵌套结构
}
```

**检测规则：**
- 如果包含纯数字命名的ZIP文件且没有直接的XML文件 → 新版结构
- 如果包含直接的XML文件 → 传统结构

### 2. 嵌套解压处理

对于新版结构，系统执行以下步骤：

1. **第一步：解压外层ZIP**
   ```go
   ExtractZip(zipFilePath, tempDir)
   ```

2. **第二步：查找内层ZIP文件**
   - 遍历临时目录
   - 识别纯数字命名的ZIP文件
   - 记录发文序列号

3. **第三步：解压内层ZIP**
   ```go
   // 为每个发文序列号创建目录
   innerExtractDir := filepath.Join(dest, serialNumber)
   ExtractZip(innerZipPath, innerExtractDir)
   ```

4. **第四步：处理解压后的文件**
   - 查找list文件
   - 查找PDF文件（数字编码+.pdf格式）
   - 根据编码查找通知书名称

### 3. 目录结构创建

系统会创建标准化的目录结构：

```
uploads/extracted/timestamp/
├── 2023041800367300/
│   ├── list.xml (如果存在)
│   ├── 200101.pdf
│   └── processed/
│       ├── list.xml (标准化处理后)
│       └── 2023041800367300_200101.pdf
├── 2023041800367301/
└── 2023041800367302/
```

### 4. 数据库存储

对于新版结构，系统会：

1. **创建或更新通知书记录**
   ```go
   notice := &model.PatentNotice{
       TONGZHISBH:        noticeCode,
       TONGZHISID:        serialNumber,
       TONGZHISMC:        noticeName,
       // ... 其他字段
   }
   ```

2. **创建附件记录**
   ```go
   attachment := &model.PatentAttachment{
       FUJIANBH:     fmt.Sprintf("%s_%s", tongzhisid, filename),
       TONGZHISID:   serialNumber,
       FUJIANMC:     filename,
       FilePath:     pdfFilePath,
       // ... 其他字段
   }
   ```

## 关键功能特性

### 1. 智能结构检测
- 自动识别新版和传统结构
- 无需手动配置
- 向后兼容传统结构

### 2. 发文序列号处理
- 自动提取发文序列号作为唯一标识
- 支持纯数字命名的ZIP文件
- 创建以发文序列号命名的目录

### 3. 通知书编码映射
- 内置完整的通知书编码映射表
- 自动根据PDF文件名识别通知书类型
- 支持42种常见通知书类型

### 4. 简化XML生成
- 对于缺少list.xml的情况，自动生成简化版本
- 包含基本的通知书信息
- 确保解析器能够正常处理

### 5. 错误处理和日志
- 详细的处理日志
- 优雅的错误处理
- 继续处理其他文件即使某个文件失败

## 使用示例

### 1. 上传新版通知书ZIP文件

```bash
# 通过API上传
curl -X POST http://localhost:8080/api/notices/upload \
  -F "file=@/path/to/20230504115144.zip"

# 通过文件路径上传
curl -X POST http://localhost:8080/api/notices/upload-from-path \
  -d '{"zipPath": "/Users/nice/Downloads/20230504115144.zip"}'
```

### 2. 系统处理流程

```
📦 开始处理嵌套ZIP文件: 20230504115144.zip
✅ 外层ZIP解压完成
🔍 发现内层ZIP文件: 2023041800367300.zip (发文序列号: 2023041800367300)
✅ 内层ZIP解压完成: 2023041800367300.zip -> uploads/extracted/timestamp/2023041800367300
📋 处理解压文件，发文序列号: 2023041800367300
🔍 找到PDF文件: 200101.pdf (通知书编码: 200101)
📝 通知书信息: 编码=200101, 名称=专利申请受理通知书
🎉 嵌套ZIP文件处理完成
```

### 3. 数据库查询

```sql
-- 查询新版结构的通知书
SELECT * FROM patent_notices 
WHERE tongzhisid LIKE '2023%' 
  AND tongzhisbh IN ('200101', '200021', '200602');

-- 查询对应的附件
SELECT * FROM patent_attachments 
WHERE tongzhisid = '2023041800367300';
```

## 配置说明

### 1. 通知书编码映射

编码映射定义在多个位置：
- `utils/guize.txt` - 原始映射文件
- `utils/zip_util.go` - 代码中的映射表
- `internal/parser/patent_parser.go` - 解析器中的映射表

### 2. 目录结构配置

```go
// 解压目录配置
extractDir := filepath.Join("uploads", "extracted", fmt.Sprintf("%d", time.Now().Unix()))

// 处理目录配置
processedDir := filepath.Join(extractDir, "processed")
```

### 3. 文件命名规则

```go
// 附件编号生成规则
FUJIANBH := fmt.Sprintf("%s_%s", tongzhisid, filename)

// PDF文件命名规则
pdfFileName := fmt.Sprintf("%s_%s.pdf", serialNumber, noticeCode)
```

## 测试和验证

### 1. 单元测试

```bash
# 运行新版结构测试
go test ./test/nested_zip_test.go -v

# 运行完整测试套件
go test ./test/... -v
```

### 2. 功能验证

1. **结构检测验证**
   - 上传新版ZIP文件
   - 检查日志中的结构识别信息

2. **解压验证**
   - 检查解压目录结构
   - 验证文件完整性

3. **数据库验证**
   - 查询通知书记录
   - 验证附件记录

## 故障排除

### 1. 常见问题

**问题：ZIP文件无法识别为新版结构**
- 检查内层ZIP文件名是否为纯数字
- 确认外层ZIP中没有直接的XML文件

**问题：PDF文件无法识别通知书类型**
- 检查PDF文件名是否为纯数字格式
- 确认通知书编码是否在映射表中

**问题：解压失败**
- 检查ZIP文件是否损坏
- 验证文件权限设置

### 2. 日志分析

关键日志标识：
- `🔍 检测到新版嵌套ZIP结构` - 结构检测成功
- `📦 开始处理嵌套ZIP文件` - 开始处理
- `🔍 发现内层ZIP文件` - 找到内层ZIP
- `📝 通知书信息` - 成功识别通知书类型
- `🎉 嵌套ZIP文件处理完成` - 处理完成

## 总结

新版通知书结构处理功能提供了：

1. **自动化处理** - 无需手动干预，自动识别和处理
2. **向后兼容** - 同时支持新版和传统结构
3. **完整映射** - 支持所有常见通知书类型
4. **错误恢复** - 优雅处理各种异常情况
5. **详细日志** - 便于调试和监控

这个功能确保了系统能够无缝处理新版通知书文件，同时保持对现有功能的完全兼容。 