-- 统一提醒系统数据库表结构
-- 创建时间: 2024-12-19
-- 描述: 统一管理专利缴费提醒和通知书提醒功能

-- 1. 统一提醒规则表
CREATE TABLE IF NOT EXISTS unified_reminder_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    rule_name VARCHAR(100) NOT NULL,
    rule_code VARCHAR(50) UNIQUE NOT NULL,
    reminder_type VARCHAR(20) NOT NULL,
    category VARCHAR(30) NOT NULL,
    trigger_condition TEXT,
    advance_days INTEGER DEFAULT 7,
    priority VARCHAR(20) DEFAULT 'normal',
    notification_types VARCHAR(200),
    template_id INTEGER,
    is_active BOOLEAN DEFAULT 1,
    description TEXT,
    created_by VARCHAR(50),
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 2. 统一提醒记录表
CREATE TABLE IF NOT EXISTS unified_reminder_records (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    batch_id VARCHAR(50),
    rule_id INTEGER,
    shenqingbh VARCHAR(100),
    reminder_type VARCHAR(20) NOT NULL,
    category VARCHAR(30) NOT NULL,
    priority VARCHAR(20) DEFAULT 'normal',
    status VARCHAR(20) DEFAULT 'pending',
    subject VARCHAR(200),
    content TEXT NOT NULL,
    due_date DATETIME,
    reminder_date DATETIME,
    scheduled_time DATETIME NOT NULL,
    sent_time DATETIME,
    read_time DATETIME,
    retry_count INTEGER DEFAULT 0,
    error_message TEXT,
    metadata TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- 3. 创建索引
CREATE INDEX IF NOT EXISTS idx_unified_reminder_rules_type ON unified_reminder_rules(reminder_type);
CREATE INDEX IF NOT EXISTS idx_unified_reminder_rules_category ON unified_reminder_rules(category);
CREATE INDEX IF NOT EXISTS idx_unified_reminder_rules_active ON unified_reminder_rules(is_active);
CREATE INDEX IF NOT EXISTS idx_unified_reminder_rules_priority ON unified_reminder_rules(priority);

CREATE INDEX IF NOT EXISTS idx_unified_reminder_records_type ON unified_reminder_records(reminder_type);
CREATE INDEX IF NOT EXISTS idx_unified_reminder_records_category ON unified_reminder_records(category);
CREATE INDEX IF NOT EXISTS idx_unified_reminder_records_status ON unified_reminder_records(status);
CREATE INDEX IF NOT EXISTS idx_unified_reminder_records_priority ON unified_reminder_records(priority);
CREATE INDEX IF NOT EXISTS idx_unified_reminder_records_scheduled ON unified_reminder_records(scheduled_time);
CREATE INDEX IF NOT EXISTS idx_unified_reminder_records_created ON unified_reminder_records(created_at);
CREATE INDEX IF NOT EXISTS idx_unified_reminder_records_shenqingbh ON unified_reminder_records(shenqingbh);
CREATE INDEX IF NOT EXISTS idx_unified_reminder_records_batch_id ON unified_reminder_records(batch_id);
CREATE INDEX IF NOT EXISTS idx_unified_reminder_records_rule_id ON unified_reminder_records(rule_id);

-- 4. 插入默认规则数据
INSERT OR IGNORE INTO unified_reminder_rules (
    rule_name, rule_code, reminder_type, category, advance_days, priority, 
    notification_types, is_active, description, created_by
) VALUES 
-- 缴费提醒规则
('年费缴费提醒', 'fee_annual_reminder', 'fee', 'annual_fee', 30, 'high', 
 'email,sms,system', 1, '专利年费缴费提醒，提前30天通知', 'system'),

('维持费缴费提醒', 'fee_maintenance_reminder', 'fee', 'maintenance_fee', 30, 'high', 
 'email,sms,system', 1, '专利维持费缴费提醒，提前30天通知', 'system'),

('滞纳金提醒', 'fee_late_reminder', 'fee', 'late_fee', 0, 'critical', 
 'email,sms,wechat,system', 1, '专利缴费滞纳金提醒，立即通知', 'system'),

('恢复费提醒', 'fee_restoration_reminder', 'fee', 'restoration_fee', 7, 'urgent', 
 'email,sms,wechat,system', 1, '专利恢复费提醒，提前7天通知', 'system'),

('申请费提醒', 'fee_application_reminder', 'fee', 'application_fee', 15, 'normal', 
 'email,system', 1, '专利申请费提醒，提前15天通知', 'system'),

-- 通知书提醒规则
('审查意见通知书答复提醒', 'notice_response_reminder', 'notice', 'response', 7, 'urgent', 
 'email,sms,wechat,system', 1, '审查意见通知书答复期限提醒，提前7天通知', 'system'),

('补正通知书答复提醒', 'notice_correction_reminder', 'notice', 'response', 7, 'urgent', 
 'email,sms,wechat,system', 1, '补正通知书答复期限提醒，提前7天通知', 'system'),

('驳回通知书答复提醒', 'notice_rejection_reminder', 'notice', 'response', 7, 'urgent', 
 'email,sms,wechat,system', 1, '驳回通知书答复期限提醒，提前7天通知', 'system'),

('通知书转发提醒', 'notice_forward_reminder', 'notice', 'forward', 0, 'normal', 
 'email,system', 1, '通知书转发提醒，立即通知', 'system'),

('通知书告知提醒', 'notice_inform_reminder', 'notice', 'inform', 0, 'normal', 
 'email,system', 1, '通知书告知提醒，立即通知', 'system'),

('时效性通知书提醒', 'notice_time_sensitive_reminder', 'notice', 'time_sensitive', 3, 'high', 
 'email,sms,system', 1, '时效性通知书提醒，提前3天通知', 'system');

-- 5. 创建视图用于统计查询
CREATE VIEW IF NOT EXISTS v_unified_reminder_stats AS
SELECT 
    reminder_type,
    category,
    priority,
    status,
    COUNT(*) as count,
    DATE(created_at) as date
FROM unified_reminder_records
GROUP BY reminder_type, category, priority, status, DATE(created_at);

-- 6. 创建视图用于待处理提醒查询
CREATE VIEW IF NOT EXISTS v_pending_reminders AS
SELECT 
    r.*,
    rule.rule_name,
    rule.rule_code,
    rule.notification_types
FROM unified_reminder_records r
LEFT JOIN unified_reminder_rules rule ON r.rule_id = rule.id
WHERE r.status = 'pending' AND r.scheduled_time <= datetime('now')
ORDER BY r.priority DESC, r.scheduled_time ASC;

-- 7. 创建触发器更新时间戳
CREATE TRIGGER IF NOT EXISTS tr_unified_reminder_rules_update 
AFTER UPDATE ON unified_reminder_rules
BEGIN
    UPDATE unified_reminder_rules SET updated_at = datetime('now') WHERE id = NEW.id;
END;

CREATE TRIGGER IF NOT EXISTS tr_unified_reminder_records_update 
AFTER UPDATE ON unified_reminder_records
BEGIN
    UPDATE unified_reminder_records SET updated_at = datetime('now') WHERE id = NEW.id;
END;

-- 8. 验证数据插入
SELECT 'Default rules count:' as info, COUNT(*) as count FROM unified_reminder_rules;
SELECT 'Reminder types:' as info, reminder_type, COUNT(*) as count FROM unified_reminder_rules GROUP BY reminder_type;
SELECT 'Categories:' as info, category, COUNT(*) as count FROM unified_reminder_rules GROUP BY category; 