# 专利缴费通知模块使用指南

## 📋 模块概述

专利缴费通知模块是一个功能完整的多渠道通知系统，支持邮件、短信、微信、系统通知、Webhook等多种通知方式，为专利管理系统提供智能化的缴费提醒服务。

## 🚀 主要特性

### ✨ 多渠道通知支持
- **📧 邮件通知**: SMTP邮件发送，支持HTML格式
- **📱 短信通知**: 支持阿里云、腾讯云等主流短信服务商
- **💬 微信通知**: 企业微信、微信公众号消息推送
- **🔔 系统通知**: 站内消息通知
- **📞 电话通知**: 语音通知（待扩展）
- **📮 邮寄通知**: 纸质通知（待扩展）
- **🔗 Webhook通知**: HTTP回调通知
- **💼 钉钉通知**: 钉钉群消息、工作通知
- **📡 Telegram通知**: Telegram Bot消息
- **📲 推送通知**: 移动端推送

### 🎯 智能提醒规则
- **定时提醒**: 缴费截止前7天、3天、1天自动提醒
- **条件触发**: 根据缴费状态、专利类型等条件触发
- **优先级管理**: 支持低、普通、高、紧急、危急五个级别
- **批量处理**: 支持批量创建和发送通知
- **重试机制**: 发送失败自动重试，可配置重试次数和间隔

### 📊 统计分析
- **发送统计**: 发送总数、成功率、失败率统计
- **阅读统计**: 通知阅读率、阅读时间分析
- **类型统计**: 按通知类型分组统计
- **时间趋势**: 按日期统计发送趋势
- **性能监控**: 平均送达时间监控

### 🔧 管理功能
- **模板管理**: 灵活的通知模板系统，支持变量替换
- **配置管理**: 通知渠道配置，支持多服务商切换
- **规则管理**: 可视化的通知规则配置
- **队列管理**: 通知队列监控和管理
- **订阅管理**: 用户通知偏好设置

## 📚 核心概念

### 通知模板 (NotificationTemplate)
通知内容的模板，支持变量替换，可配置不同通知类型的模板。

**常用变量**:
- `{{recipient_name}}`: 收件人姓名
- `{{patent_title}}`: 专利标题
- `{{shenqingbh}}`: 申请号
- `{{fee_type}}`: 费用类型
- `{{fee_amount}}`: 费用金额
- `{{due_date}}`: 截止日期
- `{{remaining_days}}`: 剩余天数

### 通知配置 (NotificationConfig)
通知渠道的配置信息，包括服务商设置、重试策略、速率限制等。

### 通知规则 (NotificationRule)
定义何时、如何发送通知的业务规则，支持多种触发条件。

### 通知记录 (NotificationRecord)
每条通知的详细记录，包括发送状态、时间、重试次数等。

## 🛠️ 安装配置

### 1. 数据库初始化

```bash
# 执行SQL脚本创建通知相关表
mysql -u username -p database_name < scripts/create_notification_tables.sql
```

### 2. 启用通知模块

在 `routes/route.go` 中取消注释通知相关路由：

```go
// 创建通知控制器
notificationService := service.NewNotificationService(db)
notificationController := controller.NewNotificationController(notificationService)
templateController := controller.NewTemplateController(notificationService)

// 通知管理接口
http.HandleFunc("/api/notification/create", middleware.CORSMiddleware(notificationController.CreateNotification))
http.HandleFunc("/api/notification/batch-create", middleware.CORSMiddleware(notificationController.CreateBatchNotification))
// ... 其他路由
```

### 3. 配置通知服务商

#### 邮件配置 (SMTP)
```json
{
  "host": "smtp.qq.com",
  "port": 587,
  "username": "your-email@qq.com",
  "password": "your-auth-code",
  "from": "noreply@yourcompany.com"
}
```

#### 短信配置 (阿里云)
```json
{
  "access_key": "your-access-key",
  "access_secret": "your-access-secret",
  "sign_name": "专利管理",
  "template_code": "SMS_123456789"
}
```

#### 微信配置 (企业微信)
```json
{
  "corp_id": "your-corp-id",
  "corp_secret": "your-corp-secret",
  "agent_id": "your-agent-id"
}
```

## 📖 API接口说明

### 1. 创建通知

**POST** `/api/notification/create`

```json
{
  "shenqingbh": "202012345678.9",
  "fee_record_id": 123,
  "type": "email",
  "priority": "normal",
  "recipient": "user@example.com",
  "subject": "专利缴费提醒",
  "content": "您的专利即将到期，请及时缴费。",
  "scheduled_time": "2024-12-20T10:00:00Z",
  "template_code": "fee_reminder_email",
  "template_vars": {
    "recipient_name": "张三",
    "patent_title": "一种新型发明",
    "fee_amount": "1200.00",
    "due_date": "2024-12-25",
    "remaining_days": "5"
  }
}
```

### 2. 批量创建通知

**POST** `/api/notification/batch-create`

```json
{
  "batch_id": "batch_20241219_001",
  "priority": "high",
  "scheduled_time": "2024-12-20T09:00:00Z",
  "notifications": [
    {
      "shenqingbh": "202012345678.9",
      "type": "email",
      "recipient": "user1@example.com",
      "template_code": "fee_reminder_email",
      "template_vars": {...}
    },
    {
      "shenqingbh": "202012345679.0",
      "type": "sms",
      "recipient": "13800138000",
      "template_code": "fee_reminder_sms",
      "template_vars": {...}
    }
  ]
}
```

### 3. 获取通知列表

**GET** `/api/notification/list?page=1&page_size=20&type=email&status=sent`

