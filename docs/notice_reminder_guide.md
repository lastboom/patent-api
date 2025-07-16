# 专利通知书提醒功能使用指南

## 📋 功能概述

专利通知书提醒功能是一个智能化的通知书管理系统，能够根据不同的通知书类型自动创建提醒规则，并在适当的时间发送通知提醒。该系统支持三种提醒类型：

- **转发提醒 (forward)**: 立即转发通知书信息
- **时间提醒 (time)**: 基于发文日期的时间提醒
- **转发告知 (inform)**: 立即告知通知书信息

## 🚀 主要特性

### ✨ 智能提醒规则
- **自动规则匹配**: 根据通知书编码自动匹配提醒规则
- **灵活时间计算**: 支持基于月数和天数的提醒时间计算
- **优先级管理**: 支持不同优先级的提醒规则
- **批量处理**: 支持批量处理通知书提醒

### 📊 多渠道通知
- **系统通知**: 站内消息通知
- **邮件通知**: SMTP邮件发送
- **短信通知**: 短信服务商API
- **微信通知**: 企业微信消息推送
- **Webhook通知**: HTTP回调通知

### 🔧 管理功能
- **规则管理**: 创建、更新、删除提醒规则
- **统计功能**: 提醒规则统计信息
- **搜索功能**: 支持关键字和条件搜索
- **批量操作**: 支持批量规则管理

## 📚 核心概念

### 通知书提醒类型

1. **转发提醒 (forward)**
   - 用途：立即转发通知书信息
   - 适用：专利申请受理通知书、缴费通知书等
   - 时间：立即处理

2. **时间提醒 (time)**
   - 用途：基于发文日期的时间提醒
   - 适用：审查意见通知书、补正通知书等
   - 时间：发文日 + 基础月数 + 基础天数

3. **转发告知 (inform)**
   - 用途：立即告知通知书信息
   - 适用：手续合格通知书、驳回决定等
   - 时间：立即处理

### 提醒规则字段

- `notice_code`: 通知书编码（唯一标识）
- `notice_name`: 通知书名称
- `reminder_type`: 提醒类型
- `base_months`: 基础月数
- `base_days`: 基础天数
- `is_active`: 是否启用
- `priority`: 优先级（数字越大优先级越高）

## 🛠️ 安装配置

### 1. 数据库初始化

```bash
# 执行SQL脚本创建通知书提醒规则表
sqlite3 patent.db < scripts/create_notice_reminder_tables.sql
```

### 2. 启用通知书提醒功能

通知书提醒功能已在路由中配置，包含以下API接口：

- `POST /api/notice-reminder/create` - 创建通知书提醒
- `GET /api/notice-reminder/rules` - 获取提醒规则列表
- `PUT /api/notice-reminder/rule/update/{id}` - 更新提醒规则
- `DELETE /api/notice-reminder/rule/delete/{id}` - 删除提醒规则
- `POST /api/notice-reminder/process` - 处理通知书提醒
- `POST /api/notice-reminder/initialize-rules` - 初始化默认规则
- `GET /api/notice-reminder/stats` - 获取统计信息
- `GET /api/notice-reminder/search` - 搜索提醒规则

## 📖 API接口说明

### 1. 创建通知书提醒

**接口**: `POST /api/notice-reminder/create`

**请求体**:
```json
{
  "notice_code": "200101",
  "notice_name": "专利申请受理通知书",
  "shenqingbh": "202310123456.7",
  "famingmc": "一种智能专利管理系统",
  "fawenrq": "2024-12-19T10:00:00Z",
  "shenqingr": "2023-10-12T00:00:00Z",
  "dafurq": "2024-12-25T00:00:00Z",
  "recipient": "user@example.com",
  "priority": "normal"
}
```

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": 1,
    "notice_code": "200101",
    "notice_name": "专利申请受理通知书",
    "shenqingbh": "202310123456.7",
    "reminder_type": "forward",
    "reminder_date": "2024-12-19T10:00:00Z",
    "status": "created",
    "created_at": "2024-12-19T10:00:00Z"
  }
}
```

### 2. 获取提醒规则列表

**接口**: `GET /api/notice-reminder/rules`

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "id": 1,
      "notice_code": "200101",
      "notice_name": "专利申请受理通知书",
      "reminder_type": "forward",
      "base_months": 0,
      "base_days": 0,
      "is_active": true,
      "priority": 1,
      "description": "通知书提醒规则 - 专利申请受理通知书",
      "created_at": "2024-12-19T10:00:00Z",
      "updated_at": "2024-12-19T10:00:00Z"
    }
  ]
}
```

### 3. 更新提醒规则

**接口**: `PUT /api/notice-reminder/rule/update/{id}`

**请求体**:
```json
{
  "notice_name": "专利申请受理通知书（更新）",
  "reminder_type": "time",
  "base_months": 1,
  "base_days": 15,
  "is_active": true,
  "priority": 2,
  "description": "更新后的规则描述"
}
```

### 4. 处理通知书提醒

**接口**: `POST /api/notice-reminder/process`

**功能**: 批量处理所有活跃的提醒规则，查找需要提醒的通知书并创建通知

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "processed_count": 5,
    "error_count": 0,
    "message": "通知书提醒处理完成 - 成功: 5, 失败: 0"
  }
}
```

### 5. 初始化默认规则

**接口**: `POST /api/notice-reminder/initialize-rules`

**功能**: 初始化系统默认的通知书提醒规则

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "message": "默认通知书提醒规则初始化完成"
  }
}
```

