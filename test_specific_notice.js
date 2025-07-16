const http = require('http');

// 测试指定申请号的通知书预览功能
async function testSpecificNotice() {
    console.log('🧪 测试申请号 2019110283391 的通知书预览功能\n');
    
    // 1. 首先通过申请号查找通知书ID
    const searchUrl = `http://localhost:8080/api/notice/list?keyword=2019110283391`;
    
    try {
        const searchResult = await makeHttpRequest(searchUrl);
        console.log('📋 搜索结果:', JSON.stringify(searchResult, null, 2));
        
        if (!searchResult.success || !searchResult.data || searchResult.data.length === 0) {
            console.log('❌ 未找到申请号为 2019110283391 的通知书');
            return;
        }
        
        const notice = searchResult.data[0];
        const noticeId = notice.ID;
        console.log(`✅ 找到通知书 ID: ${noticeId}`);
        
        // 2. 调用预览API
        const previewUrl = `http://localhost:8080/api/notice/preview-new?id=${noticeId}`;
        console.log(`\n🖼️ 调用预览API: ${previewUrl}`);
        
        const previewResult = await makeHttpRequest(previewUrl);
        console.log('📊 预览API响应:', JSON.stringify(previewResult, null, 2));
        
        if (!previewResult.success) {
            console.log('❌ 预览API调用失败');
            return;
        }
        
        const previewData = previewResult.data;
        console.log(`\n📁 文件统计:`);
        console.log(`  - 图片文件: ${previewData.imageFiles?.length || 0} 个`);
        console.log(`  - PDF文件: ${previewData.pdfFiles?.length || 0} 个`);
        console.log(`  - 其他文件: ${previewData.otherFiles?.length || 0} 个`);
        
        // 3. 详细分析图片文件
        if (previewData.imageFiles && previewData.imageFiles.length > 0) {
            console.log(`\n🖼️ 图片文件详情:`);
            previewData.imageFiles.forEach((file, index) => {
                console.log(`  ${index + 1}. 文件名: ${file.name}`);
                console.log(`     路径: ${file.path}`);
                console.log(`     大小: ${file.size} bytes`);
                console.log(`     类型: ${file.ext}`);
                
                // 构建预览URL
                const previewUrl = `/api/notice/file/?path=${encodeURIComponent(file.path)}`;
                const convertUrl = file.ext === '.tif' || file.ext === '.tiff' ? 
                    `${previewUrl}&convert=png` : previewUrl;
                
                console.log(`     预览URL: ${convertUrl}`);
                console.log(`     完整URL: http://localhost:8080${convertUrl}`);
                
                // 测试图片是否可访问
                testImageAccess(`http://localhost:8080${convertUrl}`, file.name);
            });
        } else {
            console.log('❌ 没有找到图片文件');
        }
        
    } catch (error) {
        console.error('❌ 测试过程中发生错误:', error);
    }
}

// HTTP请求工具函数
function makeHttpRequest(url) {
    return new Promise((resolve, reject) => {
        http.get(url, (res) => {
            let data = '';
            
            res.on('data', (chunk) => {
                data += chunk;
            });
            
            res.on('end', () => {
                try {
                    const result = JSON.parse(data);
                    resolve(result);
                } catch (error) {
                    console.error('JSON解析错误:', error);
                    console.log('原始响应:', data);
                    reject(error);
                }
            });
        }).on('error', (err) => {
            reject(err);
        });
    });
}

// 测试图片访问性
function testImageAccess(url, filename) {
    console.log(`\n🔍 测试图片访问: ${filename}`);
    
    http.get(url, (res) => {
        console.log(`     HTTP状态码: ${res.statusCode}`);
        console.log(`     Content-Type: ${res.headers['content-type']}`);
        console.log(`     Content-Length: ${res.headers['content-length']}`);
        
        if (res.statusCode === 200) {
            if (res.headers['content-type']?.startsWith('image/')) {
                console.log(`     ✅ 图片可正常访问`);
            } else {
                console.log(`     ⚠️ 状态码正常但内容类型不是图片`);
            }
        } else {
            console.log(`     ❌ 访问失败`);
        }
    }).on('error', (err) => {
        console.log(`     ❌ 网络错误: ${err.message}`);
    });
}

// 运行测试
testSpecificNotice(); 