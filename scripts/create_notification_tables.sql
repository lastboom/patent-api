-- 专利缴费通知模块数据表创建脚本
-- 创建时间: 2024-12-19
-- 说明: 支持多种通知方式的专利缴费提醒系统

-- 1. 通知模板表
CREATE TABLE IF NOT EXISTS notification_templates (
    id INT AUTO_INCREMENT PRIMARY KEY COMMENT '模板ID',
    template_name VARCHAR(100) NOT NULL COMMENT '模板名称',
    template_code VARCHAR(50) NOT NULL UNIQUE COMMENT '模板代码',
    type VARCHAR(20) NOT NULL COMMENT '通知类型(email/sms/wechat/system/webhook等)',
    subject VARCHAR(200) COMMENT '通知主题',
    content TEXT NOT NULL COMMENT '通知内容模板',
    variables JSON COMMENT '模板变量说明',
    is_active BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    description TEXT COMMENT '模板描述',
    created_by VARCHAR(50) COMMENT '创建人',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_template_code (template_code),
    INDEX idx_type (type),
    INDEX idx_is_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='通知模板表';

-- 2. 通知配置表
CREATE TABLE IF NOT EXISTS notification_configs (
    id INT AUTO_INCREMENT PRIMARY KEY COMMENT '配置ID',
    config_name VARCHAR(100) NOT NULL COMMENT '配置名称',
    type VARCHAR(20) NOT NULL COMMENT '通知类型',
    provider VARCHAR(50) COMMENT '服务提供商',
    settings JSON COMMENT '配置参数',
    is_default BOOLEAN DEFAULT FALSE COMMENT '是否默认配置',
    is_active BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    max_retries INT DEFAULT 3 COMMENT '最大重试次数',
    retry_interval INT DEFAULT 5 COMMENT '重试间隔(分钟)',
    rate_limit INT DEFAULT 100 COMMENT '速率限制(每小时)',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_type (type),
    INDEX idx_is_default (is_default),
    INDEX idx_is_active (is_active)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='通知配置表';

-- 3. 通知规则表
CREATE TABLE IF NOT EXISTS notification_rules (
    id INT AUTO_INCREMENT PRIMARY KEY COMMENT '规则ID',
    rule_name VARCHAR(100) NOT NULL COMMENT '规则名称',
    rule_code VARCHAR(50) NOT NULL UNIQUE COMMENT '规则代码',
    trigger_type VARCHAR(20) NOT NULL COMMENT '触发类型(manual/scheduled/condition/immediate)',
    trigger_condition JSON COMMENT '触发条件',
    notification_types VARCHAR(200) COMMENT '通知类型列表',
    template_id INT COMMENT '通知模板ID',
    priority VARCHAR(20) DEFAULT 'normal' COMMENT '优先级(low/normal/high/urgent/critical)',
    advance_days INT DEFAULT 7 COMMENT '提前天数',
    is_active BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    description TEXT COMMENT '规则描述',
    created_by VARCHAR(50) COMMENT '创建人',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_rule_code (rule_code),
    INDEX idx_trigger_type (trigger_type),
    INDEX idx_is_active (is_active),
    FOREIGN KEY (template_id) REFERENCES notification_templates(id) ON DELETE SET NULL
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='通知规则表';

-- 4. 通知记录表（核心表）
CREATE TABLE IF NOT EXISTS notification_records (
    id INT AUTO_INCREMENT PRIMARY KEY COMMENT '通知记录ID',
    batch_id VARCHAR(50) COMMENT '批次ID',
    shenqingbh VARCHAR(100) COMMENT '申请号',
    fee_record_id INT COMMENT '费用记录ID',
    rule_id INT COMMENT '通知规则ID',
    template_id INT COMMENT '通知模板ID',
    type VARCHAR(20) NOT NULL COMMENT '通知类型',
    priority VARCHAR(20) DEFAULT 'normal' COMMENT '优先级',
    recipient VARCHAR(200) NOT NULL COMMENT '接收人',
    subject VARCHAR(200) COMMENT '通知主题',
    content TEXT NOT NULL COMMENT '通知内容',
    status VARCHAR(20) DEFAULT 'pending' COMMENT '通知状态(pending/sent/failed/read/expired)',
    scheduled_time TIMESTAMP NOT NULL COMMENT '计划发送时间',
    sent_time TIMESTAMP NULL COMMENT '实际发送时间',
    read_time TIMESTAMP NULL COMMENT '阅读时间',
    retry_count INT DEFAULT 0 COMMENT '重试次数',
    error_message TEXT COMMENT '错误信息',
    external_id VARCHAR(100) COMMENT '外部系统ID',
    metadata JSON COMMENT '元数据',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_batch_id (batch_id),
    INDEX idx_shenqingbh (shenqingbh),
    INDEX idx_fee_record_id (fee_record_id),
    INDEX idx_type (type),
    INDEX idx_status (status),
    INDEX idx_priority (priority),
    INDEX idx_scheduled_time (scheduled_time),
    INDEX idx_created_at (created_at),
    FOREIGN KEY (rule_id) REFERENCES notification_rules(id) ON DELETE SET NULL,
    FOREIGN KEY (template_id) REFERENCES notification_templates(id) ON DELETE SET NULL,
    FOREIGN KEY (fee_record_id) REFERENCES patent_fee_records(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='通知记录表';

-- 5. 通知订阅表
CREATE TABLE IF NOT EXISTS notification_subscriptions (
    id INT AUTO_INCREMENT PRIMARY KEY COMMENT '订阅ID',
    user_id VARCHAR(50) COMMENT '用户ID',
    shenqingbh VARCHAR(100) COMMENT '申请号',
    type VARCHAR(20) NOT NULL COMMENT '通知类型',
    endpoint VARCHAR(200) NOT NULL COMMENT '通知端点',
    is_active BOOLEAN DEFAULT TRUE COMMENT '是否启用',
    advance_days INT DEFAULT 7 COMMENT '提前天数',
    preferences JSON COMMENT '偏好设置',
    verification_code VARCHAR(100) COMMENT '验证码',
    is_verified BOOLEAN DEFAULT FALSE COMMENT '是否已验证',
    verified_at TIMESTAMP NULL COMMENT '验证时间',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_user_id (user_id),
    INDEX idx_shenqingbh (shenqingbh),
    INDEX idx_type (type),
    INDEX idx_is_active (is_active),
    INDEX idx_is_verified (is_verified)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='通知订阅表';

-- 6. 通知队列表
CREATE TABLE IF NOT EXISTS notification_queue (
    id INT AUTO_INCREMENT PRIMARY KEY COMMENT '队列ID',
    record_id INT NOT NULL COMMENT '通知记录ID',
    type VARCHAR(20) NOT NULL COMMENT '通知类型',
    priority VARCHAR(20) DEFAULT 'normal' COMMENT '优先级',
    status VARCHAR(20) DEFAULT 'queued' COMMENT '队列状态(queued/processing/completed/failed)',
    scheduled_time TIMESTAMP NOT NULL COMMENT '计划执行时间',
    processed_time TIMESTAMP NULL COMMENT '处理时间',
    retry_count INT DEFAULT 0 COMMENT '重试次数',
    next_retry_time TIMESTAMP NULL COMMENT '下次重试时间',
    error_message TEXT COMMENT '错误信息',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_record_id (record_id),
    INDEX idx_type (type),
    INDEX idx_status (status),
    INDEX idx_priority (priority),
    INDEX idx_scheduled_time (scheduled_time),
    FOREIGN KEY (record_id) REFERENCES notification_records(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='通知队列表';

-- 7. 通知统计表
CREATE TABLE IF NOT EXISTS notification_statistics (
    id INT AUTO_INCREMENT PRIMARY KEY COMMENT '统计ID',
    date DATE NOT NULL COMMENT '统计日期',
    type VARCHAR(20) COMMENT '通知类型',
    total_sent INT DEFAULT 0 COMMENT '发送总数',
    total_success INT DEFAULT 0 COMMENT '成功总数',
    total_failed INT DEFAULT 0 COMMENT '失败总数',
    total_read INT DEFAULT 0 COMMENT '阅读总数',
    success_rate DECIMAL(5,2) DEFAULT 0 COMMENT '成功率',
    read_rate DECIMAL(5,2) DEFAULT 0 COMMENT '阅读率',
    avg_delivery_time INT DEFAULT 0 COMMENT '平均送达时间(秒)',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP COMMENT '更新时间',
    INDEX idx_date (date),
    INDEX idx_type (type),
    UNIQUE KEY uk_date_type (date, type)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci COMMENT='通知统计表';

-- 插入默认通知模板
INSERT INTO notification_templates (template_name, template_code, type, subject, content, variables, description, created_by) VALUES
('邮件缴费提醒模板', 'fee_reminder_email', 'email', '专利缴费提醒 - {{patent_title}}', 
'尊敬的{{recipient_name}}：\n\n您的专利"{{patent_title}}"（申请号：{{shenqingbh}}）即将到期，请及时缴费。\n\n缴费信息：\n- 费用类型：{{fee_type}}\n- 费用金额：{{fee_amount}}元\n- 缴费截止日期：{{due_date}}\n- 剩余天数：{{remaining_days}}天\n\n请登录系统查看详细信息并完成缴费。\n\n此邮件为系统自动发送，请勿回复。', 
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
'您的专利即将到期\n\n专利标题：{{patent_title}}\n申请号：{{shenqingbh}}\n费用类型：{{fee_type}}\n费用金额：{{fee_amount}}元\n截止日期：{{due_date}}\n剩余天数：{{remaining_days}}天\n\n请及时处理', 
'{"patent_title":"专利标题","shenqingbh":"申请号","fee_type":"费用类型","fee_amount":"费用金额","due_date":"截止日期","remaining_days":"剩余天数"}',
'专利缴费微信提醒模板', 'system');

-- 插入默认通知配置
INSERT INTO notification_configs (config_name, type, provider, settings, is_default, is_active, max_retries, retry_interval, rate_limit) VALUES
('默认邮件配置', 'email', 'smtp', '{"host":"smtp.example.com","port":587,"username":"","password":"","from":"noreply@example.com"}', TRUE, TRUE, 3, 5, 100),
('默认短信配置', 'sms', 'aliyun', '{"access_key":"","access_secret":"","sign_name":"专利管理","template_code":""}', TRUE, TRUE, 3, 5, 50),
('默认微信配置', 'wechat', 'wechat_work', '{"corp_id":"","corp_secret":"","agent_id":""}', TRUE, TRUE, 3, 5, 200),
('默认系统通知配置', 'system', 'internal', '{}', TRUE, TRUE, 1, 0, 1000),
('默认Webhook配置', 'webhook', 'http', '{"url":"","method":"POST","headers":{"Content-Type":"application/json"}}', TRUE, FALSE, 3, 5, 100);

-- 插入默认通知规则
INSERT INTO notification_rules (rule_name, rule_code, trigger_type, trigger_condition, notification_types, template_id, priority, advance_days, description, created_by) VALUES
('7天缴费提醒', 'fee_reminder_7days', 'scheduled', '{"days_before_due":7}', 'email,sms,system', 1, 'normal', 7, '缴费截止前7天发送提醒', 'system'),
('3天缴费提醒', 'fee_reminder_3days', 'scheduled', '{"days_before_due":3}', 'email,sms,wechat,system', 1, 'high', 3, '缴费截止前3天发送高优先级提醒', 'system'),
('1天缴费提醒', 'fee_reminder_1day', 'scheduled', '{"days_before_due":1}', 'email,sms,wechat,system', 1, 'urgent', 1, '缴费截止前1天发送紧急提醒', 'system'),
('逾期缴费提醒', 'fee_reminder_overdue', 'condition', '{"status":"overdue"}', 'email,sms,wechat,system', 1, 'critical', 0, '缴费逾期时发送危急提醒', 'system');

-- 创建触发器：自动更新通知统计
DELIMITER $$
CREATE TRIGGER update_notification_stats_after_insert
AFTER INSERT ON notification_records
FOR EACH ROW
BEGIN
    INSERT INTO notification_statistics (date, type, total_sent, total_success, total_failed, total_read)
    VALUES (DATE(NEW.created_at), NEW.type, 1, 0, 0, 0)
    ON DUPLICATE KEY UPDATE 
        total_sent = total_sent + 1,
        updated_at = CURRENT_TIMESTAMP;
END$$

CREATE TRIGGER update_notification_stats_after_update
AFTER UPDATE ON notification_records
FOR EACH ROW
BEGIN
    IF OLD.status != NEW.status THEN
        IF NEW.status = 'sent' THEN
            INSERT INTO notification_statistics (date, type, total_sent, total_success, total_failed, total_read)
            VALUES (DATE(NEW.updated_at), NEW.type, 0, 1, 0, 0)
            ON DUPLICATE KEY UPDATE 
                total_success = total_success + 1,
                success_rate = (total_success * 100.0 / total_sent),
                updated_at = CURRENT_TIMESTAMP;
        ELSEIF NEW.status = 'failed' THEN
            INSERT INTO notification_statistics (date, type, total_sent, total_success, total_failed, total_read)
            VALUES (DATE(NEW.updated_at), NEW.type, 0, 0, 1, 0)
            ON DUPLICATE KEY UPDATE 
                total_failed = total_failed + 1,
                updated_at = CURRENT_TIMESTAMP;
        ELSEIF NEW.status = 'read' THEN
            INSERT INTO notification_statistics (date, type, total_sent, total_success, total_failed, total_read)
            VALUES (DATE(NEW.updated_at), NEW.type, 0, 0, 0, 1)
            ON DUPLICATE KEY UPDATE 
                total_read = total_read + 1,
                read_rate = (total_read * 100.0 / total_success),
                updated_at = CURRENT_TIMESTAMP;
        END IF;
    END IF;
END$$
DELIMITER ;

-- 创建视图：通知概览
CREATE VIEW notification_overview AS
SELECT 
    nr.id,
    nr.batch_id,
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
        WHEN nr.status = 'pending' AND nr.scheduled_time <= NOW() THEN '待发送'
        WHEN nr.status = 'pending' AND nr.scheduled_time > NOW() THEN '已计划'
        WHEN nr.status = 'sent' THEN '已发送'
        WHEN nr.status = 'failed' THEN '发送失败'
        WHEN nr.status = 'read' THEN '已阅读'
        ELSE '未知状态'
    END AS status_text,
    nr.created_at,
    nr.updated_at
FROM notification_records nr
LEFT JOIN notification_templates nt ON nr.template_id = nt.id
LEFT JOIN notification_rules nru ON nr.rule_id = nru.id;

-- 创建存储过程：清理过期通知记录
DELIMITER $$
CREATE PROCEDURE CleanupOldNotifications(IN days_to_keep INT)
BEGIN
    DECLARE done INT DEFAULT FALSE;
    DECLARE cleanup_date TIMESTAMP;
    
    SET cleanup_date = DATE_SUB(NOW(), INTERVAL days_to_keep DAY);
    
    -- 删除已完成的旧通知记录
    DELETE FROM notification_records 
    WHERE created_at < cleanup_date 
    AND status IN ('sent', 'failed', 'read');
    
    -- 删除旧的队列记录
    DELETE FROM notification_queue 
    WHERE created_at < cleanup_date 
    AND status IN ('completed', 'failed');
    
    -- 删除旧的统计记录（保留最近1年）
    DELETE FROM notification_statistics 
    WHERE date < DATE_SUB(CURDATE(), INTERVAL 365 DAY);
    
    SELECT CONCAT('清理完成，删除了 ', ROW_COUNT(), ' 条记录') AS result;
END$$
DELIMITER ;

-- 创建事件：定期清理（每天凌晨2点执行）
SET GLOBAL event_scheduler = ON;

CREATE EVENT IF NOT EXISTS cleanup_notifications_event
ON SCHEDULE EVERY 1 DAY
STARTS TIMESTAMP(CURDATE() + INTERVAL 1 DAY, '02:00:00')
DO
CALL CleanupOldNotifications(90); -- 保留90天的记录

COMMIT; 