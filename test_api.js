const https = require('https');
const http = require('http');

// 测试API的函数
async function testAPI(url, description) {
    console.log(`\n=== ${description} ===`);
    console.log(`URL: ${url}`);
    
    return new Promise((resolve, reject) => {
        const client = url.startsWith('https') ? https : http;
        
        client.get(url, (res) => {
            let data = '';
            
            res.on('data', (chunk) => {
                data += chunk;
            });
            
            res.on('end', () => {
                try {
                    const result = JSON.parse(data);
                    console.log(`状态码: ${res.statusCode}`);
                    console.log(`响应:`, JSON.stringify(result, null, 2));
                    resolve(result);
                } catch (error) {
                    console.error('JSON解析错误:', error);
                    console.log('原始响应:', data);
                    reject(error);
                }
            });
        }).on('error', (err) => {
            console.error('请求错误:', err);
            reject(err);
        });
    });
}

// 主测试函数
async function runTests() {
    const API_BASE = 'http://localhost:8080';
    
    console.log('🚀 开始测试专利管理系统API');
    console.log('确保后端服务运行在', API_BASE);
    
    try {
        // 测试1：健康检查
        await testAPI(`${API_BASE}/health`, '健康检查');
        
        // 测试2：通知书详情页API
        const detailResult = await testAPI(`${API_BASE}/api/notice/detail?id=1`, '通知书详情页API');
        
        if (detailResult.success && detailResult.data.attachments) {
            console.log(`\n📎 详情页附件数量: ${detailResult.data.attachments.length}`);
            detailResult.data.attachments.forEach((att, index) => {
                console.log(`  ${index + 1}. ${att.file_name} (${att.file_type})`);
                console.log(`     路径: ${att.file_path || att.relative_path}`);
            });
        }
        
        // 测试3：通知书预览页API
        const previewResult = await testAPI(`${API_BASE}/api/notice/preview-new?id=1`, '通知书预览页API');
        
        if (previewResult.success && previewResult.data) {
            console.log(`\n🖼️ 预览页文件统计:`);
            console.log(`  图片文件: ${previewResult.data.imageFiles.length}`);
            console.log(`  PDF文件: ${previewResult.data.pdfFiles.length}`);
            console.log(`  其他文件: ${previewResult.data.otherFiles.length}`);
            console.log(`  版本: ${previewResult.data.version}`);
            
            if (previewResult.data.imageFiles.length > 0) {
                console.log(`\n🖼️ 图片文件列表:`);
                previewResult.data.imageFiles.forEach((img, index) => {
                    console.log(`  ${index + 1}. ${img.name} (${img.type})`);
                    console.log(`     路径: ${img.path}`);
                    console.log(`     大小: ${img.size} bytes`);
                });
            }
            
            if (previewResult.data.pdfFiles.length > 0) {
                console.log(`\n📄 PDF文件列表:`);
                previewResult.data.pdfFiles.forEach((pdf, index) => {
                    console.log(`  ${index + 1}. ${pdf.name} (${pdf.type})`);
                    console.log(`     路径: ${pdf.path}`);
                    console.log(`     大小: ${pdf.size} bytes`);
                });
            }
        }
        
        // 测试4：如果有图片文件，测试图片URL
        if (previewResult.success && previewResult.data.imageFiles.length > 0) {
            const firstImage = previewResult.data.imageFiles[0];
            const imageUrl = `${API_BASE}/api/notice/file/?path=${encodeURIComponent(firstImage.path)}&convert=png`;
            
            console.log(`\n🔗 测试图片URL: ${imageUrl}`);
            
            // 测试图片访问
            await new Promise((resolve, reject) => {
                http.get(imageUrl, (res) => {
                    console.log(`图片响应状态码: ${res.statusCode}`);
                    console.log(`图片响应头: Content-Type=${res.headers['content-type']}, Content-Length=${res.headers['content-length']}`);
                    
                    if (res.statusCode === 200) {
                        console.log('✅ 图片URL测试成功');
                    } else {
                        console.log('❌ 图片URL测试失败');
                    }
                    
                    res.on('data', () => {}); // 消费响应数据
                    res.on('end', () => resolve());
                }).on('error', (err) => {
                    console.error('图片请求错误:', err);
                    reject(err);
                });
            });
        }
        
        console.log('\n🎉 所有测试完成');
        
    } catch (error) {
        console.error('❌ 测试失败:', error);
    }
}

// 运行测试
runTests(); 