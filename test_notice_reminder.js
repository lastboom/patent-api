// 通知书提醒功能测试脚本
// 使用方法: node test_notice_reminder.js

const http = require('http');

const BASE_URL = 'http://localhost:8080';

// 测试配置
const TEST_CONFIG = {
    notice_code: '200101',
    notice_name: '专利申请受理通知书',
    shenqingbh: '202310123456.7',
    famingmc: '一种智能专利管理系统',
    recipient: 'test@example.com'
};

// HTTP请求工具函数
function makeRequest(method, path, data = null) {
    return new Promise((resolve, reject) => {
        const options = {
            hostname: 'localhost',
            port: 8080,
            path: path,
            method: method,
            headers: {
                'Content-Type': 'application/json',
            }
        };

        const req = http.request(options, (res) => {
            let body = '';
            res.on('data', (chunk) => {
                body += chunk;
            });
            res.on('end', () => {
                try {
                    const response = JSON.parse(body);
                    resolve({ status: res.statusCode, data: response });
                } catch (error) {
                    resolve({ status: res.statusCode, data: body });
                }
            });
        });

        req.on('error', (error) => {
            reject(error);
        });

        if (data) {
            req.write(JSON.stringify(data));
        }
        req.end();
    });
}

// 测试用例
async function runTests() {
    console.log('🚀 开始测试通知书提醒功能...\n');

    try {
        // 测试1: 初始化默认规则
        console.log('📋 测试1: 初始化默认规则');
        const initResult = await makeRequest('POST', '/api/notice-reminder/initialize-rules');
        console.log('状态码:', initResult.status);
        console.log('响应:', JSON.stringify(initResult.data, null, 2));
        console.log('');

        // 测试2: 获取提醒规则列表
        console.log('📋 测试2: 获取提醒规则列表');
        const rulesResult = await makeRequest('GET', '/api/notice-reminder/rules');
        console.log('状态码:', rulesResult.status);
        if (rulesResult.data && rulesResult.data.data) {
            console.log(`找到 ${rulesResult.data.data.length} 条规则`);
            console.log('前3条规则:');
            rulesResult.data.data.slice(0, 3).forEach((rule, index) => {
                console.log(`  ${index + 1}. ${rule.notice_name} (${rule.notice_code}) - ${rule.reminder_type}`);
            });
        }
        console.log('');

        // 测试3: 创建通知书提醒
        console.log('📋 测试3: 创建通知书提醒');
        const createData = {
            notice_code: TEST_CONFIG.notice_code,
            notice_name: TEST_CONFIG.notice_name,
            shenqingbh: TEST_CONFIG.shenqingbh,
            famingmc: TEST_CONFIG.famingmc,
            recipient: TEST_CONFIG.recipient,
            priority: 'normal'
        };
        const createResult = await makeRequest('POST', '/api/notice-reminder/create', createData);
        console.log('状态码:', createResult.status);
        console.log('响应:', JSON.stringify(createResult.data, null, 2));
        console.log('');

        // 测试4: 获取统计信息
        console.log('📋 测试4: 获取统计信息');
        const statsResult = await makeRequest('GET', '/api/notice-reminder/stats');
        console.log('状态码:', statsResult.status);
        console.log('响应:', JSON.stringify(statsResult.data, null, 2));
        console.log('');

        // 测试5: 搜索提醒规则
        console.log('📋 测试5: 搜索提醒规则');
        const searchResult = await makeRequest('GET', '/api/notice-reminder/search?keyword=申请&reminder_type=forward');
        console.log('状态码:', searchResult.status);
        if (searchResult.data && searchResult.data.data) {
            console.log(`搜索到 ${searchResult.data.data.length} 条规则`);
        }
        console.log('');

        // 测试6: 处理通知书提醒
        console.log('📋 测试6: 处理通知书提醒');
        const processResult = await makeRequest('POST', '/api/notice-reminder/process');
        console.log('状态码:', processResult.status);
        console.log('响应:', JSON.stringify(processResult.data, null, 2));
        console.log('');

        // 测试7: 根据提醒类型获取规则
        console.log('📋 测试7: 根据提醒类型获取规则');
        const typeResult = await makeRequest('GET', '/api/notice-reminder/rules/by-type?reminder_type=forward');
        console.log('状态码:', typeResult.status);
        if (typeResult.data && typeResult.data.data) {
            console.log(`找到 ${typeResult.data.data.length} 条转发提醒规则`);
        }
        console.log('');

        // 测试8: 根据优先级获取规则
        console.log('📋 测试8: 根据优先级获取规则');
        const priorityResult = await makeRequest('GET', '/api/notice-reminder/rules/by-priority?priority=1');
        console.log('状态码:', priorityResult.status);
        if (priorityResult.data && priorityResult.data.data) {
            console.log(`找到 ${priorityResult.data.data.length} 条优先级为1的规则`);
        }
        console.log('');

        console.log('✅ 所有测试完成！');

    } catch (error) {
        console.error('❌ 测试过程中发生错误:', error.message);
    }
}

