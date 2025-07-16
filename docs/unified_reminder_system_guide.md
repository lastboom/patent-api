# 统一提醒系统使用指南

## 📋 系统概述

统一提醒系统是一个集成的专利管理提醒解决方案，将专利缴费提醒和通知书提醒功能合并到一个统一的平台中。该系统提供灵活的规则配置、多通道通知发送和完整的提醒生命周期管理。

## 🎯 核心功能

### 1. 提醒类型
- **缴费提醒 (Fee Reminders)**: 专利年费、维持费、滞纳金等缴费事项
- **通知书提醒 (Notice Reminders)**: 通知书答复期限、转发、告知等事项

### 2. 提醒分类

#### 缴费提醒分类
- `annual_fee`: 年费提醒
- `maintenance_fee`: 维持费提醒  
- `late_fee`: 滞纳金提醒
- `restoration_fee`: 恢复费提醒
- `application_fee`: 申请费提醒

#### 通知书提醒分类
- `response`: 答复提醒（审查意见、补正、驳回等）
- `forward`: 转发提醒
- `inform`: 告知提醒
- `time_sensitive`: 时效性提醒

### 3. 优先级等级
- `low`: 低优先级
- `normal`: 普通优先级
- `high`: 高优先级
- `urgent`: 紧急优先级
- `critical`: 危急优先级

### 4. 提醒状态
- `pending`: 待处理
- `active`: 活跃
- `sent`: 已发送
- `read`: 已读
- `expired`: 已过期
- `cancelled`: 已取消

## 🚀 快速开始

### 1. 初始化系统

```bash
# 创建数据库表
sqlite3 patent.db < scripts/create_unified_reminder_tables.sql

# 初始化默认规则
curl -X POST http://localhost:8080/api/unified-reminders/rules/init
```

### 2. 查看默认规则

```bash
# 获取所有规则
curl http://localhost:8080/api/unified-reminders/rules

# 获取缴费提醒规则
curl http://localhost:8080/api/unified-reminders/rules/type/fee

# 获取通知书提醒规则
curl http://localhost:8080/api/unified-reminders/rules/type/notice
```

### 3. 生成提醒

```bash
# 生成缴费提醒
curl -X POST http://localhost:8080/api/unified-reminders/generate/fee

# 生成通知书提醒
curl -X POST http://localhost:8080/api/unified-reminders/generate/notice

# 处理待处理提醒
curl -X POST http://localhost:8080/api/unified-reminders/process
```

## 📚 API 接口文档

### 提醒规则管理

#### 创建提醒规则
```http
POST /api/unified-reminders/rules
Content-Type: application/json

{
  "rule_name": "自定义年费提醒",
  "rule_code": "custom_annual_reminder",
  "reminder_type": "fee",
  "category": "annual_fee",
  "advance_days": 45,
  "priority": "high",
  "notification_types": "email,sms,wechat",
  "description": "自定义年费提醒规则"
}
```

#### 获取规则列表
```http
GET /api/unified-reminders/rules
GET /api/unified-reminders/rules/active
GET /api/unified-reminders/rules/type/{type}
```

#### 更新规则
```http
PUT /api/unified-reminders/rules/{id}
Content-Type: application/json

{
  "rule_name": "更新后的规则名称",
  "advance_days": 60,
  "priority": "urgent"
}
```

#### 删除规则
```http
DELETE /api/unified-reminders/rules/{id}
```

### 提醒记录管理

#### 创建提醒记录
```http
POST /api/unified-reminders
Content-Type: application/json

{
  "shenqingbh": "202010123456.7",
  "reminder_type": "fee",
  "category": "annual_fee",
  "rule_code": "fee_annual_reminder",
  "subject": "专利年费缴费提醒",
  "content": "申请号202010123456.7的年费将于2024-12-31到期",
  "due_date": "2024-12-31T00:00:00Z",
  "priority": "high"
}
```

#### 获取提醒记录
```http
GET /api/unified-reminders
GET /api/unified-reminders/{id}
GET /api/unified-reminders/shenqingbh/{shenqingbh}
```

#### 查询参数
- `page`: 页码 (默认: 1)
- `page_size`: 每页数量 (默认: 20)
- `shenqingbh`: 申请号
- `reminder_type`: 提醒类型 (fee/notice)
- `category`: 提醒分类
- `priority`: 优先级
- `status`: 状态
- `start_date`: 开始日期 (YYYY-MM-DD)
- `end_date`: 结束日期 (YYYY-MM-DD)
- `batch_id`: 批次ID

#### 更新提醒状态
```http
PUT /api/unified-reminders/{id}/status?status=sent
```

#### 删除提醒记录
```http
DELETE /api/unified-reminders/{id}
```

### 批量操作

#### 生成缴费提醒
```http
POST /api/unified-reminders/generate/fee
```

#### 生成通知书提醒
```http
POST /api/unified-reminders/generate/notice
```

#### 处理待处理提醒
```http
POST /api/unified-reminders/process
```

## 🔧 配置说明

### 1. 通知类型配置

