<template>
  <div class="layout-container">
    <!-- macOS风格的顶部菜单栏 - 悬浮状态 -->
    <div class="top-menu-bar" :class="{ 'menu-hidden': !isMenuVisible }">
      <div class="menu-bar-left">
        <div class="apple-logo">
          <el-icon><Document /></el-icon>
          <span>专利管理系统</span>
        </div>
      </div>
      <div class="menu-bar-center">
        <span class="current-time">{{ currentTime }}</span>
      </div>
      <div class="menu-bar-right">
        <el-button @click="refreshPage" :icon="Refresh" circle size="small" />
        <el-button @click="checkHealth" :icon="Connection" circle size="small" />
        
        <!-- 用户信息下拉菜单 -->
        <el-dropdown @command="handleUserCommand" class="user-dropdown">
          <span class="user-info">
            <el-avatar :size="24" :icon="UserFilled" />
            <span class="username">{{ currentUser?.real_name || currentUser?.username || '用户' }}</span>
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
    </div>

    <!-- macOS风格的桌面图标区域 -->
    <div class="desktop-container" v-if="!currentView">
      <div class="desktop-icons">
        <!-- 主要功能图标 -->
        <div class="icon-item" @click="navigateTo('/dashboard')">
          <div class="icon-wrapper dashboard">
            <el-icon><Odometer /></el-icon>
          </div>
          <span class="icon-label">仪表盘</span>
        </div>

        <div class="icon-item" @click="navigateTo('/notices')">
          <div class="icon-wrapper notices">
            <el-icon><Document /></el-icon>
          </div>
          <span class="icon-label">通知书管理</span>
        </div>

        <div class="icon-item" @click="navigateTo('/upload')">
          <div class="icon-wrapper upload">
            <el-icon><Upload /></el-icon>
          </div>
          <span class="icon-label">文件上传</span>
        </div>

        <!-- 数据管理文件夹 -->
        <div class="icon-item" @click="toggleFolder('data')">
          <div class="icon-wrapper folder" :class="{ 'folder-open': openFolders.data }">
            <el-icon><Grid /></el-icon>
          </div>
          <span class="icon-label">数据管理</span>
        </div>

        <!-- 数据管理子图标 -->
        <div v-if="openFolders.data" class="subfolder-icons">
          <div class="icon-item sub-icon" @click="navigateTo('/customers')">
            <div class="icon-wrapper customers">
              <el-icon><User /></el-icon>
            </div>
            <span class="icon-label">客户管理</span>
          </div>

          <div class="icon-item sub-icon" @click="navigateTo('/agents')">
            <div class="icon-wrapper agents">
              <el-icon><UserFilled /></el-icon>
            </div>
            <span class="icon-label">代理人管理</span>
          </div>
        </div>

        <!-- 费用管理文件夹 -->
        <div class="icon-item" @click="toggleFolder('fee')">
          <div class="icon-wrapper folder" :class="{ 'folder-open': openFolders.fee }">
            <el-icon><Money /></el-icon>
          </div>
          <span class="icon-label">费用管理</span>
        </div>

        <!-- 费用管理子图标 -->
        <div v-if="openFolders.fee" class="subfolder-icons">
          <div class="icon-item sub-icon" @click="navigateTo('/fee-records')">
            <div class="icon-wrapper fee-records">
              <el-icon><List /></el-icon>
            </div>
            <span class="icon-label">费用记录</span>
          </div>

          <div class="icon-item sub-icon" @click="navigateTo('/fee-rules')">
            <div class="icon-wrapper fee-rules">
              <el-icon><Setting /></el-icon>
            </div>
            <span class="icon-label">计算规则</span>
          </div>

          <div class="icon-item sub-icon" @click="navigateTo('/fee-schedules')">
            <div class="icon-wrapper fee-schedules">
              <el-icon><Calendar /></el-icon>
            </div>
            <span class="icon-label">缴费计划</span>
          </div>

          <div class="icon-item sub-icon" @click="navigateTo('/fee-reminders')">
            <div class="icon-wrapper fee-reminders">
              <el-icon><Bell /></el-icon>
            </div>
            <span class="icon-label">缴费提醒</span>
          </div>
        </div>

        <div class="icon-item" @click="navigateTo('/stats')">
          <div class="icon-wrapper stats">
            <el-icon><PieChart /></el-icon>
          </div>
          <span class="icon-label">统计信息</span>
        </div>

        <div class="icon-item" @click="navigateTo('/expired')">
          <div class="icon-wrapper expired">
            <el-icon><Warning /></el-icon>
          </div>
          <span class="icon-label">即将到期</span>
        </div>
      </div>
    </div>

    <!-- 应用程序窗口 - 铺满整个浏览器 -->
    <div class="app-window" v-if="currentView">
      <div class="window-content">
        <router-view v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </div>
    </div>

    <!-- macOS风格的Dock - 悬浮状态 -->
    <div class="dock" v-if="currentView" 
         :class="{ 'dock-hidden': !isDockVisible, 'dragging': isDragging, 'hovering': isHoveringDock }" 
         :style="{ 
           position: 'fixed',
           left: dockPosition.x + 'px', 
           top: dockPosition.y + 'px',
           transform: 'none'
         }"
         @mousedown="handleDockMouseDown"
         @mouseenter="isHoveringDock = true"
         @mouseleave="isHoveringDock = false">
      <div class="dock-item" @click.stop="handleDockItemClick($event, '/dashboard')" :class="{ active: route.path === '/dashboard' }">
        <el-icon><Odometer /></el-icon>
        <div class="dock-tooltip">仪表盘</div>
      </div>
      <div class="dock-separator"></div>
      <div class="dock-item" @click.stop="handleDockItemClick($event, '/notices')" :class="{ active: route.path === '/notices' }">
        <el-icon><List /></el-icon>
        <div class="dock-tooltip">通知书管理</div>
      </div>
      <div class="dock-item" @click.stop="handleDockItemClick($event, '/upload')" :class="{ active: route.path === '/upload' }">
        <el-icon><Upload /></el-icon>
        <div class="dock-tooltip">文件上传</div>
      </div>
      <div class="dock-separator"></div>
      <div class="dock-item" @click.stop="handleDockItemClick($event, '/customers')" :class="{ active: route.path === '/customers' }">
        <el-icon><User /></el-icon>
        <div class="dock-tooltip">客户管理</div>
      </div>
      <div class="dock-item" @click.stop="handleDockItemClick($event, '/agents')" :class="{ active: route.path === '/agents' }">
        <el-icon><UserFilled /></el-icon>
        <div class="dock-tooltip">代理人管理</div>
      </div>
      <div class="dock-separator"></div>
      <div class="dock-item" @click.stop="handleDockItemClick($event, '/fee-records')" :class="{ active: route.path === '/fee-records' }">
        <el-icon><Money /></el-icon>
        <div class="dock-tooltip">费用记录</div>
      </div>
      <div class="dock-item" @click.stop="handleDockItemClick($event, '/fee-schedules')" :class="{ active: route.path === '/fee-schedules' }">
        <el-icon><Calendar /></el-icon>
        <div class="dock-tooltip">缴费计划</div>
      </div>
      <div class="dock-item" @click.stop="handleDockItemClick($event, '/fee-reminders')" :class="{ active: route.path === '/fee-reminders' }">
        <el-icon><Bell /></el-icon>
        <div class="dock-tooltip">缴费提醒</div>
      </div>
      <div class="dock-separator"></div>
      <div class="dock-item" @click.stop="handleDockItemClick($event, '/stats')" :class="{ active: route.path === '/stats' }">
        <el-icon><PieChart /></el-icon>
        <div class="dock-tooltip">统计信息</div>
      </div>
      <div class="dock-item" @click.stop="handleDockItemClick($event, '/expired')" :class="{ active: route.path === '/expired' }">
        <el-icon><Warning /></el-icon>
        <div class="dock-tooltip">即将到期</div>
      </div>
      <div class="dock-separator"></div>
      <div class="dock-item" @click.stop="handleDockItemClick($event, '/security')" :class="{ active: route.path === '/security' }">
        <el-icon><Lock /></el-icon>
        <div class="dock-tooltip">安全设置</div>
      </div>
    </div>

    <!-- Dock感应区域 -->
    <div class="dock-trigger-zone" v-if="currentView" @mouseenter="showDock" @mouseleave="hideDock"></div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { healthApi, authApi } from '@/services/api'
