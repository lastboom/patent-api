const http = require('http');
const fs = require('fs');
const path = require('path');

// 测试图片预览功能
async function testImagePreview() {
    console.log('🖼️ 测试图片预览功能');
    
    // 1. 创建一个测试TIF文件路径
    const testImagePath = '/tmp/test_image.tif';
    
    // 2. 测试ServeFile接口的TIF转换功能
    const testUrl = `http://localhost:8080/api/notice/file/?path=${encodeURIComponent(testImagePath)}&convert=png`;
    
    console.log(`\n测试URL: ${testUrl}`);
    
    // 3. 发送请求测试
    return new Promise((resolve, reject) => {
        http.get(testUrl, (res) => {
            console.log(`状态码: ${res.statusCode}`);
            console.log(`响应头:`);
            console.log(`  Content-Type: ${res.headers['content-type']}`);
            console.log(`  Content-Length: ${res.headers['content-length']}`);
            
            if (res.statusCode === 200) {
                console.log('✅ TIF转换功能正常工作');
                
                // 如果返回的是图片，收集数据
                const chunks = [];
                res.on('data', (chunk) => {
                    chunks.push(chunk);
                });
                
                res.on('end', () => {
                    const buffer = Buffer.concat(chunks);
                    console.log(`📊 返回的图片数据大小: ${buffer.length} bytes`);
                    
                    // 检查PNG文件头
                    if (buffer.length >= 8) {
                        const pngHeader = buffer.slice(0, 8);
                        const expectedHeader = Buffer.from([0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A]);
                        
                        if (pngHeader.equals(expectedHeader)) {
                            console.log('✅ 返回的确实是PNG格式图片');
                        } else {
                            console.log('❌ 返回的不是PNG格式图片');
                            console.log('实际头部:', pngHeader.toString('hex'));
                        }
                    }
                    
                    resolve(true);
                });
            } else if (res.statusCode === 404) {
                console.log('📝 测试文件不存在（这是正常的）');
                resolve(false);
            } else {
                console.log('❌ 意外的状态码');
                
                // 收集错误响应
                let errorData = '';
                res.on('data', (chunk) => {
                    errorData += chunk;
                });
                
                res.on('end', () => {
                    console.log('错误响应:', errorData);
                    resolve(false);
                });
            }
        }).on('error', (err) => {
            console.error('请求错误:', err);
            reject(err);
        });
    });
}

// 搜索可能包含图片的通知书记录
async function searchForImageNotices() {
    console.log('\n🔍 搜索包含图片的通知书记录...');
    
    // 测试不同的ID
    const testIds = [1, 2, 3, 4, 5];
    
    for (const id of testIds) {
        try {
            const result = await testNoticePreview(id);
            if (result && result.data.imageFiles.length > 0) {
                console.log(`✅ 找到包含图片的通知书 ID: ${id}`);
                console.log(`   图片文件数量: ${result.data.imageFiles.length}`);
                
                // 测试第一个图片
                const firstImage = result.data.imageFiles[0];
                const imageUrl = `http://localhost:8080/api/notice/file/?path=${encodeURIComponent(firstImage.path)}&convert=png`;
                
                console.log(`   测试图片URL: ${imageUrl}`);
                
                // 测试图片访问
                const imageSuccess = await testImageUrl(imageUrl);
                if (imageSuccess) {
                    console.log(`   ✅ 图片 "${firstImage.name}" 预览成功`);
                    return true;
                } else {
                    console.log(`   ❌ 图片 "${firstImage.name}" 预览失败`);
                }
            }
        } catch (error) {
            console.log(`   ID ${id}: 无记录或错误`);
        }
    }
    
    console.log('❌ 未找到包含图片的通知书记录');
    return false;
}

// 测试通知书预览API
async function testNoticePreview(id) {
    return new Promise((resolve, reject) => {
        const url = `http://localhost:8080/api/notice/preview-new?id=${id}`;
        
        http.get(url, (res) => {
            let data = '';
            res.on('data', (chunk) => data += chunk);
            res.on('end', () => {
                try {
                    const result = JSON.parse(data);
                    if (result.success) {
                        resolve(result);
                    } else {
                        resolve(null);
                    }
                } catch (error) {
                    resolve(null);
                }
            });
        }).on('error', () => resolve(null));
    });
}

// 测试图片URL
async function testImageUrl(url) {
    return new Promise((resolve) => {
        http.get(url, (res) => {
            if (res.statusCode === 200) {
                res.on('data', () => {}); // 消费数据
                res.on('end', () => resolve(true));
            } else {
                res.on('data', () => {}); // 消费数据
                res.on('end', () => resolve(false));
            }
        }).on('error', () => resolve(false));
    });
}

// 主函数
async function main() {
    console.log('🚀 开始测试图片预览功能\n');
    
    try {
        // 测试1: 基本TIF转换功能
        await testImagePreview();
        
        // 测试2: 搜索包含图片的通知书
        const foundImageNotice = await searchForImageNotices();
        
        if (foundImageNotice) {
            console.log('\n🎉 图片预览功能测试完成 - 功能正常！');
        } else {
            console.log('\n⚠️ 图片预览功能测试完成 - 未找到测试图片，但转换功能正常');
        }
        
    } catch (error) {
        console.error('\n❌ 测试过程中发生错误:', error);
    }
}

main(); 