查询参数：
- `page`: 页码
- `page_size`: 每页数量
- `shenqingbh`: 申请号
- `type`: 通知类型
- `status`: 通知状态
- `priority`: 优先级
- `recipient`: 收件人
- `batch_id`: 批次ID
- `start_date`: 开始日期
- `end_date`: 结束日期

### 4. 发送通知

**POST** `/api/notification/send/{id}`

手动发送指定ID的通知。

### 5. 获取通知统计

**GET** `/api/notification/stats`

返回通知发送统计信息。

### 6. 处理通知队列

**POST** `/api/notification/process-queue`

手动触发通知队列处理。

## 🎨 模板系统

### 模板语法

使用 `{{变量名}}` 的格式在模板中插入动态内容。

### 邮件模板示例

```html
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>专利缴费提醒</title>
</head>
<body>
    <h2>专利缴费提醒</h2>
    <p>尊敬的 {{recipient_name}}：</p>
    <p>您的专利"{{patent_title}}"（申请号：{{shenqingbh}}）即将到期，请及时缴费。</p>
    
    <table border="1" style="border-collapse: collapse;">
        <tr><td>费用类型</td><td>{{fee_type}}</td></tr>
        <tr><td>费用金额</td><td>{{fee_amount}}元</td></tr>
        <tr><td>缴费截止日期</td><td>{{due_date}}</td></tr>
        <tr><td>剩余天数</td><td>{{remaining_days}}天</td></tr>
    </table>
    
    <p>请登录系统查看详细信息并完成缴费。</p>
    <p><em>此邮件为系统自动发送，请勿回复。</em></p>
</body>
</html>
```

### 短信模板示例

```text
【专利管理】您的专利{{shenqingbh}}即将到期，{{fee_type}}{{fee_amount}}元，截止{{due_date}}，剩余{{remaining_days}}天，请及时缴费。
```

## ⚙️ 配置说明

### 通知类型配置

| 类型 | 说明 | 服务商支持 |
|------|------|------------|
| email | 邮件通知 | SMTP、SendGrid、Amazon SES |
| sms | 短信通知 | 阿里云、腾讯云、华为云 |
| wechat | 微信通知 | 企业微信、微信公众号 |
| system | 系统通知 | 内置系统 |
| webhook | Webhook | HTTP/HTTPS |
| dingtalk | 钉钉通知 | 钉钉开放平台 |
| telegram | Telegram | Telegram Bot API |
| push | 推送通知 | 极光推送、个推 |

### 优先级说明

| 优先级 | 说明 | 处理顺序 | 重试策略 |
|--------|------|----------|----------|
| critical | 危急 | 最高 | 立即重试，最多5次 |
| urgent | 紧急 | 高 | 5分钟后重试，最多3次 |
| high | 高 | 中高 | 10分钟后重试，最多3次 |
| normal | 普通 | 中 | 30分钟后重试，最多2次 |
| low | 低 | 低 | 1小时后重试，最多1次 |

## 🔄 自动化流程

### 定时任务

系统会自动执行以下定时任务：

1. **缴费提醒检查**: 每天检查即将到期的专利，自动创建提醒通知
2. **队列处理**: 每分钟处理一次通知队列
3. **统计更新**: 每小时更新通知统计数据
4. **数据清理**: 每天凌晨清理过期的通知记录

### 触发规则

- **7天提醒**: 缴费截止前7天发送邮件和短信提醒
- **3天提醒**: 缴费截止前3天发送多渠道高优先级提醒
- **1天提醒**: 缴费截止前1天发送紧急提醒
- **逾期提醒**: 缴费逾期后发送危急提醒

## 📊 监控和维护

### 日志监控

系统会记录以下日志：
- 通知创建日志
- 发送成功/失败日志
- 重试日志
- 错误日志

### 性能监控

- 发送成功率
- 平均响应时间
- 队列积压情况
- 服务商API调用统计

### 数据维护

```sql
-- 查看通知发送统计
SELECT * FROM notification_statistics 
WHERE date >= DATE_SUB(CURDATE(), INTERVAL 7 DAY);

-- 清理90天前的通知记录
CALL CleanupOldNotifications(90);

-- 查看待处理的通知
SELECT * FROM notification_overview 
WHERE status = 'pending' AND scheduled_time <= NOW();
```

## 🔧 故障排除

### 常见问题

1. **邮件发送失败**
   - 检查SMTP配置是否正确
   - 确认邮箱授权码设置
   - 检查网络连接和防火墙设置

2. **短信发送失败**
   - 验证短信服务商配置
   - 检查短信模板是否审核通过
   - 确认账户余额充足

3. **通知队列积压**
   - 检查服务商API是否正常
   - 增加队列处理频率
   - 优化通知内容和模板

### 调试技巧

```bash
# 查看最近的错误日志
tail -f logs/notification.log | grep ERROR

# 手动处理队列
curl -X POST http://localhost:8080/api/notification/process-queue

# 测试通知发送
curl -X POST http://localhost:8080/api/notification/send/123
```

## 🚀 扩展开发

### 添加新的通知类型

1. 在 `model/patent_fee_models.go` 中添加新的通知类型常量
2. 在 `service/notification_service.go` 中实现发送逻辑
3. 添加相应的配置模板和规则

### 自定义通知模板

1. 创建新的模板记录
2. 定义模板变量
3. 在业务逻辑中使用模板

### 集成第三方服务

1. 实现相应的服务接口
2. 添加配置参数
3. 注册到通知服务中

## 📞 技术支持

如有问题，请联系开发团队或查看项目文档。

---

**版本**: v1.0.0  
**更新时间**: 2024-12-19  
**维护者**: 专利管理系统开发团队 