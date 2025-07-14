-- 专利缴费通知模块数据表创建脚本 (SQLite版本)
-- 创建时间: 2024-12-19
-- 说明: 支持多种通知方式的专利缴费提醒系统

-- 1. 通知模板表
CREATE TABLE IF NOT EXISTS notification_templates (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    template_name VARCHAR(100) NOT NULL,
    template_code VARCHAR(50) NOT NULL UNIQUE,
    type VARCHAR(20) NOT NULL,
    subject VARCHAR(200),
    content TEXT NOT NULL,
    variables TEXT, -- JSON格式
    is_active BOOLEAN DEFAULT 1,
    description TEXT,
    created_by VARCHAR(50),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_notification_templates_template_code ON notification_templates(template_code);
CREATE INDEX IF NOT EXISTS idx_notification_templates_type ON notification_templates(type);
CREATE INDEX IF NOT EXISTS idx_notification_templates_is_active ON notification_templates(is_active);

-- 2. 通知配置表
CREATE TABLE IF NOT EXISTS notification_configs (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    config_name VARCHAR(100) NOT NULL,
    type VARCHAR(20) NOT NULL,
    provider VARCHAR(50),
    settings TEXT, -- JSON格式
    is_default BOOLEAN DEFAULT 0,
    is_active BOOLEAN DEFAULT 1,
    max_retries INTEGER DEFAULT 3,
    retry_interval INTEGER DEFAULT 5,
    rate_limit INTEGER DEFAULT 100,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_notification_configs_type ON notification_configs(type);
CREATE INDEX IF NOT EXISTS idx_notification_configs_is_default ON notification_configs(is_default);
CREATE INDEX IF NOT EXISTS idx_notification_configs_is_active ON notification_configs(is_active);

-- 3. 通知规则表
CREATE TABLE IF NOT EXISTS notification_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    rule_name VARCHAR(100) NOT NULL,
    rule_code VARCHAR(50) NOT NULL UNIQUE,
    trigger_type VARCHAR(20) NOT NULL,
    trigger_condition TEXT, -- JSON格式
    notification_types VARCHAR(200),
    template_id INTEGER,
    priority VARCHAR(20) DEFAULT 'normal',
    advance_days INTEGER DEFAULT 7,
    is_active BOOLEAN DEFAULT 1,
    description TEXT,
    created_by VARCHAR(50),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (template_id) REFERENCES notification_templates(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_notification_rules_rule_code ON notification_rules(rule_code);
CREATE INDEX IF NOT EXISTS idx_notification_rules_trigger_type ON notification_rules(trigger_type);
CREATE INDEX IF NOT EXISTS idx_notification_rules_is_active ON notification_rules(is_active);

-- 4. 通知记录表（核心表）
CREATE TABLE IF NOT EXISTS notification_records (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    batch_id VARCHAR(50),
    shenqingbh VARCHAR(100),
    fee_record_id INTEGER,
    rule_id INTEGER,
    template_id INTEGER,
    type VARCHAR(20) NOT NULL,
    priority VARCHAR(20) DEFAULT 'normal',
    recipient VARCHAR(200) NOT NULL,
    subject VARCHAR(200),
    content TEXT NOT NULL,
    status VARCHAR(20) DEFAULT 'pending',
    scheduled_time DATETIME NOT NULL,
    sent_time DATETIME,
    read_time DATETIME,
    retry_count INTEGER DEFAULT 0,
    error_message TEXT,
    external_id VARCHAR(100),
    metadata TEXT, -- JSON格式
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (rule_id) REFERENCES notification_rules(id) ON DELETE SET NULL,
    FOREIGN KEY (template_id) REFERENCES notification_templates(id) ON DELETE SET NULL,
    FOREIGN KEY (fee_record_id) REFERENCES patent_fee_records(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_notification_records_batch_id ON notification_records(batch_id);
CREATE INDEX IF NOT EXISTS idx_notification_records_shenqingbh ON notification_records(shenqingbh);
CREATE INDEX IF NOT EXISTS idx_notification_records_fee_record_id ON notification_records(fee_record_id);
CREATE INDEX IF NOT EXISTS idx_notification_records_type ON notification_records(type);
CREATE INDEX IF NOT EXISTS idx_notification_records_status ON notification_records(status);
CREATE INDEX IF NOT EXISTS idx_notification_records_priority ON notification_records(priority);
CREATE INDEX IF NOT EXISTS idx_notification_records_scheduled_time ON notification_records(scheduled_time);
CREATE INDEX IF NOT EXISTS idx_notification_records_created_at ON notification_records(created_at);

-- 5. 通知订阅表
CREATE TABLE IF NOT EXISTS notification_subscriptions (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    user_id VARCHAR(50),
    shenqingbh VARCHAR(100),
    type VARCHAR(20) NOT NULL,
    endpoint VARCHAR(200) NOT NULL,
    is_active BOOLEAN DEFAULT 1,
    advance_days INTEGER DEFAULT 7,
    preferences TEXT, -- JSON格式
    verification_code VARCHAR(100),
    is_verified BOOLEAN DEFAULT 0,
    verified_at DATETIME,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_notification_subscriptions_user_id ON notification_subscriptions(user_id);
CREATE INDEX IF NOT EXISTS idx_notification_subscriptions_shenqingbh ON notification_subscriptions(shenqingbh);
CREATE INDEX IF NOT EXISTS idx_notification_subscriptions_type ON notification_subscriptions(type);
CREATE INDEX IF NOT EXISTS idx_notification_subscriptions_is_active ON notification_subscriptions(is_active);
CREATE INDEX IF NOT EXISTS idx_notification_subscriptions_is_verified ON notification_subscriptions(is_verified);

-- 6. 通知队列表
CREATE TABLE IF NOT EXISTS notification_queue (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    record_id INTEGER NOT NULL,
    type VARCHAR(20) NOT NULL,
    priority VARCHAR(20) DEFAULT 'normal',
    status VARCHAR(20) DEFAULT 'queued',
    scheduled_time DATETIME NOT NULL,
    processed_time DATETIME,
    retry_count INTEGER DEFAULT 0,
    next_retry_time DATETIME,
    error_message TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (record_id) REFERENCES notification_records(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_notification_queue_record_id ON notification_queue(record_id);
CREATE INDEX IF NOT EXISTS idx_notification_queue_type ON notification_queue(type);
CREATE INDEX IF NOT EXISTS idx_notification_queue_status ON notification_queue(status);
CREATE INDEX IF NOT EXISTS idx_notification_queue_priority ON notification_queue(priority);
CREATE INDEX IF NOT EXISTS idx_notification_queue_scheduled_time ON notification_queue(scheduled_time);

-- 7. 通知统计表
CREATE TABLE IF NOT EXISTS notification_statistics (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    date DATE NOT NULL,
    type VARCHAR(20),
    total_sent INTEGER DEFAULT 0,
    total_success INTEGER DEFAULT 0,
    total_failed INTEGER DEFAULT 0,
    total_read INTEGER DEFAULT 0,
    success_rate REAL DEFAULT 0,
    read_rate REAL DEFAULT 0,
    avg_delivery_time INTEGER DEFAULT 0,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(date, type)
);

CREATE INDEX IF NOT EXISTS idx_notification_statistics_date ON notification_statistics(date);
CREATE INDEX IF NOT EXISTS idx_notification_statistics_type ON notification_statistics(type);

-- 插入默认通知模板
INSERT OR IGNORE INTO notification_templates (template_name, template_code, type, subject, content, variables, description, created_by) VALUES
('邮件缴费提醒模板', 'fee_reminder_email', 'email', '专利缴费提醒 - {{patent_title}}', 
'尊敬的{{recipient_name}}：

您的专利"{{patent_title}}"（申请号：{{shenqingbh}}）即将到期，请及时缴费。

缴费信息：
- 费用类型：{{fee_type}}
- 费用金额：{{fee_amount}}元
- 缴费截止日期：{{due_date}}
- 剩余天数：{{remaining_days}}天

请登录系统查看详细信息并完成缴费。

此邮件为系统自动发送，请勿回复。', 
'{"recipient_name":"收件人姓名","patent_title":"专利标题","shenqingbh":"申请号","fee_type":"费用类型","fee_amount":"费用金额","due_date":"截止日期","remaining_days":"剩余天数"}',
'专利缴费邮件提醒模板', 'system'),

('短信缴费提醒模板', 'fee_reminder_sms', 'sms', '', 
'【专利管理】您的专利{{shenqingbh}}即将到期，{{fee_type}}{{fee_amount}}元，截止{{due_date}}，剩余{{remaining_days}}天，请及时缴费。', 
'{"shenqingbh":"申请号","fee_type":"费用类型","fee_amount":"费用金额","due_date":"截止日期","remaining_days":"剩余天数"}',
'专利缴费短信提醒模板', 'system'),

('系统通知模板', 'fee_reminder_system', 'system', '缴费提醒', 
'您的专利"{{patent_title}}"（申请号：{{shenqingbh}}）有{{fee_type}}需要缴纳，金额{{fee_amount}}元，截止日期{{due_date}}，剩余{{remaining_days}}天。', 
'{"patent_title":"专利标题","shenqingbh":"申请号","fee_type":"费用类型","fee_amount":"费用金额","due_date":"截止日期","remaining_days":"剩余天数"}',
'专利缴费系统通知模板', 'system'),

('微信缴费提醒模板', 'fee_reminder_wechat', 'wechat', '专利缴费提醒', 
'您的专利即将到期

专利标题：{{patent_title}}
申请号：{{shenqingbh}}
费用类型：{{fee_type}}
费用金额：{{fee_amount}}元
截止日期：{{due_date}}
剩余天数：{{remaining_days}}天

请及时处理', 
'{"patent_title":"专利标题","shenqingbh":"申请号","fee_type":"费用类型","fee_amount":"费用金额","due_date":"截止日期","remaining_days":"剩余天数"}',
'专利缴费微信提醒模板', 'system');

-- 插入默认通知配置
INSERT OR IGNORE INTO notification_configs (config_name, type, provider, settings, is_default, is_active, max_retries, retry_interval, rate_limit) VALUES
('默认邮件配置', 'email', 'smtp', '{"host":"smtp.example.com","port":587,"username":"","password":"","from":"noreply@example.com"}', 1, 1, 3, 5, 100),
('默认短信配置', 'sms', 'aliyun', '{"access_key":"","access_secret":"","sign_name":"专利管理","template_code":""}', 1, 1, 3, 5, 50),
('默认微信配置', 'wechat', 'wechat_work', '{"corp_id":"","corp_secret":"","agent_id":""}', 1, 1, 3, 5, 200),
('默认系统通知配置', 'system', 'internal', '{}', 1, 1, 1, 0, 1000),
('默认Webhook配置', 'webhook', 'http', '{"url":"","method":"POST","headers":{"Content-Type":"application/json"}}', 1, 0, 3, 5, 100);

-- 插入默认通知规则
INSERT OR IGNORE INTO notification_rules (rule_name, rule_code, trigger_type, trigger_condition, notification_types, template_id, priority, advance_days, description, created_by) VALUES
('7天缴费提醒', 'fee_reminder_7days', 'scheduled', '{"days_before_due":7}', 'email,sms,system', 1, 'normal', 7, '缴费截止前7天发送提醒', 'system'),
('3天缴费提醒', 'fee_reminder_3days', 'scheduled', '{"days_before_due":3}', 'email,sms,wechat,system', 1, 'high', 3, '缴费截止前3天发送高优先级提醒', 'system'),
('1天缴费提醒', 'fee_reminder_1day', 'scheduled', '{"days_before_due":1}', 'email,sms,wechat,system', 1, 'urgent', 1, '缴费截止前1天发送紧急提醒', 'system'),
('逾期缴费提醒', 'fee_reminder_overdue', 'condition', '{"status":"overdue"}', 'email,sms,wechat,system', 1, 'critical', 0, '缴费逾期时发送危急提醒', 'system');

-- 创建通知概览视图
CREATE VIEW IF NOT EXISTS notification_overview AS
SELECT 
    nr.id,
    nr.shenqingbh,
    nr.type,
    nr.priority,
    nr.recipient,
    nr.subject,
    nr.status,
    nr.scheduled_time,
    nr.sent_time,
    nr.read_time,
    nr.retry_count,
    nt.template_name,
    nru.rule_name,
    CASE 
        WHEN nr.status = 'sent' AND nr.read_time IS NOT NULL THEN '已读'
        WHEN nr.status = 'sent' THEN '已发送'
        WHEN nr.status = 'failed' THEN '发送失败'
        WHEN nr.status = 'pending' THEN '待发送'
        ELSE nr.status
    END as status_text
FROM notification_records nr
LEFT JOIN notification_templates nt ON nr.template_id = nt.id
LEFT JOIN notification_rules nru ON nr.rule_id = nru.id
ORDER BY nr.created_at DESC; 

-- 添加费用提醒字段到通知书表
ALTER TABLE patent_notices ADD COLUMN shenqingr DATETIME;
ALTER TABLE patent_notices ADD COLUMN fee_reminder_date DATETIME;
ALTER TABLE patent_notices ADD COLUMN fee_reminder_type VARCHAR(50);

-- 创建费用提醒规则表
CREATE TABLE IF NOT EXISTS notice_reminder_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    notice_type VARCHAR(100) NOT NULL,
    rule_code VARCHAR(50) NOT NULL UNIQUE,
    rule_name VARCHAR(100) NOT NULL,
    base_months INTEGER NOT NULL DEFAULT 0,
    base_days INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN DEFAULT 1,
    priority INTEGER DEFAULT 0,
    description TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_notice_reminder_rules_notice_type ON notice_reminder_rules(notice_type);
CREATE INDEX IF NOT EXISTS idx_notice_reminder_rules_rule_code ON notice_reminder_rules(rule_code);
CREATE INDEX IF NOT EXISTS idx_notice_reminder_rules_is_active ON notice_reminder_rules(is_active);

-- 插入默认费用提醒规则
INSERT OR IGNORE INTO notice_reminder_rules (notice_type, rule_code, rule_name, base_months, base_days, description) VALUES
('第一次审查意见通知书', 'first_review_notice', '第一次审查意见通知书提醒', 4, 15, '申请日 + 4个月 + 15天'),
('第二次审查意见通知书', 'second_review_notice', '第二次审查意见通知书提醒', 2, 15, '申请日 + 2个月 + 15天'),
('第三次审查意见通知书', 'third_review_notice', '第三次审查意见通知书提醒', 2, 15, '申请日 + 2个月 + 15天'),
('第四次审查意见通知书', 'fourth_review_notice', '第四次审查意见通知书提醒', 2, 15, '申请日 + 2个月 + 15天'),
('第二/三/四次审查意见通知书', 'multi_review_notice', '第二/三/四次审查意见通知书提醒', 2, 15, '申请日 + 2个月 + 15天'),
('办理登记手续通知书', 'registration_notice', '办理登记手续通知书提醒', 2, 15, '申请日 + 2个月 + 15天'),
('缴费通知书', 'payment_notice', '缴费通知书提醒', 2, 15, '申请日 + 2个月 + 15天'),
('其他类型通知书', 'other_notice', '其他类型通知书提醒', 0, 30, '申请日 + 30天'); 