import { 
  Document, 
  Upload, 
  Odometer, 
  User, 
  UserFilled, 
  Grid, 
  Money, 
  List, 
  Setting, 
  Calendar, 
  Bell, 
  PieChart, 
  Warning, 
  Close, 
  Refresh, 
  Connection,
  Lock,
  SwitchButton
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()

// 响应式数据
const currentTime = ref('')
const currentUser = ref(null)
const openFolders = ref({
  data: false,
  fee: false
})
const isMenuVisible = ref(false)
const isDockVisible = ref(false)
const isDragging = ref(false)
const isHoveringDock = ref(false)
const dockPosition = ref({ x: 0, y: 0 })

// 计算属性
const currentView = computed(() => {
  return route.path !== '/' && route.path !== ''
})

const currentPageTitle = computed(() => {
  const titles = {
    '/dashboard': '仪表盘',
    '/notices': '通知书管理',
    '/upload': '文件上传',
    '/customers': '客户管理',
    '/agents': '代理人管理',
    '/fee-records': '费用记录',
    '/fee-rules': '计算规则',
    '/fee-schedules': '缴费计划',
    '/fee-reminders': '缴费提醒',
    '/stats': '统计信息',
    '/expired': '即将到期'
  }
  return titles[route.path] || '专利管理系统'
})

// 菜单显示/隐藏控制
const showMenu = () => {
  isMenuVisible.value = true
}

const hideMenu = () => {
  // 延迟隐藏，避免鼠标快速移动时闪烁
  setTimeout(() => {
    isMenuVisible.value = false
  }, 100)
}

// 初始化Dock位置为居中
onMounted(() => {
  updateTime()
  setInterval(updateTime, 60000)
  
  // 从localStorage恢复Dock位置，或设置默认位置
  const savedPosition = localStorage.getItem('dockPosition')
  if (savedPosition) {
    try {
      dockPosition.value = JSON.parse(savedPosition)
    } catch (e) {
      console.warn('无法解析保存的Dock位置:', e)
      setDefaultDockPosition()
    }
  } else {
    setDefaultDockPosition()
  }
  
  // 窗口大小改变时重新计算默认位置（仅在没有保存位置时）
  window.addEventListener('resize', () => {
    if (!localStorage.getItem('dockPosition')) {
      setDefaultDockPosition()
    }
  })
})

// 设置默认Dock位置
const setDefaultDockPosition = () => {
  const dockWidth = 400 // 估算的Dock宽度
  dockPosition.value = {
    x: (window.innerWidth - dockWidth) / 2,
    y: window.innerHeight - 100 // 距离底部100px
  }
}

// Dock显示/隐藏控制
const showDock = () => {
  isDockVisible.value = true
  isHoveringDock.value = true
}

const hideDock = () => {
  // 延迟隐藏，避免鼠标快速移动时闪烁
  setTimeout(() => {
    isDockVisible.value = false
    isHoveringDock.value = false
  }, 100)
}

// Dock拖拽相关方法
let dragStartTime = 0
let dragDistance = 0
let hasMoved = false
let dragStartX = 0
let dragStartY = 0

const handleDockMouseDown = (event) => {
  // 只在Dock容器本身上允许拖拽，不在图标上
  if (event.target.closest('.dock-item')) {
    return
  }
  
  dragStartTime = Date.now()
  dragDistance = 0
  hasMoved = false
  isDragging.value = false
  dragStartX = event.clientX
  dragStartY = event.clientY
  
  const rect = event.currentTarget.getBoundingClientRect()
  const startX = event.clientX - dockPosition.value.x
  const startY = event.clientY - dockPosition.value.y
  
  const handleMouseMove = (e) => {
    const moveDistance = Math.sqrt(
      Math.pow(e.clientX - dragStartX, 2) + 
      Math.pow(e.clientY - dragStartY, 2)
    )
    dragDistance = moveDistance
    
    // 只有移动距离超过8px才开始拖拽
    if (moveDistance > 8) {
      isDragging.value = true
      hasMoved = true
    }
    
    if (!isDragging.value) return
    
    const newX = e.clientX - startX
    const newY = e.clientY - startY
    
    // 限制拖拽范围在窗口内
    const maxX = window.innerWidth - rect.width
    const maxY = window.innerHeight - rect.height
    
    const finalPosition = {
      x: Math.max(0, Math.min(maxX, newX)),
      y: Math.max(0, Math.min(maxY, newY))
    }
    
    dockPosition.value = finalPosition
    
    // 实时保存位置到localStorage
    localStorage.setItem('dockPosition', JSON.stringify(finalPosition))
  }
  
  const handleMouseUp = () => {
    // 如果发生了拖拽，保存最终位置
    if (hasMoved) {
      localStorage.setItem('dockPosition', JSON.stringify(dockPosition.value))
    }
    
    // 延迟重置拖拽状态，避免影响点击事件
    setTimeout(() => {
      isDragging.value = false
      hasMoved = false
      dragDistance = 0
    }, 100)
    
    document.removeEventListener('mousemove', handleMouseMove)
    document.removeEventListener('mouseup', handleMouseUp)
  }
  
  document.addEventListener('mousemove', handleMouseMove)
  document.addEventListener('mouseup', handleMouseUp)
}

// 处理Dock图标点击
const handleDockItemClick = (event, path) => {
  // 如果刚刚进行了拖拽操作，不执行点击
  if (hasMoved || dragDistance > 8) {
    event.preventDefault()
    event.stopPropagation()
    return false
  }
  
  // 直接导航，不使用延迟
  navigateTo(path)
  return true
}

// 更新当前时间
const updateTime = () => {
  const now = new Date()
  currentTime.value = now.toLocaleString('zh-CN', {
    weekday: 'short',
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit'
  })
}

// 导航到指定页面
const navigateTo = (path) => {
  router.push(path)
}

// 切换文件夹状态
const toggleFolder = (folder) => {
  openFolders.value[folder] = !openFolders.value[folder]
}

// 关闭应用程序
const closeApp = () => {
  // currentView.value = null // This line is removed as per the new template structure
  router.push('/')
}

// 最小化应用程序
const minimizeApp = () => {
  // 模拟最小化效果
  ElMessage.info('应用已最小化')
}

// 最大化应用程序
const maximizeApp = () => {
  // 模拟最大化效果
  ElMessage.info('应用已最大化')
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
      localStorage.setItem('user', JSON.stringify(response.data))
    }
  } catch (error) {
    console.error('获取用户信息失败:', error)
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

    try {
      await authApi.logout()
    } catch (error) {
      console.error('登出API调用失败:', error)
    }

    localStorage.removeItem('token')
    localStorage.removeItem('user')
    localStorage.removeItem('permissions')

    ElMessage.success('已退出登录')
    router.push('/login')
  } catch (error) {
    // 用户取消登出
  }
}

