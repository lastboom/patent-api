const axios = require('axios');

// 配置
const BASE_URL = 'http://localhost:8080';
const API_BASE = `${BASE_URL}/api/unified-reminders`;

// 测试数据
const testRule = {
    rule_name: "测试年费提醒",
    rule_code: "test_annual_reminder",
    reminder_type: "fee",
    category: "annual_fee",
    advance_days: 30,
    priority: "high",
    notification_types: "email,sms,system",
    description: "测试年费提醒规则"
};

const testReminder = {
    shenqingbh: "202010123456.7",
    reminder_type: "fee",
    category: "annual_fee",
    rule_code: "test_annual_reminder",
    subject: "测试专利缴费提醒",
    content: "申请号202010123456.7的年费将于2024-12-31到期，请及时缴费。",
    due_date: "2024-12-31T00:00:00Z",
    priority: "high"
};

// 工具函数
function log(message, data = null) {
    console.log(`[${new Date().toISOString()}] ${message}`);
    if (data) {
        console.log(JSON.stringify(data, null, 2));
    }
    console.log('---');
}

async function testAPI(endpoint, method = 'GET', data = null) {
    try {
        const config = {
            method,
            url: `${API_BASE}${endpoint}`,
            headers: {
                'Content-Type': 'application/json'
            }
        };
        
        if (data) {
            config.data = data;
        }
        
        const response = await axios(config);
        return response.data;
    } catch (error) {
        log(`API调用失败: ${endpoint}`, {
            status: error.response?.status,
            message: error.response?.data?.message || error.message
        });
        throw error;
    }
}

// 测试用例
async function runTests() {
    log('开始统一提醒系统测试');
    
    try {
        // 1. 初始化默认规则
        log('1. 初始化默认规则');
        await testAPI('/rules/init', 'POST');
        log('默认规则初始化成功');
        
        // 2. 获取所有规则
        log('2. 获取所有规则');
        const rules = await testAPI('/rules');
        log(`获取到 ${rules.data.length} 条规则`);
        
        // 3. 获取缴费提醒规则
        log('3. 获取缴费提醒规则');
        const feeRules = await testAPI('/rules/type/fee');
        log(`获取到 ${feeRules.data.length} 条缴费提醒规则`);
        
        // 4. 获取通知书提醒规则
        log('4. 获取通知书提醒规则');
        const noticeRules = await testAPI('/rules/type/notice');
        log(`获取到 ${noticeRules.data.length} 条通知书提醒规则`);
        
        // 5. 创建测试规则
        log('5. 创建测试规则');
        const createdRule = await testAPI('/rules', 'POST', testRule);
        log('测试规则创建成功', createdRule.data);
        
        // 6. 获取规则详情
        log('6. 获取规则详情');
        const ruleDetail = await testAPI(`/rules/${createdRule.data.id}`);
        log('规则详情获取成功', ruleDetail.data);
        
        // 7. 创建提醒记录
        log('7. 创建提醒记录');
        const createdReminder = await testAPI('', 'POST', testReminder);
        log('提醒记录创建成功', createdReminder.data);
        
        // 8. 获取提醒记录详情
        log('8. 获取提醒记录详情');
        const reminderDetail = await testAPI(`/${createdReminder.data.id}`);
        log('提醒记录详情获取成功', reminderDetail.data);
        
        // 9. 根据申请号获取提醒记录
        log('9. 根据申请号获取提醒记录');
        const remindersByShenqingbh = await testAPI(`/shenqingbh/${testReminder.shenqingbh}`);
        log(`获取到 ${remindersByShenqingbh.data.length} 条提醒记录`);
        
        // 10. 获取提醒记录列表
        log('10. 获取提醒记录列表');
        const reminderList = await testAPI('?page=1&page_size=10');
        log(`获取到 ${reminderList.data.total} 条提醒记录，当前页 ${reminderList.data.list.length} 条`);
        log('统计信息', reminderList.data.stats);
        
        // 11. 更新提醒状态
        log('11. 更新提醒状态');
        await testAPI(`/${createdReminder.data.id}/status?status=active`, 'PUT');
        log('提醒状态更新成功');
        
        // 12. 生成缴费提醒
        log('12. 生成缴费提醒');
        await testAPI('/generate/fee', 'POST');
        log('缴费提醒生成成功');
        
        // 13. 生成通知书提醒
        log('13. 生成通知书提醒');
        await testAPI('/generate/notice', 'POST');
        log('通知书提醒生成成功');
        
        // 14. 处理待处理提醒
        log('14. 处理待处理提醒');
        await testAPI('/process', 'POST');
        log('待处理提醒处理成功');
        
        // 15. 更新规则
        log('15. 更新规则');
        const updatedRule = {
            ...testRule,
            advance_days: 45,
            priority: 'urgent'
        };
        await testAPI(`/rules/${createdRule.data.id}`, 'PUT', updatedRule);
        log('规则更新成功');
        
        // 16. 删除提醒记录
        log('16. 删除提醒记录');
        await testAPI(`/${createdReminder.data.id}`, 'DELETE');
        log('提醒记录删除成功');
        
        // 17. 删除测试规则
        log('17. 删除测试规则');
        await testAPI(`/rules/${createdRule.data.id}`, 'DELETE');
        log('测试规则删除成功');
        
        log('所有测试通过！🎉');
        
    } catch (error) {
        log('测试失败', error.message);
        process.exit(1);
    }
}

// 性能测试
async function performanceTest() {
    log('开始性能测试');
    
    try {
        // 批量创建提醒记录
        const batchSize = 100;
        const promises = [];
        
        for (let i = 0; i < batchSize; i++) {
            const reminder = {
                ...testReminder,
                shenqingbh: `202010123456.${i}`,
                subject: `测试提醒 ${i}`,
                content: `这是第 ${i} 个测试提醒`
            };
            promises.push(testAPI('', 'POST', reminder));
        }
        
        const startTime = Date.now();
        await Promise.all(promises);
        const endTime = Date.now();
        
        log(`批量创建 ${batchSize} 条提醒记录耗时: ${endTime - startTime}ms`);
        
        // 查询性能测试
        const queryStartTime = Date.now();
        await testAPI('?page=1&page_size=100');
        const queryEndTime = Date.now();
        
        log(`查询100条提醒记录耗时: ${queryEndTime - queryStartTime}ms`);
        
    } catch (error) {
        log('性能测试失败', error.message);
    }
}

// 错误处理测试
async function errorHandlingTest() {
    log('开始错误处理测试');
    
    try {
        // 测试无效的规则ID
        await testAPI('/rules/999999');
    } catch (error) {
        if (error.response?.status === 404) {
            log('404错误处理正常');
        }
    }
    
    try {
        // 测试无效的提醒记录ID
        await testAPI('/999999');
    } catch (error) {
        if (error.response?.status === 404) {
            log('404错误处理正常');
        }
    }
    
    try {
        // 测试重复的规则代码
        await testAPI('/rules', 'POST', testRule);
        await testAPI('/rules', 'POST', testRule);
    } catch (error) {
        if (error.response?.status === 400) {
            log('重复规则代码错误处理正常');
        }
    }
    
    log('错误处理测试完成');
}

// 主函数
async function main() {
    const args = process.argv.slice(2);
    
    if (args.includes('--performance')) {
        await performanceTest();
    } else if (args.includes('--error')) {
        await errorHandlingTest();
    } else {
        await runTests();
    }
}

// 运行测试
if (require.main === module) {
    main().catch(console.error);
}

module.exports = {
    testAPI,
    runTests,
    performanceTest,
    errorHandlingTest
}; 