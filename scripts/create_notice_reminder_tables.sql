-- 通知书提醒规则表创建脚本
-- 创建时间: 2024-12-19
-- 说明: 通知书提醒规则管理

-- 通知书提醒规则表
CREATE TABLE IF NOT EXISTS notice_reminder_rules (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    notice_code VARCHAR(10) NOT NULL UNIQUE COMMENT '通知书编码',
    notice_name VARCHAR(255) NOT NULL COMMENT '通知书名称',
    reminder_type VARCHAR(20) NOT NULL COMMENT '提醒类型(forward/time/inform)',
    base_months INTEGER DEFAULT 0 COMMENT '基础月数',
    base_days INTEGER DEFAULT 0 COMMENT '基础天数',
    is_active BOOLEAN DEFAULT 1 COMMENT '是否启用',
    priority INTEGER DEFAULT 0 COMMENT '优先级',
    description TEXT COMMENT '规则描述',
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '创建时间',
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP COMMENT '更新时间'
);

CREATE INDEX IF NOT EXISTS idx_notice_reminder_rules_notice_code ON notice_reminder_rules(notice_code);
CREATE INDEX IF NOT EXISTS idx_notice_reminder_rules_reminder_type ON notice_reminder_rules(reminder_type);
CREATE INDEX IF NOT EXISTS idx_notice_reminder_rules_is_active ON notice_reminder_rules(is_active);
CREATE INDEX IF NOT EXISTS idx_notice_reminder_rules_priority ON notice_reminder_rules(priority);

-- 插入默认通知书提醒规则
INSERT OR IGNORE INTO notice_reminder_rules (notice_code, notice_name, reminder_type, base_months, base_days, is_active, priority, description) VALUES
('200101', '专利申请受理通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 专利申请受理通知书'),
('200021', '费用减缴审批通知书', 'time', 2, 0, 1, 2, '通知书提醒规则 - 费用减缴审批通知书'),
('200602', '办理登记手续通知书', 'time', 2, 0, 1, 2, '通知书提醒规则 - 办理登记手续通知书'),
('200028', '手续合格通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 手续合格通知书'),
('200701', '缴费通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 缴费通知书'),
('210401', '第一次审查意见通知书 发明', 'time', 2, 0, 1, 3, '通知书提醒规则 - 第一次审查意见通知书 发明'),
('400002', '实用新型专利证书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 实用新型专利证书'),
('210304', '发明专利申请初步审查合格通知书', 'inform', 0, 0, 1, 1, '通知书提醒规则 - 发明专利申请初步审查合格通知书'),
('220302', '第N次补正通知书', 'time', 2, 0, 1, 2, '通知书提醒规则 - 第N次补正通知书'),
('220301', '第N次审查意见通知书', 'time', 2, 0, 1, 2, '通知书提醒规则 - 第N次审查意见通知书'),
('210308', '发明专利申请公布及进入实质审查通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 发明专利申请公布及进入实质审查通知书'),
('210403', '第N次审查意见通知书', 'time', 2, 0, 1, 2, '通知书提醒规则 - 第N次审查意见通知书'),
('200103', '缴纳申请费通知书', 'time', 2, 0, 1, 2, '通知书提醒规则 - 缴纳申请费通知书'),
('210305', '发明专利申请公布通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 发明专利申请公布通知书'),
('200020', '审查业务专用函', 'inform', 0, 0, 1, 1, '通知书提醒规则 - 审查业务专用函'),
('200023', '视为未提出通知书', 'inform', 0, 0, 1, 1, '通知书提醒规则 - 视为未提出通知书'),
('200022', '视为撤回通知书', 'inform', 0, 0, 1, 1, '通知书提醒规则 - 视为撤回通知书'),
('200702', '专利权终止通知书', 'time', 2, 0, 1, 2, '通知书提醒规则 - 专利权终止通知书'),
('210407', '驳回决定', 'inform', 0, 0, 1, 1, '通知书提醒规则 - 驳回决定'),
('200305', '驳回决定', 'inform', 0, 0, 1, 1, '通知书提醒规则 - 驳回决定'),
('230301', '第N次补正通知书', 'time', 2, 0, 1, 2, '通知书提醒规则 - 第N次补正通知书'),
('400003', '外观设计专利证书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 外观设计专利证书'),
('200601', '视为放弃取得专利权通知书', 'inform', 0, 0, 1, 1, '通知书提醒规则 - 视为放弃取得专利权通知书'),
('200026', '恢复权利请求审批通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 恢复权利请求审批通知书'),
('230302', '第N次审查意见通知书', 'time', 2, 0, 1, 2, '通知书提醒规则 - 第N次审查意见通知书'),
('210307', '发明专利申请进入实质审查阶段通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 发明专利申请进入实质审查阶段通知书'),
('200029', '办理手续补正通知书', 'time', 2, 0, 1, 2, '通知书提醒规则 - 办理手续补正通知书'),
('400001', '发明专利证书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 发明专利证书'),
('200027', '退款审批通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 退款审批通知书'),
('200301', '重新确定申请日通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 重新确定申请日通知书'),
('200032', '办理恢复权利手续补正通知书', 'time', 2, 0, 1, 2, '通知书提醒规则 - 办理恢复权利手续补正通知书'),
('200905', '复审请求受理通知书', 'time', 2, 0, 1, 2, '通知书提醒规则 - 复审请求受理通知书'),
('200025', '修改更正通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 修改更正通知书'),
('200912', '复审决定书（首页）', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 复审决定书（首页）'),
('200024', '延长期限审批通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 延长期限审批通知书'),
('200031', '补缴费用通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 补缴费用通知书'),
('210306', '实审请求期限届满前通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 实审请求期限届满前通知书'),
('200047', '专利申请停止优先审查通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 专利申请停止优先审查通知书'),
('200102', '文件不受理通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 文件不受理通知书'),
('200913', '复审案件结案通知书', 'forward', 0, 0, 1, 1, '通知书提醒规则 - 复审案件结案通知书');

-- 创建触发器：自动更新更新时间
CREATE TRIGGER IF NOT EXISTS update_notice_reminder_rules_updated_at
AFTER UPDATE ON notice_reminder_rules
FOR EACH ROW
BEGIN
    UPDATE notice_reminder_rules SET updated_at = CURRENT_TIMESTAMP WHERE id = NEW.id;
END; 