// 监听路由变化
const handleRouteChange = () => {
  if (route.path === '/') {
    // currentView.value = null // This line is removed as per the new template structure
  } else {
    // currentView.value = route.path // This line is removed as per the new template structure
  }
}

// 监听路由变化
router.afterEach(() => {
  handleRouteChange()
})
</script>

<style scoped>
.layout-container {
  height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  font-family: 'PingFang SC', 'Microsoft YaHei', 'Helvetica Neue', Arial, sans-serif;
  position: relative;
  overflow: hidden;
}

/* macOS风格的顶部菜单栏 */
.top-menu-bar {
  height: 28px;
  background: rgba(0, 0, 0, 0.8);
  backdrop-filter: blur(20px);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 16px;
  color: white;
  font-size: 13px;
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  z-index: 1000;
  transition: all 0.3s ease;
  opacity: 0.2;
  transform: translateY(-20px);
}

.top-menu-bar:not(.menu-hidden) {
  opacity: 1;
  transform: translateY(0);
}

.menu-bar-left {
  display: flex;
  align-items: center;
}

.apple-logo {
  display: flex;
  align-items: center;
  gap: 8px;
  font-weight: 600;
}

.menu-bar-center {
  font-weight: 500;
}

.menu-bar-right {
  display: flex;
  align-items: center;
  gap: 12px;
}

