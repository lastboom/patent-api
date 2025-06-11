package routes

import (
	"net/http"
	"patent-api/api/controller"
)

// CORSMiddleware CORS跨域中间件
func CORSMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 设置CORS响应头
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Origin, Content-Type, Accept, Authorization, X-Requested-With")
		w.Header().Set("Access-Control-Allow-Credentials", "true")
		w.Header().Set("Access-Control-Max-Age", "86400") // 24小时预检缓存

		// 处理预检请求
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// 继续处理实际请求
		next.ServeHTTP(w, r)
	}
}

// SetupRoutes 设置所有路由
func SetupRoutes(noticeController *controller.NoticeController) {
	// 通知书相关接口 (应用CORS中间件)
	http.HandleFunc("/api/notice/upload", CORSMiddleware(noticeController.UploadZip))
	http.HandleFunc("/api/notice/list", CORSMiddleware(noticeController.GetNoticeList))
	http.HandleFunc("/api/notice/detail", CORSMiddleware(noticeController.GetNoticeDetail))
	http.HandleFunc("/api/notice/stats", CORSMiddleware(noticeController.GetNoticeStats))
	http.HandleFunc("/api/notice/expired", CORSMiddleware(noticeController.GetExpiredNotices))
	http.HandleFunc("/api/notice/status", CORSMiddleware(noticeController.UpdateNoticeStatus))
	http.HandleFunc("/api/notice/delete", CORSMiddleware(noticeController.DeleteNotice))
	http.HandleFunc("/api/notice/preview", CORSMiddleware(noticeController.GetNoticePreview))
	http.HandleFunc("/api/notice/preview-new", CORSMiddleware(noticeController.GetNoticePreviewNew))

	// 健康检查接口
	http.HandleFunc("/health", CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","message":"服务运行正常"}`))
	}))

	// 首页接口
	http.HandleFunc("/", CORSMiddleware(func(w http.ResponseWriter, r *http.Request) {
		// 只处理根路径请求
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		html := `
<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>专利管理API - 接口文档</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: 'SF Pro Display', -apple-system, BlinkMacSystemFont, 'Segoe UI', 'PingFang SC', 'Hiragino Sans GB', 'Microsoft YaHei', sans-serif;
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            min-height: 100vh;
            padding: 20px;
        }
        .container {
            max-width: 1200px;
            margin: 0 auto;
            background: rgba(255, 255, 255, 0.95);
            border-radius: 20px;
            padding: 40px;
            box-shadow: 0 20px 60px rgba(0, 0, 0, 0.1);
            backdrop-filter: blur(10px);
        }
        .header {
            text-align: center;
            margin-bottom: 40px;
        }
        .title {
            font-size: 3em;
            font-weight: 700;
            background: linear-gradient(135deg, #667eea, #764ba2);
            -webkit-background-clip: text;
            -webkit-text-fill-color: transparent;
            margin-bottom: 10px;
        }
        .subtitle {
            font-size: 1.2em;
            color: #666;
            margin-bottom: 20px;
        }
        .badge {
            display: inline-block;
            background: linear-gradient(135deg, #ff6b6b, #ee5a24);
            color: white;
            padding: 8px 16px;
            border-radius: 25px;
            font-size: 0.9em;
            font-weight: 600;
        }
        .api-grid {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(350px, 1fr));
            gap: 20px;
            margin-top: 30px;
        }
        .api-card {
            background: white;
            border: 2px solid #f0f0f0;
            border-radius: 15px;
            padding: 20px;
            transition: all 0.3s ease;
            position: relative;
            overflow: hidden;
        }
        .api-card:hover {
            transform: translateY(-5px);
            box-shadow: 0 15px 35px rgba(0, 0, 0, 0.1);
            border-color: #667eea;
        }
        .api-card::before {
            content: '';
            position: absolute;
            top: 0;
            left: 0;
            width: 100%;
            height: 4px;
            background: linear-gradient(135deg, #667eea, #764ba2);
        }
        .method {
            font-weight: 700;
            padding: 4px 8px;
            border-radius: 6px;
            font-size: 0.8em;
            margin-right: 10px;
        }
        .method.get { background: #e8f5e8; color: #28a745; }
        .method.post { background: #fff3cd; color: #fd7e14; }
        .path {
            font-family: 'Monaco', 'Menlo', monospace;
            color: #495057;
            margin: 8px 0;
            font-size: 0.9em;
        }
        .description {
            color: #6c757d;
            font-size: 0.9em;
            margin-top: 8px;
        }
        .cors-info {
            background: linear-gradient(135deg, #28a745, #20c997);
            color: white;
            padding: 20px;
            border-radius: 15px;
            text-align: center;
            margin-top: 30px;
        }
        .cors-info h3 {
            margin-bottom: 10px;
            font-size: 1.3em;
        }
        .server-info {
            text-align: center;
            margin-top: 30px;
            padding: 20px;
            background: #f8f9fa;
            border-radius: 15px;
        }
        .server-url {
            font-family: 'Monaco', 'Menlo', monospace;
            background: #343a40;
            color: #28a745;
            padding: 10px 15px;
            border-radius: 8px;
            display: inline-block;
            margin-top: 10px;
        }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1 class="title">🚀 专利管理API</h1>
            <p class="subtitle">Professional Patent Management API Service</p>
            <span class="badge">✨ 已启用CORS跨域支持</span>
        </div>

        <div class="api-grid">
            <div class="api-card">
                <span class="method post">POST</span>
                <div class="path">/api/notice/upload</div>
                <div class="description">📁 上传专利通知书ZIP文件，自动解析并存储</div>
            </div>
            
            <div class="api-card">
                <span class="method get">GET</span>
                <div class="path">/api/notice/list</div>
                <div class="description">📋 获取通知书列表，支持分页和基础查询</div>
            </div>
            
            <div class="api-card">
                <span class="method post">POST</span>
                <div class="path">/api/notice/list</div>
                <div class="description">🔍 高级搜索通知书，支持多条件组合查询</div>
            </div>
            
            <div class="api-card">
                <span class="method get">GET</span>
                <div class="path">/api/notice/detail</div>
                <div class="description">📄 获取指定通知书的详细信息和附件列表</div>
            </div>
            
            <div class="api-card">
                <span class="method get">GET</span>
                <div class="path">/api/notice/stats</div>
                <div class="description">📊 获取通知书统计信息和数据概览</div>
            </div>
            
            <div class="api-card">
                <span class="method get">GET</span>
                <div class="path">/api/notice/expired</div>
                <div class="description">⏰ 查询即将到期的通知书，支持天数筛选</div>
            </div>
            
            <div class="api-card">
                <span class="method post">POST</span>
                <div class="path">/api/notice/status</div>
                <div class="description">🔄 更新通知书状态（待处理/处理中/已完成）</div>
            </div>
            
            <div class="api-card">
                <span class="method post">POST</span>
                <div class="path">/api/notice/delete</div>
                <div class="description">🗑️ 删除指定的通知书记录</div>
            </div>
            
            <div class="api-card">
                <span class="method get">GET</span>
                <div class="path">/api/notice/preview</div>
                <div class="description">👁️ 预览通知书文件，按类型分类显示</div>
            </div>
            
            <div class="api-card">
                <span class="method get">GET</span>
                <div class="path">/health</div>
                <div class="description">💚 服务健康检查，返回运行状态</div>
            </div>
        </div>

        <div class="cors-info">
            <h3>🔀 跨域支持 (CORS)</h3>
            <p>所有API接口均支持跨域访问，前端应用可直接调用，无需代理。支持所有常用HTTP方法和自定义请求头。</p>
        </div>

        <div class="server-info">
            <h3>🌐 服务信息</h3>
            <p>服务地址：<span class="server-url">http://localhost:8080</span></p>
            <p style="margin-top: 10px; color: #666;">响应格式：JSON | 字符编码：UTF-8 | 请求方式：GET/POST</p>
        </div>
    </div>
</body>
</html>`
		w.Write([]byte(html))
	}))
}
