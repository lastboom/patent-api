# 专利管理系统 - 前端

基于 Vue 3 + Element Plus 的专利通知书管理系统前端应用。

## 功能特性

- 📊 **仪表盘**: 系统概览和统计信息
- 📄 **通知书管理**: 通知书列表、详情查看、状态管理
- 📤 **文件上传**: 支持普通上传和安全加密上传
- 📈 **统计信息**: 数据统计和图表展示
- ⚠️ **到期提醒**: 即将到期的通知书管理
- 🔐 **安全管理**: 文件加密、设备认证、安全检查

## 技术栈

- **Vue 3**: 响应式前端框架
- **Element Plus**: UI 组件库
- **Vue Router**: 路由管理
- **Axios**: HTTP 客户端
- **Pinia**: 状态管理
- **Vite**: 构建工具

## 快速开始

### 安装依赖

```bash
npm install
```

### 开发环境

```bash
npm run dev
```

应用将在 `http://localhost:3000` 启动，并自动代理API请求到 `http://localhost:8080`。

### 构建生产版本

```bash
npm run build
```

### 预览生产版本

```bash
npm run preview
```

## 目录结构

```
web/
├── src/
│   ├── components/        # 公共组件
│   ├── views/            # 页面组件
│   │   ├── Layout.vue    # 主布局
│   │   ├── Dashboard.vue # 仪表盘
│   │   ├── Notices.vue   # 通知书管理
│   │   ├── Upload.vue    # 文件上传
│   │   └── ...           # 其他页面
│   ├── services/         # API服务
│   │   └── api.js        # API封装
│   ├── router/           # 路由配置
│   │   └── index.js      # 路由定义
│   ├── App.vue           # 根组件
│   └── main.js           # 应用入口
├── package.json          # 项目配置
├── vite.config.js        # Vite配置
└── index.html            # HTML模板
```

## 主要功能

### 1. 仪表盘
- 显示系统统计信息
- 快速操作入口
- 系统状态监控
- 最近通知书列表

### 2. 通知书管理
- 通知书列表和搜索
- 详情查看和编辑
- 状态管理
- 批量操作

### 3. 文件上传
- 拖拽上传
- 进度显示
- 安全加密上传
- 上传历史记录

### 4. 统计信息
- 数据统计图表
- 处理进度展示
- 实时数据更新

### 5. 安全管理
- 安全状态监控
- 文件加密/解密
- 设备认证
- 安全检查

## API接口

前端通过以下API与后端交互：

- `GET /api/notice/list` - 获取通知书列表
- `GET /api/notice/detail` - 获取通知书详情
- `POST /api/notice/upload` - 上传文件
- `GET /api/notice/stats` - 获取统计信息
- `POST /api/secure/notice/upload` - 安全上传
- `GET /api/health` - 健康检查

## 配置说明

### 开发环境配置
- 端口: 3000
- API代理: localhost:8080
- 热更新: 启用

### 生产环境配置
- 构建优化: 启用
- 代码分割: 启用
- 资源压缩: 启用

## 部署说明

1. 构建生产版本：
   ```bash
   npm run build
   ```

2. 部署 `dist` 目录到 Web 服务器

3. 配置 Web 服务器代理 `/api` 路径到后端服务

## 开发指南

### 添加新页面
1. 在 `src/views/` 创建新的 Vue 组件
2. 在 `src/router/index.js` 添加路由配置
3. 在 `src/views/Layout.vue` 添加菜单项

### 添加新API
1. 在 `src/services/api.js` 添加API方法
2. 在对应页面组件中导入使用

### 样式规范
- 使用 Element Plus 组件样式
- 自定义样式使用 scoped
- 遵循响应式设计原则

## 故障排除

### 常见问题

1. **API请求失败**
   - 检查后端服务是否启动
   - 确认API路径是否正确
   - 检查代理配置

2. **样式显示异常**
   - 确认Element Plus是否正确导入
   - 检查CSS样式冲突

3. **路由不工作**
   - 检查路由配置
   - 确认组件导入路径

## 许可证

本项目采用 MIT 许可证。 