# 专利通知书管理系统 API

## 1. 项目概述

专利通知书管理系统是一个Go语言实现的专利数据管理服务，提供完整的**RESTful API接口**。系统旨在高效处理专利通知书数据，包括文件的上传、解析、存储、查询、以及费用计算。本系统参考了Java版本的业务逻辑，并提供了完善的API接口和数据管理功能。

### 1.1. 系统特性

#### 🌐 API服务器版本
- **RESTful API**: 完整的HTTP API接口
- **JSON数据交换**: 标准化的数据格式
- **高性能**: 优化的并发处理
- **扩展性**: 易于集成到其他系统
- **跨平台**: 支持Windows、macOS、Linux
- **数据库支持**: SQLite和MySQL

### 1.2. 快速开始

```bash
# 编译并运行API服务器
make run-api

# 或者直接运行
make run

# 查看所有可用命令
make help
```

## 2. 系统当前状态 ✅

### 2.1. 核心功能已完成

#### 🚀 API服务运行正常
- **服务地址**: `http://localhost:8080`
- **端口状态**: 8080端口正常运行
- **健康检查**: ✅ 通过 (`/health`)
- **数据库连接**: ✅ 正常
- **CORS支持**: ✅ 已启用跨域支持

#### 📊 数据统计
- **通知书总数**: 2,800条
- **今日新增**: 0条
- **即将到期**: 0条

#### 🔧 已实现的API端点
- `POST /api/notice/upload` - 上传ZIP文件
- `GET /api/notice/list` - 通知书列表
- `POST /api/notice/list` - 通知书列表(POST)
- `GET /api/notice/detail` - 通知书详情
- `GET /api/notice/stats` - 统计信息
- `GET /api/notice/expired` - 即将到期通知书
- `POST /api/notice/status` - 更新状态
- `POST /api/notice/delete` - 删除通知书
- `GET /api/notice/preview` - 预览通知书
- `GET /health` - 健康检查

## 3. 业务逻辑

### 3.1. 通知书唯一性处理

通知书的唯一性由**通知书编号** (`tongzhisbh`) 和**通知书类型** (`tongzhismc`) 联合确定。

#### 规则1：同一通知书编号 + 同一通知书类型 → 更新操作
- **条件**: `tongzhisbh` 和 `tongzhismc` 与现有记录相同。
- **操作**: 更新现有记录的所有字段，保留原有ID和创建时间，并清理旧附件记录后插入新附件。

#### 规则2：同一通知书编号 + 不同通知书类型 → 添加操作
- **条件**: `tongzhisbh` 相同，但 `tongzhismc` 不同于现有记录。
- **操作**: 创建新的通知书记录和对应的附件记录。

#### 规则3：全新的通知书编号 → 添加操作
- **条件**: `tongzhisbh` 在数据库中不存在。
- **操作**: 创建全新的通知书记录和对应的附件记录。

### 3.2. 费用计算模块

系统实现了两种费用计算模式：

1.  **简化模式**: 申请日期 + 30天。
2.  **专业模式**: 根据通知书类型计算具体的截止日期。

| 通知书类型  | 计算规则 |
|--------|------------------------------------|
| 第一次审查意见通知书 | 发文日期 + 4个月 + 15天 |
| 第二/三/四次审查意见通知书 | 申请日 + 2个月 + 15天 |
| 办理登记手续通知书 | 申请日 + 2个月 + 15天 |
| 缴费通知书  | 申请日 + 2个月 + 15天 |
| 其他类型通知书 | 申请日 + 30天 |





注意:
若为已授权的专利证书 类型判断
2021 2 31435217

1-发明
2-实用新型
3-外观


通知书---答复文件(答复提醒)
第一次审查意见通知书

申请编号
1-发明
2-实用新型
3-外观

仅限发明    发文日期 + 4个月
用 新型 外观 发文日期 + 2个月

第二/三/四次审查意见通知书 | 发文日期 + 2个月 |
办理登记手续通知书 | 申请日 + 2个月 |
缴费通知书  | 发文日期 + 2个月 |
其他类型通知书 | 发文日期 + 30天 |


缴费
申请月 2021-05-10      2022-05-10 绝限期2022-06-10   2023-06-10
实用新型 外观 发明 专利证书----(每年(申请月)+1月 年费)  绝限期







### 3.3. 文件处理功能
- **ZIP文件解析**: 支持
- **XML文件处理**: 支持
- **签名文件处理**: 支持
- **TIF文件扫描**: 功能已实现

## 4. 数据库架构

### 4.1. 数据库表结构

