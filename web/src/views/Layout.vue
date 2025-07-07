<template>
  <div class="layout-container">
    <el-container>
      <!-- 侧边菜单 -->
      <el-aside :width="sidebarWidth" v-if="!isMenuHidden">
        <div class="logo">
          <el-icon><Document /></el-icon>
          <h2 v-if="!isCollapse">专利管理系统</h2>
        </div>
        <el-menu
          :default-active="activeMenu"
          class="el-menu-vertical"
          @select="handleMenuSelect"
          :collapse="isCollapse"
        >
          <el-menu-item index="/dashboard">
            <el-icon><Odometer /></el-icon>
            <template #title>仪表盘</template>
          </el-menu-item>
          <el-menu-item index="/notices">
            <el-icon><Document /></el-icon>
            <template #title>通知书管理</template>
          </el-menu-item>
          <el-menu-item index="/upload">
            <el-icon><Upload /></el-icon>
            <template #title>文件上传</template>
          </el-menu-item>
          
          <!-- 数据管理子菜单 -->
          <el-sub-menu index="data-management">
            <template #title>
              <el-icon><Grid /></el-icon>
              <span>数据管理</span>
            </template>
            <el-menu-item index="/customers">
              <el-icon><User /></el-icon>
              <template #title>客户管理</template>
            </el-menu-item>
            <el-menu-item index="/agents">
              <el-icon><UserFilled /></el-icon>
              <template #title>代理人管理</template>
            </el-menu-item>
          </el-sub-menu>
          
          <!-- 费用管理子菜单 -->
          <el-sub-menu index="fee-management">
            <template #title>
              <el-icon><Money /></el-icon>
              <span>费用管理</span>
            </template>
            <el-menu-item index="/fee-records">
              <el-icon><List /></el-icon>
              <template #title>费用记录</template>
            </el-menu-item>
            <el-menu-item index="/fee-rules">
              <el-icon><Setting /></el-icon>
              <template #title>计算规则</template>
            </el-menu-item>
            <el-menu-item index="/fee-schedules">
              <el-icon><Calendar /></el-icon>
              <template #title>缴费计划</template>
            </el-menu-item>
            <el-menu-item index="/fee-reminders">
              <el-icon><Bell /></el-icon>
              <template #title>缴费提醒</template>
            </el-menu-item>
          </el-sub-menu>
          
          <el-menu-item index="/stats">
            <el-icon><PieChart /></el-icon>
            <template #title>统计信息</template>
          </el-menu-item>
          <el-menu-item index="/expired">
            <el-icon><Warning /></el-icon>
            <template #title>即将到期</template>
          </el-menu-item>
        </el-menu>
      </el-aside>
      
      <!-- 主体内容 -->
      <el-container>
        <!-- 顶部导航 -->
        <el-header class="header">
          <div class="header-left">
            <el-button 
              @click="toggleMenuVisibility" 
              :icon="isMenuHidden ? 'Menu' : 'Close'"
              circle
              size="small"
              title="隐藏/显示菜单"
            />
            <el-button 
              v-if="!isMenuHidden"
              @click="toggleCollapse" 
              :icon="isCollapse ? 'Expand' : 'Fold'"
              circle
              size="small"
              title="折叠/展开菜单"
            />
            <el-breadcrumb separator="/">
              <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
              <el-breadcrumb-item>{{ currentPageTitle }}</el-breadcrumb-item>
            </el-breadcrumb>
          </div>
          <div class="header-right">
            <el-button @click="refreshPage" :icon="Refresh" circle size="small" />
            <el-button @click="checkHealth" :icon="Connection" circle size="small" />
            
            <!-- 用户信息下拉菜单 -->
            <el-dropdown @command="handleUserCommand" class="user-dropdown">
              <span class="user-info">
                <el-avatar :size="32" :icon="UserFilled" />
                <span class="username">{{ currentUser?.real_name || currentUser?.username || '用户' }}</span>
                <el-icon class="arrow-down"><ArrowDown /></el-icon>
              </span>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item command="profile">
                    <el-icon><User /></el-icon>
                    个人信息
                  </el-dropdown-item>
                  <el-dropdown-item command="changePassword">
                    <el-icon><Lock /></el-icon>
                    修改密码
                  </el-dropdown-item>
                  <el-dropdown-item divided command="logout">
                    <el-icon><SwitchButton /></el-icon>
                    退出登录
                  </el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </el-header>
        
        <!-- 主要内容区域 -->
        <el-main class="main-content">
          <router-view v-slot="{ Component }">
            <transition name="fade" mode="out-in">
              <component :is="Component" />
            </transition>
          </router-view>
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { healthApi, authApi } from '@/services/api'
import { 
  Document, 
  Odometer, 
  Upload, 
  PieChart, 
  Warning, 
  Lock,
  Expand,
  Fold,
  Refresh,
  Connection,
  Menu,
  Close,
  Grid,
  User,
  UserFilled,
  Money,
  List,
  Setting,
  Calendar,
  Bell,
  ArrowDown,
  SwitchButton
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
const isCollapse = ref(false)
const isMenuHidden = ref(false)
const currentUser = ref(null)

// 计算侧边栏宽度
const sidebarWidth = computed(() => {
  if (isMenuHidden.value) return '0px'
  return isCollapse.value ? '64px' : '240px'
})

// 当前激活的菜单项
const activeMenu = computed(() => {
  return route.path
})

// 当前页面标题
const currentPageTitle = computed(() => {
  return route.meta.title || '专利管理系统'
})

// 菜单选择处理
const handleMenuSelect = (index) => {
  router.push(index)
}

// 切换菜单折叠状态
const toggleCollapse = () => {
  isCollapse.value = !isCollapse.value
}

// 切换菜单隐藏/显示
const toggleMenuVisibility = () => {
  isMenuHidden.value = !isMenuHidden.value
  // 如果菜单隐藏，也要取消折叠状态
  if (isMenuHidden.value) {
    isCollapse.value = false
  }
}

// 刷新页面
const refreshPage = () => {
  window.location.reload()
}

// 检查健康状态
const checkHealth = async () => {
  try {
    await healthApi.check()
    ElMessage.success('服务状态正常')
  } catch (error) {
    ElMessage.error('服务状态异常')
  }
}

// 获取当前用户信息
const getCurrentUser = async () => {
  try {
    const response = await authApi.getCurrentUser()
    if (response.success) {
      currentUser.value = response.data
      // 同步更新localStorage中的用户信息
      localStorage.setItem('user', JSON.stringify(response.data))
    }
  } catch (error) {
    console.error('获取用户信息失败:', error)
    // 如果获取用户信息失败，可能是token过期，跳转到登录页
    logout()
  }
}

// 用户命令处理
const handleUserCommand = async (command) => {
  if (command === 'profile') {
    ElMessage.info('个人信息功能开发中...')
  } else if (command === 'changePassword') {
    ElMessage.info('修改密码功能开发中...')
  } else if (command === 'logout') {
    await logout()
  }
}

// 退出登录
const logout = async () => {
  try {
    await ElMessageBox.confirm('确定要退出登录吗？', '提示', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })

    // 调用登出API
    try {
      await authApi.logout()
    } catch (error) {
      console.error('登出API调用失败:', error)
      // 即使API调用失败，也要清除本地数据
    }

    // 清除本地存储
    localStorage.removeItem('token')
    localStorage.removeItem('user')
    localStorage.removeItem('permissions')

    ElMessage.success('已退出登录')
    router.push('/login')
  } catch (error) {
    // 用户取消登出
  }
}