.user-dropdown {
  cursor: pointer;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 4px 8px;
  border-radius: 4px;
  transition: all 0.2s ease;
}

.user-info:hover {
  background: rgba(255, 255, 255, 0.1);
}

.username {
  color: white;
  font-size: 12px;
  font-weight: 500;
}

/* 桌面图标区域 */
.desktop-container {
  padding-top: 0;
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
}

.desktop-icons {
  display: grid;
  grid-template-columns: repeat(4, 120px);
  gap: 40px;
  padding: 40px;
  max-width: 800px;
}

.icon-item {
  display: flex;
  flex-direction: column;
  align-items: center;
  cursor: pointer;
  transition: all 0.3s ease;
  padding: 16px;
  border-radius: 12px;
}

.icon-item:hover {
  transform: translateY(-8px);
  background: rgba(255, 255, 255, 0.1);
  backdrop-filter: blur(10px);
}

.icon-wrapper {
  width: 80px;
  height: 80px;
  border-radius: 16px;
  display: flex;
  align-items: center;
  justify-content: center;
  margin-bottom: 8px;
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.15);
  transition: all 0.3s ease;
}

.icon-wrapper:hover {
  transform: scale(1.1);
  box-shadow: 0 12px 32px rgba(0, 0, 0, 0.2);
}