系统支持多种通知类型：
- `email`: 邮件通知
- `sms`: 短信通知
- `wechat`: 微信通知
- `system`: 系统内通知
- `webhook`: Webhook通知

### 2. 规则配置示例

#### 缴费提醒规则
```json
{
  "rule_name": "年费缴费提醒",
  "rule_code": "fee_annual_reminder",
  "reminder_type": "fee",
  "category": "annual_fee",
  "advance_days": 30,
  "priority": "high",
  "notification_types": "email,sms,system",
  "description": "专利年费缴费提醒，提前30天通知"
}
```

#### 通知书提醒规则
```json
{
  "rule_name": "审查意见通知书答复提醒",
  "rule_code": "notice_response_reminder",
  "reminder_type": "notice",
  "category": "response",
  "advance_days": 7,
  "priority": "urgent",
  "notification_types": "email,sms,wechat,system",
  "description": "审查意见通知书答复期限提醒，提前7天通知"
}
```

## 📊 监控和统计

### 1. 查看统计信息

提醒记录列表接口会返回统计信息：
```json
{
  "code": 200,
  "message": "获取提醒记录列表成功",
  "data": {
    "list": [...],
    "total": 100,
    "stats": {
      "total_reminders": 100,
      "pending_reminders": 20,
      "active_reminders": 10,
      "sent_reminders": 60,
      "expired_reminders": 10,
      "by_type": {
        "fee": 60,
        "notice": 40
      },
      "by_category": {
        "annual_fee": 30,
        "response": 25
      },
      "by_priority": {
        "high": 40,
        "urgent": 20
      },
      "recent_24_hours": 5,
      "recent_week": 25
    }
  }
}
```

### 2. 数据库视图

系统提供以下视图用于统计查询：
- `v_unified_reminder_stats`: 提醒统计视图
- `v_pending_reminders`: 待处理提醒视图

## 🔄 工作流程

### 1. 提醒生成流程

```mermaid
graph TD
    A[数据源] --> B[规则匹配]
    B --> C[生成提醒记录]
    C --> D[设置计划发送时间]
    D --> E[保存到数据库]
```

### 2. 提醒处理流程

```mermaid
graph TD
    A[定时任务] --> B[查询待处理提醒]
    B --> C[更新状态为活跃]
    C --> D[创建通知记录]
    D --> E[发送通知]
    E --> F[更新发送状态]
    F --> G[记录发送时间]
```

### 3. 通知发送流程

```mermaid
graph TD
    A[提醒记录] --> B[获取通知类型]
    B --> C[创建通知]
    C --> D[发送邮件]
    C --> E[发送短信]
    C --> F[发送微信]
    C --> G[系统通知]
    D --> H[更新状态]
    E --> H
    F --> H
    G --> H
```

## 🛠️ 部署和维护

### 1. 数据库维护

```sql
-- 清理过期提醒记录
DELETE FROM unified_reminder_records 
WHERE status = 'expired' AND created_at < date('now', '-30 days');

-- 清理失败的重试记录
DELETE FROM unified_reminder_records 
WHERE retry_count > 5 AND status = 'pending';

-- 更新过期状态
UPDATE unified_reminder_records 
SET status = 'expired' 
WHERE due_date < datetime('now') AND status = 'pending';
```

### 2. 定时任务配置

建议配置以下定时任务：

```bash
# 每小时生成提醒
0 * * * * curl -X POST http://localhost:8080/api/unified-reminders/generate/fee
0 * * * * curl -X POST http://localhost:8080/api/unified-reminders/generate/notice

# 每5分钟处理待处理提醒
*/5 * * * * curl -X POST http://localhost:8080/api/unified-reminders/process

# 每天清理过期数据
0 2 * * * sqlite3 patent.db "DELETE FROM unified_reminder_records WHERE status = 'expired' AND created_at < date('now', '-30 days');"
```

### 3. 性能优化

- 定期清理过期和失败的提醒记录
- 为常用查询字段创建索引
- 使用数据库视图优化统计查询
- 配置合理的重试策略

## 🚨 故障排除

### 1. 常见问题

**Q: 提醒没有生成？**
A: 检查数据源是否正确，规则是否匹配，以及生成接口是否正常调用。

**Q: 通知没有发送？**
A: 检查通知配置是否正确，网络连接是否正常，以及通知服务是否可用。

**Q: 提醒状态不正确？**
A: 检查处理流程是否正常，数据库连接是否稳定。

### 2. 日志查看

```bash
# 查看应用日志
tail -f logs/app.log

# 查看错误日志
grep "ERROR" logs/app.log

# 查看提醒相关日志
grep "reminder" logs/app.log
```

### 3. 数据库检查

```sql
-- 检查规则状态
SELECT * FROM unified_reminder_rules WHERE is_active = 1;

-- 检查待处理提醒
SELECT * FROM v_pending_reminders;

-- 检查统计信息
SELECT * FROM v_unified_reminder_stats;
```

## 📞 技术支持

如有问题，请联系技术支持团队或查看相关文档：
- API文档: `/swagger/index.html`
- 数据库文档: `docs/database_schema.md`
- 部署文档: `docs/deployment_guide.md` 