// 性能测试
async function performanceTest() {
    console.log('\n🚀 开始性能测试...\n');

    try {
        const startTime = Date.now();
        
        // 并发测试：同时创建多个提醒
        const promises = [];
        for (let i = 0; i < 5; i++) {
            const testData = {
                notice_code: `20010${i + 1}`,
                notice_name: `测试通知书${i + 1}`,
                shenqingbh: `20231012345${i}.7`,
                famingmc: `测试发明${i + 1}`,
                recipient: `test${i}@example.com`,
                priority: 'normal'
            };
            promises.push(makeRequest('POST', '/api/notice-reminder/create', testData));
        }

        const results = await Promise.all(promises);
        const endTime = Date.now();
        const duration = endTime - startTime;

        console.log(`📊 性能测试结果:`);
        console.log(`- 并发请求数: 5`);
        console.log(`- 总耗时: ${duration}ms`);
        console.log(`- 平均响应时间: ${duration / 5}ms`);
        console.log(`- 成功率: ${results.filter(r => r.status === 200).length}/${results.length}`);

        results.forEach((result, index) => {
            console.log(`  请求${index + 1}: ${result.status === 200 ? '✅' : '❌'} (${result.status})`);
        });

    } catch (error) {
        console.error('❌ 性能测试失败:', error.message);
    }
}

// 错误处理测试
async function errorHandlingTest() {
    console.log('\n🚀 开始错误处理测试...\n');

    try {
        // 测试1: 无效的通知书编码
        console.log('📋 测试1: 无效的通知书编码');
        const invalidCodeData = {
            notice_code: '999999',
            notice_name: '不存在的通知书',
            shenqingbh: '202310123456.7',
            recipient: 'test@example.com'
        };
        const invalidResult = await makeRequest('POST', '/api/notice-reminder/create', invalidCodeData);
        console.log('状态码:', invalidResult.status);
        console.log('响应:', JSON.stringify(invalidResult.data, null, 2));
        console.log('');

        // 测试2: 缺少必填字段
        console.log('📋 测试2: 缺少必填字段');
        const missingFieldData = {
            notice_code: '200101',
            // 缺少 notice_name 和 shenqingbh
            recipient: 'test@example.com'
        };
        const missingResult = await makeRequest('POST', '/api/notice-reminder/create', missingFieldData);
        console.log('状态码:', missingResult.status);
        console.log('响应:', JSON.stringify(missingResult.data, null, 2));
        console.log('');

        // 测试3: 无效的规则ID
        console.log('📋 测试3: 无效的规则ID');
        const invalidIdResult = await makeRequest('GET', '/api/notice-reminder/rule/999999');
        console.log('状态码:', invalidIdResult.status);
        console.log('响应:', JSON.stringify(invalidIdResult.data, null, 2));
        console.log('');

        console.log('✅ 错误处理测试完成！');

    } catch (error) {
        console.error('❌ 错误处理测试失败:', error.message);
    }
}

// 主函数
async function main() {
    console.log('🎯 通知书提醒功能测试套件');
    console.log('================================\n');

    // 运行基本功能测试
    await runTests();

    // 运行性能测试
    await performanceTest();

    // 运行错误处理测试
    await errorHandlingTest();

    console.log('\n🎉 所有测试套件执行完成！');
}

// 如果直接运行此脚本
if (require.main === module) {
    main().catch(console.error);
}

module.exports = {
    makeRequest,
    runTests,
    performanceTest,
    errorHandlingTest
}; 