onMounted(() => {
  console.log('专利管理系统已启动')
  
  // 从localStorage获取用户信息
  const userStr = localStorage.getItem('user')
  if (userStr) {
    try {
      currentUser.value = JSON.parse(userStr)
    } catch (error) {
      console.error('解析用户信息失败:', error)
    }
  }
  
  // 获取最新的用户信息
  getCurrentUser()
})
</script>

<style scoped>
.layout-container {
  height: 100vh;
  font-family: 'PingFang SC', 'Microsoft YaHei', 'Helvetica Neue', Arial, sans-serif;
}

/* Logo区域样式 */
.logo {
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 20px 16px;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: #ffffff;
  font-weight: 600;
  border-bottom: 1px solid rgba(255, 255, 255, 0.1);
  transition: all 0.3s ease;
}

.logo .el-icon {
  margin-right: 12px;
  font-size: 28px;
  color: #ffffff;
}

.logo h2 {
  margin: 0;
  font-size: 18px;
  font-weight: 600;
  color: #ffffff;
  letter-spacing: 0.5px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* 侧边栏样式 */
.el-aside {
  background: #2c3e50;
  color: #ecf0f1;
  transition: width 0.3s ease;
  box-shadow: 2px 0 4px rgba(0, 0, 0, 0.1);
}

/* 菜单整体样式 */
.el-menu {
  border-right: none;
  background: transparent;
  font-family: 'PingFang SC', 'Microsoft YaHei', sans-serif;
}

/* 菜单项基础样式 - 统一风格 */
.el-menu-item {
  color: #bdc3c7 !important;
  font-size: 14px;
  font-weight: 500;
  padding: 0 20px;
  margin: 2px 12px;
  border-radius: 6px;
  transition: all 0.2s ease;
  border: none;
  background: transparent;
  height: 48px;
  line-height: 48px;
}

.el-menu-item:hover {
  background: rgba(52, 152, 219, 0.15) !important;
  color: #3498db !important;
  transform: none;
}

.el-menu-item.is-active {
  background: rgba(52, 152, 219, 0.2) !important;
  color: #3498db !important;
  font-weight: 600;
  border-left: 3px solid #3498db;
}

/* 菜单项图标样式 */
.el-menu-item .el-icon {
  color: inherit !important;
  font-size: 18px;
  margin-right: 12px;
}

/* 菜单项文字样式 */
.el-menu-item span {
  font-weight: inherit;
}

/* 子菜单标题样式 - 与普通菜单项保持一致 */
.el-sub-menu .el-sub-menu__title {
  color: #ffffff !important;
  font-size: 14px;
  font-weight: 500;
  padding: 0 20px;
  margin: 2px 12px;
  border-radius: 6px;
  transition: all 0.2s ease;
  background: transparent;
  height: 48px;
  line-height: 48px;
}

.el-sub-menu .el-sub-menu__title:hover {
  background: rgba(155, 89, 182, 0.15) !important;
  color: #9b59b6 !important;
  transform: none;
}

/* 子菜单展开状态样式 */
.el-sub-menu.is-opened .el-sub-menu__title {
  background: rgba(155, 89, 182, 0.2) !important;
  color: #9b59b6 !important;
  border-left: 3px solid #9b59b6;
}

/* 子菜单标题图标 */
.el-sub-menu .el-sub-menu__title .el-icon {
  color: inherit !important;
  font-size: 18px;
  margin-right: 12px;
}

/* 子菜单标题文字 */
.el-sub-menu .el-sub-menu__title span {
  font-weight: inherit;
  color: inherit !important;
}

/* 子菜单项样式 - 简化设计 */
.el-sub-menu .el-menu-item {
  background: transparent !important;
  color: #95a5a6 !important;
  margin: 1px 16px 1px 32px;
  padding: 0 16px;
  font-size: 13px;
  border-radius: 4px;
  height: 40px;
  line-height: 40px;
}

.el-sub-menu .el-menu-item:hover {
  background: rgba(39, 174, 96, 0.15) !important;
  color: #27ae60 !important;
  transform: none;
}

.el-sub-menu .el-menu-item.is-active {
  background: rgba(39, 174, 96, 0.2) !important;
  color: #27ae60 !important;
  font-weight: 600;
  border-left: 2px solid #27ae60;
}

/* 子菜单项图标 */
.el-sub-menu .el-menu-item .el-icon {
  color: inherit !important;
  font-size: 16px;
  margin-right: 10px;
}

/* 移除所有复杂的伪元素和渐变效果 */
.el-menu-item::before,
.el-sub-menu .el-sub-menu__title::before,
.el-sub-menu .el-menu-item::before {
  display: none;
}

/* 折叠状态下的样式优化 */
.el-menu--collapse .el-menu-item,
.el-menu--collapse .el-sub-menu .el-sub-menu__title {
  margin: 4px 8px;
  padding: 0;
  text-align: center;
}

.el-menu--collapse .el-menu-item .el-icon,
.el-menu--collapse .el-sub-menu .el-sub-menu__title .el-icon {
  margin-right: 0;
}

/* 顶部导航栏样式 */
.header {
  background: linear-gradient(90deg, #ffffff 0%, #f8f9fa 100%);
  border-bottom: 1px solid #e9ecef;
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 24px;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.06);
}

.header-left {
  display: flex;
  align-items: center;
  gap: 16px;
}

.header-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

/* 面包屑样式 */
.el-breadcrumb {
  font-size: 14px;
  color: #6c757d;
}

/* 用户下拉菜单样式 */
.user-dropdown {
  cursor: pointer;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 16px;
  border-radius: 8px;
  transition: all 0.3s ease;
  background: rgba(108, 117, 125, 0.1);
}

.user-info:hover {
  background: rgba(108, 117, 125, 0.15);
  transform: translateY(-1px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.username {
  color: #495057;
  font-size: 14px;
  font-weight: 500;
  max-width: 120px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.arrow-down {
  color: #6c757d;
  font-size: 12px;
  transition: transform 0.3s ease;
}

.user-dropdown:hover .arrow-down {
  transform: rotate(180deg);
}

/* 下拉菜单项样式 */
:deep(.el-dropdown-menu__item) {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 12px 20px;
  font-size: 14px;
  color: #495057;
  transition: all 0.3s ease;
}

:deep(.el-dropdown-menu__item:hover) {
  background: linear-gradient(90deg, #f8f9fa, #e9ecef);
  color: #007bff;
}

:deep(.el-dropdown-menu__item .el-icon) {
  font-size: 16px;
  color: inherit;
}

/* 主内容区域样式 */
.main-content {
  background: linear-gradient(135deg, #f8f9fa 0%, #e9ecef 100%);
  padding: 24px;
  overflow-y: auto;
  min-height: calc(100vh - 60px);
}

/* 页面切换动画 */
.fade-enter-active,
.fade-leave-active {
  transition: all 0.4s cubic-bezier(0.25, 0.8, 0.25, 1);
}

.fade-enter-from {
  opacity: 0;
  transform: translateY(10px);
}

.fade-leave-to {
  opacity: 0;
  transform: translateY(-10px);
}

/* 响应式设计 */
@media (max-width: 768px) {
  .header {
    padding: 0 16px;
  }
  
  .main-content {
    padding: 16px;
  }
  
  .logo {
    padding: 16px 12px;
  }
  
  .logo h2 {
    font-size: 16px;
  }
}

/* 滚动条样式 */
.main-content::-webkit-scrollbar {
  width: 6px;
}

.main-content::-webkit-scrollbar-track {
  background: rgba(0, 0, 0, 0.1);
  border-radius: 3px;
}

.main-content::-webkit-scrollbar-thumb {
  background: linear-gradient(180deg, #bdc3c7, #95a5a6);
  border-radius: 3px;
}

.main-content::-webkit-scrollbar-thumb:hover {
  background: linear-gradient(180deg, #95a5a6, #7f8c8d);
}
</style> 