.icon-wrapper .el-icon {
  font-size: 36px;
  color: white;
}

.icon-label {
  color: white;
  font-size: 12px;
  font-weight: 500;
  text-align: center;
  text-shadow: 0 1px 2px rgba(0, 0, 0, 0.3);
}

/* 不同图标的颜色 */
.dashboard { background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); }
.notices { background: linear-gradient(135deg, #f093fb 0%, #f5576c 100%); }
.upload { background: linear-gradient(135deg, #4facfe 0%, #00f2fe 100%); }
.folder { background: linear-gradient(135deg, #43e97b 0%, #38f9d7 100%); }
.folder-open { background: linear-gradient(135deg, #fa709a 0%, #fee140 100%); }
.customers { background: linear-gradient(135deg, #a8edea 0%, #fed6e3 100%); }
.agents { background: linear-gradient(135deg, #ff9a9e 0%, #fecfef 100%); }
.fee-records { background: linear-gradient(135deg, #ffecd2 0%, #fcb69f 100%); }
.fee-rules { background: linear-gradient(135deg, #ff8a80 0%, #ea4c89 100%); }
.fee-schedules { background: linear-gradient(135deg, #8fd3f4 0%, #84fab0 100%); }
.fee-reminders { background: linear-gradient(135deg, #d299c2 0%, #fef9d7 100%); }
.stats { background: linear-gradient(135deg, #89f7fe 0%, #66a6ff 100%); }
.expired { background: linear-gradient(135deg, #fdbb2d 0%, #22c1c3 100%); }

/* 子文件夹图标 */
.subfolder-icons {
  grid-column: 1 / -1;
  display: flex;
  justify-content: center;
  gap: 20px;
  margin-top: -20px;
}

.sub-icon {
  transform: scale(0.8);
}

/* 应用程序窗口 - 铺满整个浏览器 */
.app-window {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: white;
  overflow: hidden;
  z-index: 1;
}

.window-header {
  height: 36px;
  background: linear-gradient(135deg, #f5f7fa 0%, #c3cfe2 100%);
  display: flex;
  align-items: center;
  padding: 0 16px;
  border-bottom: 1px solid #e0e0e0;
}

.window-controls {
  display: flex;
  gap: 8px;
}

.control-button {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  cursor: pointer;
  transition: all 0.2s ease;
}

.control-button:hover {
  transform: scale(1.2);
}

.close { background: #ff5f57; }
.minimize { background: #ffbd2e; }
.maximize { background: #28ca42; }

.window-title {
  flex: 1;
  text-align: center;
  font-weight: 600;
  color: #333;
  font-size: 14px;
}

.window-content {
  height: 100%;
  overflow-y: auto;
  background: #f8f9fa;
}

/* macOS风格的Dock */
.dock {
  position: fixed;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(20px);
  border-radius: 16px;
  padding: 8px 16px;
  display: flex;
  align-items: center;
  gap: 8px;
  z-index: 1001;
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
  border: 1px solid rgba(255, 255, 255, 0.3);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.15);
  opacity: 0.4;
  cursor: move;
  user-select: none;
}

.dock:not(.dock-hidden) {
  background: rgba(255, 255, 255, 0.98);
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.2);
  border: 1px solid rgba(255, 255, 255, 0.4);
  opacity: 0.9;
}

.dock.hovering {
  opacity: 0.9 !important;
  background: rgba(255, 255, 255, 0.98) !important;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.2) !important;
  border: 1px solid rgba(255, 255, 255, 0.4) !important;
}

.dock.dragging {
  opacity: 0.8;
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.3);
  border: 1px solid rgba(255, 255, 255, 0.5);
  cursor: grabbing;
}

/* Dock感应区域 - 只监测Dock大小的区域 */
.dock-trigger-zone {
  position: fixed;
  bottom: 15px;
  left: 50%;
  transform: translateX(-50%);
  width: 400px;
  height: 80px;
  z-index: 1000;
  pointer-events: all;
}

.dock-item {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
  background: rgba(255, 255, 255, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  position: relative;
  overflow: hidden;
  user-select: none;
  pointer-events: auto;
}

.dock-item::before {
  content: '';
  position: absolute;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.1) 0%, rgba(255, 255, 255, 0.05) 100%);
  opacity: 0;
  transition: opacity 0.3s ease;
}

.dock-item:hover {
  transform: translateY(-8px) scale(1.1);
  background: rgba(255, 255, 255, 0.25);
  border: 1px solid rgba(255, 255, 255, 0.3);
  box-shadow: 0 8px 25px rgba(0, 0, 0, 0.2);
}

.dock-item:hover::before {
  opacity: 1;
}

.dock-item:active {
  transform: translateY(-6px) scale(1.05);
  background: rgba(255, 255, 255, 0.3);
}

.dock-item.active {
  background: rgba(255, 255, 255, 0.35);
  transform: translateY(-4px);
  border: 1px solid rgba(255, 255, 255, 0.4);
  box-shadow: 0 6px 20px rgba(0, 0, 0, 0.15);
}

.dock-item .el-icon {
  font-size: 24px;
  color: #2c3e50;
  text-shadow: 0 1px 3px rgba(255, 255, 255, 0.8);
  z-index: 1;
  position: relative;
  transition: all 0.3s ease;
}

.dock-item:hover .el-icon {
  color: #1a252f;
  text-shadow: 0 1px 4px rgba(255, 255, 255, 0.9);
}

/* Dock工具提示样式 */
.dock-tooltip {
  position: absolute;
  bottom: 60px;
  left: 50%;
  transform: translateX(-50%);
  background: rgba(0, 0, 0, 0.8);
  color: white;
  padding: 6px 12px;
  border-radius: 6px;
  font-size: 12px;
  white-space: nowrap;
  opacity: 0;
  pointer-events: none;
  transition: all 0.3s ease;
  z-index: 1002;
}

.dock-item:hover .dock-tooltip {
  opacity: 1;
  transform: translateX(-50%) translateY(-5px);
}

/* 当Dock处于悬浮状态时，图标也保持高不透明度 */
.dock.hovering .dock-item .el-icon {
  opacity: 0.9;
}

.dock.hovering .dock-item {
  opacity: 0.9;
}

.dock-separator {
  width: 1px;
  height: 32px;
  background: rgba(255, 255, 255, 0.3);
  margin: 0 8px;
  transition: all 0.3s ease;
}

.dock:hover .dock-separator {
  background: rgba(255, 255, 255, 0.5);
  height: 36px;
}

/* Dock工具提示样式 */
.dock-item[title] {
  position: relative;
}

.dock-item[title]:hover::after {
  content: attr(title);
  position: absolute;
  bottom: 60px;
  left: 50%;
  transform: translateX(-50%);
  background: rgba(0, 0, 0, 0.8);
  color: white;
  padding: 6px 12px;
  border-radius: 6px;
  font-size: 12px;
  white-space: nowrap;
  opacity: 0;
  animation: tooltip-fade-in 0.3s ease forwards;
  z-index: 1002;
}

@keyframes tooltip-fade-in {
  from {
    opacity: 0;
    transform: translateX(-50%) translateY(5px);
  }
  to {
    opacity: 1;
    transform: translateX(-50%) translateY(0);
  }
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
@media (max-width: 1024px) {
  .desktop-icons {
    grid-template-columns: repeat(3, 120px);
  }
}

@media (max-width: 768px) {
  .desktop-icons {
    grid-template-columns: repeat(2, 120px);
    gap: 30px;
  }
  
  .dock {
    bottom: 10px;
    padding: 6px 12px;
  }
  
  .dock-item {
    width: 40px;
    height: 40px;
  }
}

/* 滚动条样式 */
.window-content::-webkit-scrollbar {
  width: 6px;
}

.window-content::-webkit-scrollbar-track {
  background: rgba(0, 0, 0, 0.1);
  border-radius: 3px;
}

.window-content::-webkit-scrollbar-thumb {
  background: linear-gradient(180deg, #bdc3c7, #95a5a6);
  border-radius: 3px;
}

.window-content::-webkit-scrollbar-thumb:hover {
  background: linear-gradient(180deg, #95a5a6, #7f8c8d);
}
</style> 