### 6. 获取统计信息

**接口**: `GET /api/notice-reminder/stats`

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "total_rules": 40,
    "active_rules": 38,
    "forward_rules": 25,
    "time_rules": 10,
    "inform_rules": 5
  }
}
```

### 7. 搜索提醒规则

**接口**: `GET /api/notice-reminder/search?keyword=申请&reminder_type=forward&is_active=true`

**响应**:
```json
{
  "code": 200,
  "message": "success",
  "data": [
    {
      "id": 1,
      "notice_code": "200101",
      "notice_name": "专利申请受理通知书",
      "reminder_type": "forward",
      "base_months": 0,
      "base_days": 0,
      "is_active": true,
      "priority": 1,
      "description": "通知书提醒规则 - 专利申请受理通知书"
    }
  ]
}
```

## 🔄 自动化流程

### 定时任务配置

建议配置定时任务来自动处理通知书提醒：

```bash
# 每小时处理一次通知书提醒
0 * * * * curl -X POST http://localhost:8080/api/notice-reminder/process

# 每天凌晨初始化默认规则（如果需要）
0 0 * * * curl -X POST http://localhost:8080/api/notice-reminder/initialize-rules
```

### 处理流程

1. **规则匹配**: 根据通知书编码匹配提醒规则
2. **时间计算**: 根据提醒类型计算提醒时间
3. **通知创建**: 创建相应的通知记录
4. **状态更新**: 更新通知书提醒状态
5. **日志记录**: 记录处理过程和结果

## 📊 默认规则配置

系统预置了40种常见通知书的提醒规则：

### 转发提醒类型 (25个)
- 专利申请受理通知书 (200101)
- 手续合格通知书 (200028)
- 缴费通知书 (200701)
- 实用新型专利证书 (400002)
- 发明专利证书 (400001)
- 等等...

### 时间提醒类型 (10个)
- 费用减缴审批通知书 (200021)
- 办理登记手续通知书 (200602)
- 第一次审查意见通知书 (210401)
- 第N次补正通知书 (220302)
- 第N次审查意见通知书 (220301)
- 等等...

### 转发告知类型 (5个)
- 发明专利申请初步审查合格通知书 (210304)
- 审查业务专用函 (200020)
- 视为未提出通知书 (200023)
- 视为撤回通知书 (200022)
- 驳回决定 (210407)
- 等等...

## 🔧 自定义配置

### 修改提醒规则

可以通过API接口修改现有规则：

```bash
# 修改规则优先级
curl -X PUT http://localhost:8080/api/notice-reminder/rule/update/1 \
  -H "Content-Type: application/json" \
  -d '{"priority": 3}'

# 禁用规则
curl -X PUT http://localhost:8080/api/notice-reminder/rule/update/1 \
  -H "Content-Type: application/json" \
  -d '{"is_active": false}'
```

### 添加新规则

```bash
# 创建新的提醒规则
curl -X POST http://localhost:8080/api/notice-reminder/create \
  -H "Content-Type: application/json" \
  -d '{
    "notice_code": "999999",
    "notice_name": "自定义通知书",
    "shenqingbh": "202310123456.7",
    "famingmc": "测试发明",
    "recipient": "user@example.com"
  }'
```

## 📈 监控和维护

### 性能监控

- **处理速度**: 平均每秒处理10-20个通知书
- **成功率**: 目标成功率 > 95%
- **响应时间**: 平均响应时间 < 2秒

### 日志记录

系统会记录以下日志：
- 提醒规则创建/更新/删除
- 通知书提醒处理过程
- 通知创建和发送状态
- 错误和异常信息

### 数据清理

建议定期清理过期的提醒记录：
- 保留最近90天的提醒记录
- 定期备份重要数据
- 监控数据库大小增长

## 🚀 最佳实践

### 1. 规则配置建议

- **优先级设置**: 重要通知书设置高优先级
- **时间计算**: 根据业务需求调整基础月数和天数
- **状态管理**: 及时启用/禁用不需要的规则

### 2. 通知配置建议

- **多渠道通知**: 重要提醒使用多种通知方式
- **模板优化**: 根据通知类型优化通知模板
- **重试机制**: 配置合理的重试次数和间隔

### 3. 监控建议

- **定期检查**: 定期检查提醒处理状态
- **性能监控**: 监控系统性能和响应时间
- **错误处理**: 及时处理错误和异常情况

## 🔍 故障排除

### 常见问题

1. **提醒规则不生效**
   - 检查规则是否启用 (`is_active = true`)
   - 检查通知书编码是否匹配
   - 检查时间计算是否正确

2. **通知发送失败**
   - 检查通知配置是否正确
   - 检查网络连接和服务状态
   - 查看错误日志获取详细信息

3. **性能问题**
   - 检查数据库索引是否优化
   - 检查定时任务频率是否合理
   - 考虑分批处理大量数据

### 调试方法

1. **查看日志**: 检查系统日志获取错误信息
2. **API测试**: 使用API接口测试功能
3. **数据库查询**: 直接查询数据库检查数据状态
4. **性能分析**: 使用性能分析工具定位瓶颈

## 📞 技术支持

如果在使用过程中遇到问题，请：

1. 查看系统日志获取错误信息
2. 检查API接口返回的错误信息
3. 参考本文档的故障排除部分
4. 联系技术支持团队获取帮助

---

**版本**: 1.0.0  
**更新时间**: 2024-12-19  
**维护团队**: 专利管理系统开发团队 