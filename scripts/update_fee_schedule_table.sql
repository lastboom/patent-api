-- 更新专利费用缴费计划表，添加专利规整相关字段
-- 执行时间: 2025-01-16

-- 检查表是否存在
SELECT name FROM sqlite_master WHERE type='table' AND name='patent_fee_schedules';

-- 添加新字段（如果不存在）
ALTER TABLE patent_fee_schedules ADD COLUMN first_fee_due_date DATETIME;
ALTER TABLE patent_fee_schedules ADD COLUMN last_fee_due_date DATETIME;
ALTER TABLE patent_fee_schedules ADD COLUMN next_fee_due_date DATETIME;
ALTER TABLE patent_fee_schedules ADD COLUMN next_fee_year INTEGER;
ALTER TABLE patent_fee_schedules ADD COLUMN next_fee_amount DECIMAL(10,2);
ALTER TABLE patent_fee_schedules ADD COLUMN total_fee_amount DECIMAL(10,2);
ALTER TABLE patent_fee_schedules ADD COLUMN paid_fee_amount DECIMAL(10,2) DEFAULT 0;
ALTER TABLE patent_fee_schedules ADD COLUMN payment_status VARCHAR(20) DEFAULT 'pending';

-- 创建索引以提高查询性能
CREATE INDEX IF NOT EXISTS idx_patent_fee_schedules_next_fee_due_date ON patent_fee_schedules(next_fee_due_date);
CREATE INDEX IF NOT EXISTS idx_patent_fee_schedules_payment_status ON patent_fee_schedules(payment_status);
CREATE INDEX IF NOT EXISTS idx_patent_fee_schedules_first_fee_due_date ON patent_fee_schedules(first_fee_due_date);
CREATE INDEX IF NOT EXISTS idx_patent_fee_schedules_last_fee_due_date ON patent_fee_schedules(last_fee_due_date);

-- 更新现有记录的默认值
UPDATE patent_fee_schedules 
SET 
    first_fee_due_date = datetime(application_date, '+' || (first_annual_fee_year - 1) || ' years'),
    last_fee_due_date = datetime(application_date, '+' || (last_fee_year - 1) || ' years'),
    next_fee_due_date = datetime(application_date, '+' || (first_annual_fee_year - 1) || ' years'),
    next_fee_year = first_annual_fee_year,
    next_fee_amount = 900.0,
    total_fee_amount = 900.0 * (last_fee_year - first_annual_fee_year + 1),
    payment_status = 'pending'
WHERE first_fee_due_date IS NULL;

-- 验证更新结果
SELECT 
    COUNT(*) as total_records,
    COUNT(first_fee_due_date) as records_with_first_fee_due_date,
    COUNT(last_fee_due_date) as records_with_last_fee_due_date,
    COUNT(next_fee_due_date) as records_with_next_fee_due_date
FROM patent_fee_schedules;

-- 显示示例数据
SELECT 
    shenqingbh,
    patent_type,
    first_annual_fee_year,
    last_fee_year,
    first_fee_due_date,
    last_fee_due_date,
    next_fee_due_date,
    next_fee_year,
    next_fee_amount,
    total_fee_amount,
    payment_status
FROM patent_fee_schedules 
LIMIT 5; 