系统包含**10个核心数据库表**，所有表的模型都已在 `internal/model/` 目录中完整定义：

#### 通知书核心表 (3个)
- **`patent_notices`** - 专利通知书主表 (统一版本，功能完整)
  - 模型: `PatentNotice`
- **`patent_attachments`** - 专利附件表 (统一版本，支持TIF文件)
  - 模型: `PatentAttachment`
- **`notice_details`** - 通知书详细信息表
  - 模型: `NoticeDetail`

#### 费用管理表 (3个)
- **`patent_fee_records`** - 专利费用记录表
  - 模型: `PatentFeeRecord`
- **`patent_fee_schedules`** - 专利费用缴费计划表
  - 模型: `PatentFeeSchedule`
- **`fee_reminders`** - 缴费提醒记录表
  - 模型: `FeeReminder`

#### 业务关系表 (4个)
- **`patent_customers`** - 客户信息表
  - 模型: `PatentCustomer`
- **`patent_agents`** - 代理人信息表
  - 模型: `PatentAgent`
- **`patent_business`** - 业务关系表
  - 模型: `PatentBusiness`
- **`patent_media_files`** - 媒体文件表
  - 模型: `PatentMediaFile`

### 4.2. AutoMigrate配置

所有10个表的模型都已正确配置在数据库自动迁移中：

```go
// internal/db/db.go 和 config/database.go 中的AutoMigrate
err := DB.AutoMigrate(
    // 核心通知书相关表 (统一版本)
    &model.PatentNotice{},        // patent_notices
    &model.PatentAttachment{},    // patent_attachments
    &model.NoticeDetail{},        // notice_details
    
    // 费用相关表
    &model.PatentFeeRecord{},     // patent_fee_records
    &model.PatentFeeSchedule{},   // patent_fee_schedules
    &model.FeeReminder{},         // fee_reminders
    
    // 业务关系表
    &model.PatentCustomer{},      // patent_customers
    &model.PatentAgent{},         // patent_agents
    &model.PatentBusiness{},      // patent_business
    &model.PatentMediaFile{},     // patent_media_files
)
```

### 4.3. 模型文件结构

```
internal/model/
├── patent_models.go       # 通知书核心模型 + 业务关系模型
└── patent_fee_models.go   # 费用相关模型
```

所有模型都包含：
- 完整的字段定义和数据库标签
- 正确的表名映射 (`TableName()` 方法)
- JSON序列化标签
- 创建和更新时间戳
- 合适的索引定义

## 5. TIF文件支持

#### 🖼️ TIF文件处理能力
- **扫描功能**: 可递归扫描目录下的所有TIF文件
- **路径存储**: JSON格式存储在数据库中
- **支持格式**: `.tif`, `.tiff`, `.TIF`, `.TIFF`
- **测试验证**: 测试工具可正常工作

## 6. 系统优势 💪

- **高稳定性**: 完善的错误处理和事务性操作。
- **高性能**: 优化的数据库索引和查询。
- **业务逻辑完备**: 与Java版本一致，支持多种通知书类型和灵活的费用计算。
- **扩展性强**: 模块化设计和RESTful API。
- **技术亮点**: 业务逻辑对标Java、双模式费用计算、TIF文件支持。

## 7. 使用指南 📖

### 7.1. API版本使用
```bash
# 启动API服务器
make run-api

# 或直接运行
./patent-api
```

### 7.2. 编译选项
```bash
# 编译所有版本
make build

# 仅编译API版本
make build-api

# 清理编译文件
make clean

# 创建发布包
make release
```

## 8. 下一步工作建议 📋

### 8.1. 高优先级 🔥
- **TIF文件集成完善**: 在上传ZIP时自动扫描和保存TIF文件路径，并在通知书详情API中返回TIF文件信息，添加TIF文件预览功能。
- **附件管理增强**: 完善附件与TIF文件的关联，优化附件表数据结构，添加附件下载功能。

### 8.2. 中优先级 ⚡
- **用户体验优化**: 添加批量操作、搜索过滤和导出功能。
- **监控和日志**: 添加操作日志记录、系统监控指标和性能监控。

### 8.3. 低优先级 💡
- **高级功能**: 添加用户权限管理、消息通知系统、数据备份策略。

## 9. 测试验证状态 ✅

### 9.1. API功能测试
- **API功能**: 全部端点测试通过
- **数据库操作**: 增删改查功能正常
- **TIF文件扫描**: 功能验证通过
- **业务逻辑**: 符合需求规范
- **错误处理**: 异常情况处理完善

---
**总结**: 系统核心功能已全部实现并正常运行，提供了API版本，具备生产环境部署条件。 