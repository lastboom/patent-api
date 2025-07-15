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
        <router-view v-slot="{ Component }" :key="componentKey">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </div>
    </div>

    <!-- macOS风格的Dock - 悬浮状态 -->
    <div v-if="currentView" class="dock-container">
      <!-- 圆形气泡模式 -->
      <div v-if="isDockCollapsed" 
           class="dock-bubble"
           :class="{ 'bubble-left': dockEdgePosition === 'left', 'bubble-right': dockEdgePosition === 'right' }"
           :style="{ 
             position: 'fixed',
             left: dockPosition.x + 'px',
             top: dockPosition.y + 'px',
             display: (isDockVisible && !isTemporaryHidden) ? 'flex' : 'none'
           }"
           @click="handleBubbleClick"
           @dblclick="handleBubbleDoubleClick"
           @mouseenter="isDockVisible = true; stopAutoHideTimer()"
           @mouseleave="isDockVisible = true"
           @contextmenu="handleBubbleRightClick">
        <el-icon><Menu /></el-icon>
        
        <!-- 右键菜单提示 -->
        <div v-if="showBubbleTooltip" class="bubble-tooltip">
          双击隐藏 | 右键菜单
        </div>
      </div>
      
      <!-- 完整dock模式 -->
      <div v-else
           class="dock" 
           :class="{ 'dock-hidden': !isDockVisible, 'dragging': isDragging, 'hovering': isHoveringDock }" 
           :style="{ 
             position: 'fixed',
             left: dockPosition.x + 'px', 
             top: dockPosition.y + 'px',
             transform: 'none',
             display: (isDockVisible && !isTemporaryHidden) ? 'flex' : 'none'
           }"
           @mousedown="handleDockMouseDown"
           @mouseenter="handleDockMouseEnter"
           @mouseleave="handleDockMouseLeave"
           @dblclick="handleDockDoubleClick"
           @contextmenu="handleDockRightClick">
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
          <el-icon><TrendCharts /></el-icon>
          <div class="dock-tooltip">统计信息</div>
        </div>
        <div class="dock-item" @click.stop="handleDockItemClick($event, '/expired')" :class="{ active: route.path === '/expired' }">
          <el-icon><Warning /></el-icon>
          <div class="dock-tooltip">即将到期</div>
        </div>
      </div>
    </div>

    <!-- Dock感应区域 - 只监测Dock大小的区域 -->
    <div class="dock-trigger-zone" v-if="currentView && !isDockCollapsed" @mouseenter="debouncedShowDock" @mouseleave="debouncedHideDock"></div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { healthApi, authApi } from '@/services/api'
import { 
  Document, UserFilled, User, Lock, SwitchButton, Refresh, Connection,
  Odometer, Bell, Upload, Warning, Setting,
  FullScreen, Minus, Close, ArrowLeft, ArrowRight, ArrowUp, ArrowDown,
  Search, Plus, Edit, Delete, View, Download, Monitor, Folder,
  List, Money, Grid, Calendar, TrendCharts, Menu
} from '@element-plus/icons-vue'

const route = useRoute()
const router = useRouter()
// 响应式数据
const isMenuVisible = ref(true)
const isDockVisible = ref(true)
const currentTime = ref('')
const currentUser = ref(null)
const isDragging = ref(false)
const isHoveringDock = ref(false)
const dockPosition = ref({ x: 0, y: 0 })
const componentKey = ref(0) // 用于强制组件重新渲染
const isDockCollapsed = ref(false) // dock是否收缩为圆形气泡
const dockEdgePosition = ref('bottom') // dock靠近的边缘位置: 'left', 'right', 'bottom'
const hasPageFocus = ref(true) // 页面是否有焦点
const showBubbleTooltip = ref(false) // 是否显示气泡提示
const isTemporaryHidden = ref(false) // 是否临时隐藏dock
const autoHideTimer = ref(null) // 自动隐藏定时器

// 防抖函数
const debounce = (func, wait) => {
  let timeout
  return function executedFunction(...args) {
    const later = () => {
      clearTimeout(timeout)
      func(...args)
    }
    clearTimeout(timeout)
    timeout = setTimeout(later, wait)
  }
}

// 计算属性
const currentView = computed(() => {
  return route.path !== '/' && route.path !== ''
})

// 监听路由变化
watch(() => route.path, (newPath, oldPath) => {
  // 如果是从列表页跳转到详情页，强制重新渲染
  if (oldPath && newPath && oldPath !== newPath) {
    componentKey.value += 1
  }
}, { immediate: true })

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

// 初始化Dock位置
const initializeDockPosition = () => {
  const windowWidth = window.innerWidth
  const windowHeight = window.innerHeight
  dockPosition.value = {
    x: (windowWidth - 700) / 2,
    y: windowHeight - 100
  }
}

// 加载用户信息
const loadUserInfo = async () => {
  try {
    // 这里应该调用实际的API获取用户信息
    currentUser.value = {
      real_name: '系统用户',
      username: 'admin'
    }
  } catch (error) {
    console.error('加载用户信息失败:', error)
  }
}

// 初始化Dock位置
onMounted(() => {
  // 初始化时间显示
  updateTime()
  setInterval(updateTime, 1000)
  
  // 加载用户信息
  loadUserInfo()
  
  // 初始化dock位置
  initializeDockPosition()
  
  // 添加页面焦点事件监听器
  window.addEventListener('focus', handlePageFocus)
  window.addEventListener('blur', handlePageBlur)
  
  // 添加窗口大小变化监听器
  window.addEventListener('resize', checkDockEdgePosition)
  
  // 添加全局鼠标移动监听器，检测底部区域
  document.addEventListener('mousemove', handleGlobalMouseMove)
})

onUnmounted(() => {
  // 清理事件监听器
  window.removeEventListener('focus', handlePageFocus)
  window.removeEventListener('blur', handlePageBlur)
  window.removeEventListener('resize', checkDockEdgePosition)
  document.removeEventListener('mousemove', handleGlobalMouseMove)
  
  // 清理自动隐藏定时器
  stopAutoHideTimer()
})

// 全局鼠标移动处理函数
let mouseMoveCooldown = false
const handleGlobalMouseMove = (e) => {
  // 只在临时隐藏状态下监听底部区域
  if (!isTemporaryHidden.value) return
  
  // 节流处理，避免过于频繁的事件处理
  if (mouseMoveCooldown) return
  mouseMoveCooldown = true
  setTimeout(() => {
    mouseMoveCooldown = false
  }, 100)
  
  const windowHeight = window.innerHeight
  const bottomThreshold = 50 // 底部50px区域
  
  // 检查鼠标是否在底部区域
  if (e.clientY >= windowHeight - bottomThreshold) {
    console.log('鼠标移动到底部区域，重新显示dock')
    
    // 使用与气泡点击相同的方式恢复dock
    isDockCollapsed.value = false
    dockEdgePosition.value = 'bottom'
    isTemporaryHidden.value = false
    
    // 将dock移动到屏幕中央底部
    const windowWidth = window.innerWidth
    dockPosition.value = {
      x: (windowWidth - 400) / 2,
      y: windowHeight - 100
    }
    
    // 直接显示dock，不使用重新显示动画
    isDockVisible.value = true
    isHoveringDock.value = true
  }
}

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
  // 防抖：如果已经在显示状态，不重复处理
  if (isDockVisible.value && !isTemporaryHidden.value && !isDockCollapsed.value) {
    return
  }
  
  console.log('🔍 showDock 触发:', { 
    isTemporaryHidden: isTemporaryHidden.value, 
    isDockCollapsed: isDockCollapsed.value,
    isDockVisible: isDockVisible.value 
  })
  
  // 停止任何正在进行的隐藏定时器
  stopAutoHideTimer()
  
  if (isTemporaryHidden.value) {
    // 使用与气泡点击相同的方式恢复dock
    isDockCollapsed.value = false
    dockEdgePosition.value = 'bottom'
    isTemporaryHidden.value = false
    
    // 将dock移动到屏幕中央底部
    const windowWidth = window.innerWidth
    const windowHeight = window.innerHeight
    dockPosition.value = {
      x: (windowWidth - 400) / 2,
      y: windowHeight - 100
    }
    
    // 直接显示dock，不使用重新显示动画
    isDockVisible.value = true
    isHoveringDock.value = true
  } else {
    isDockVisible.value = true
    isHoveringDock.value = true
  }
}

const hideDock = () => {
  console.log('🔍 hideDock 触发:', { 
    isTemporaryHidden: isTemporaryHidden.value, 
    isDockCollapsed: isDockCollapsed.value,
    isHoveringDock: isHoveringDock.value 
  })
  
  // 如果是临时隐藏状态，不要自动隐藏
  if (isTemporaryHidden.value) return
  
  // 如果dock已经收缩为气泡，不要隐藏气泡
  if (isDockCollapsed.value) return
  
  // 如果鼠标仍在 Dock 上，不要隐藏
  if (isHoveringDock.value) return
  
  // 延迟隐藏，避免鼠标快速移动时闪烁
  setTimeout(() => {
    // 再次检查状态，确保不会误隐藏
    if (!isTemporaryHidden.value && !isDockCollapsed.value && !isHoveringDock.value) {
      isDockVisible.value = false
      isHoveringDock.value = false
    }
  }, 200) // 增加延迟时间到200ms
}

// 优化的 Dock 鼠标事件处理
const handleDockMouseEnter = () => {
  console.log('🖱️ Dock 鼠标进入')
  isHoveringDock.value = true
  isDockVisible.value = true
  stopAutoHideTimer()
}

const handleDockMouseLeave = () => {
  console.log('🖱️ Dock 鼠标离开')
  isHoveringDock.value = false
  
  // 延迟启动隐藏定时器，避免快速切换
  setTimeout(() => {
    if (!isHoveringDock.value && !isTemporaryHidden.value && !isDockCollapsed.value) {
      startAutoHideTimer()
    }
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
  
  // 停止自动隐藏定时器
  stopAutoHideTimer()
  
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
    // 清理事件监听器
    document.removeEventListener('mousemove', handleMouseMove)
    document.removeEventListener('mouseup', handleMouseUp)
    
    // 如果发生了拖拽，处理拖拽结束逻辑
    if (isDragging.value) {
      // 立即检查是否靠近边缘
      checkDockEdgePosition()
      
      // 启动自动隐藏定时器
      startAutoHideTimer()
      
      // 延迟重置拖拽状态，避免影响点击事件
      setTimeout(() => {
        isDragging.value = false
        hasMoved = false
        dragDistance = 0
      }, 100)
    } else {
      // 没有拖拽，立即重置状态
      isDragging.value = false
      hasMoved = false
      dragDistance = 0
    }
  }
  
  document.addEventListener('mousemove', handleMouseMove)
  document.addEventListener('mouseup', handleMouseUp)
}

// 处理Dock图标点击
const handleDockItemClick = (event, path) => {
  // 阻止事件冒泡
  event.stopPropagation()
  
  // 如果刚刚进行了拖拽操作，不执行点击
  if (hasMoved || dragDistance > 8 || isDragging.value) {
    event.preventDefault()
    return false
  }
  
  // 添加短暂延迟，确保不是拖拽操作
  setTimeout(() => {
    if (!hasMoved && !isDragging.value) {
      navigateTo(path)
    }
  }, 50)
  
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

// 检查dock是否靠近边缘
const checkDockEdgePosition = () => {
  const windowWidth = window.innerWidth
  const windowHeight = window.innerHeight
  const edgeThreshold = 80 // 增加边缘检测阈值，让检测更容易触发
  
  // 动态获取dock的实际宽度
  const dockElement = document.querySelector('.dock')
  const actualWidth = dockElement ? dockElement.offsetWidth : 500 // 如果找不到元素，使用更大的估算值
  
  const dockRect = {
    x: dockPosition.value.x,
    y: dockPosition.value.y,
    width: actualWidth,
    height: 60  // dock的估计高度
  }
  
  console.log('=== 边缘检测调试 ===')
  console.log('窗口宽度:', windowWidth)
  console.log('dock位置:', dockRect.x, dockRect.y)
  console.log('dock实际宽度:', actualWidth)
  console.log('dock右边缘:', dockRect.x + dockRect.width)
  console.log('右边缘阈值:', windowWidth - edgeThreshold)
  console.log('距离右边缘:', windowWidth - (dockRect.x + dockRect.width))
  
  // 检查是否靠近左边缘
  if (dockRect.x < edgeThreshold) {
    console.log('触发左边缘检测')
    dockEdgePosition.value = 'left'
    isDockCollapsed.value = true
    // 确保气泡显示在左边缘
    dockPosition.value.x = 10
    dockPosition.value.y = Math.max(10, Math.min(windowHeight - 70, dockPosition.value.y))
    localStorage.setItem('dockPosition', JSON.stringify(dockPosition.value))
    
    // 确保气泡保持显示状态
    isDockVisible.value = true
    
    // 调试气泡显示状态
    console.log('气泡显示状态检查:')
    console.log('isDockCollapsed:', isDockCollapsed.value)
    console.log('isDockVisible:', isDockVisible.value)
    console.log('isTemporaryHidden:', isTemporaryHidden.value)
    console.log('应该显示气泡:', isDockCollapsed.value && isDockVisible.value && !isTemporaryHidden.value)
    
    return
  }
  
  // 检查是否靠近右边缘 - 使用距离右边缘的距离来判断
  const distanceToRightEdge = windowWidth - (dockRect.x + dockRect.width)
  if (distanceToRightEdge < edgeThreshold) {
    console.log('触发右边缘检测，距离右边缘:', distanceToRightEdge)
    dockEdgePosition.value = 'right'
    isDockCollapsed.value = true
    // 确保气泡显示在右边缘
    dockPosition.value.x = windowWidth - 70
    dockPosition.value.y = Math.max(10, Math.min(windowHeight - 70, dockPosition.value.y))
    localStorage.setItem('dockPosition', JSON.stringify(dockPosition.value))
    
    // 确保气泡保持显示状态
    isDockVisible.value = true
    
    // 调试气泡显示状态
    console.log('气泡显示状态检查:')
    console.log('isDockCollapsed:', isDockCollapsed.value)
    console.log('isDockVisible:', isDockVisible.value)
    console.log('isTemporaryHidden:', isTemporaryHidden.value)
    console.log('应该显示气泡:', isDockCollapsed.value && isDockVisible.value && !isTemporaryHidden.value)
    
    return
  }
  
  // 不靠近边缘，显示完整dock
  console.log('不靠近边缘，显示完整dock')
  dockEdgePosition.value = 'bottom'
  isDockCollapsed.value = false
}

// 处理页面焦点变化
const handlePageFocus = () => {
  hasPageFocus.value = true
  if (isDockCollapsed.value) {
    isDockVisible.value = true
  }
}

const handlePageBlur = () => {
  hasPageFocus.value = false
  // 延迟隐藏，给用户时间重新获得焦点
  setTimeout(() => {
    if (!hasPageFocus.value && !isHoveringDock.value) {
      isDockVisible.value = false
    }
  }, 2000)
}

// 点击气泡展开dock
const handleBubbleClick = () => {
  isDockCollapsed.value = false
  dockEdgePosition.value = 'bottom'
  isTemporaryHidden.value = false
  // 将dock移动到屏幕中央底部
  const windowWidth = window.innerWidth
  const windowHeight = window.innerHeight
  dockPosition.value = {
    x: (windowWidth - 400) / 2,
    y: windowHeight - 100
  }
}

// 双击气泡隐藏dock
const handleBubbleDoubleClick = () => {
  isTemporaryHidden.value = true
  isDockVisible.value = false
  ElMessage.info('Dock已隐藏，将鼠标移动到屏幕底部可重新显示')
}

// 右键气泡显示菜单
const handleBubbleRightClick = (event) => {
  event.preventDefault()
  showBubbleTooltip.value = !showBubbleTooltip.value
  
  // 3秒后自动隐藏提示
  setTimeout(() => {
    showBubbleTooltip.value = false
  }, 3000)
}

// 双击dock隐藏
const handleDockDoubleClick = () => {
  isTemporaryHidden.value = true
  isDockVisible.value = false
  ElMessage.info('Dock已隐藏，将鼠标移动到屏幕底部可重新显示')
}

// 右键dock显示菜单
const handleDockRightClick = (event) => {
  event.preventDefault()
  ElMessage.info('双击可隐藏Dock，拖动到边缘可收缩为圆形')
}

// 启动自动隐藏定时器
const startAutoHideTimer = () => {
  // 清除之前的定时器
  if (autoHideTimer.value) {
    clearTimeout(autoHideTimer.value)
  }
  
  // 设置新的定时器，3秒后检查是否需要自动隐藏
  autoHideTimer.value = setTimeout(() => {
    console.log('🔥 自动隐藏定时器触发，检查dock位置')
    console.log('当前dock状态:', {
      position: dockPosition.value,
      collapsed: isDockCollapsed.value,
      visible: isDockVisible.value,
      temporaryHidden: isTemporaryHidden.value
    })
    checkDockEdgePosition()
  }, 3000)
}

// 停止自动隐藏定时器
const stopAutoHideTimer = () => {
  if (autoHideTimer.value) {
    clearTimeout(autoHideTimer.value)
    autoHideTimer.value = null
  }
}

// 防抖的显示和隐藏函数 - 需要在 showDock 和 hideDock 函数定义之后
const debouncedShowDock = debounce(showDock, 50)
const debouncedHideDock = debounce(hideDock, 150)
</script>

<style scoped>
/* 全局字体设置 */
:global(*) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(body) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(.el-button) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(.el-table) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(.el-form-item__label) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(.el-input__inner) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(.el-select) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
  min-width: 200px !important;
}

:global(.el-select .el-input) {
  min-width: 200px !important;
}

:global(.el-select .el-input__inner) {
  min-width: 200px !important;
}

:global(.el-select-dropdown) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
  min-width: 200px !important;
}

:global(.el-select-dropdown__item) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(.el-option) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(.wide-select) {
  min-width: 250px !important;
}

:global(.wide-select .el-input) {
  min-width: 250px !important;
}

:global(.wide-select .el-input__inner) {
  min-width: 250px !important;
}

:global(.el-pagination) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(.el-message-box) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(.el-message) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(.el-card) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(input) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(select) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(textarea) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(label) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(p) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(span) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(div) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(h1, h2, h3, h4, h5, h6) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(th) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(td) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}

:global(table) {
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace !important;
}
.layout-container {
  height: 100vh;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  font-family: 'Monaco', 'Menlo', 'Consolas', 'DejaVu Sans Mono', 'Courier New', monospace;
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
  transition: all 0.4s cubic-bezier(0.25, 0.8, 0.25, 1);
  border: 1px solid rgba(255, 255, 255, 0.3);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.15);
  opacity: 0.85;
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
  bottom: 0px;  /* 改为贴底 */
  left: 50%;
  transform: translateX(-50%);
  width: 400px;
  height: 30px;  /* 减小高度，避免与 Dock 重叠 */
  z-index: 999;  /* 降低 z-index，确保在 Dock 下方 */
  pointer-events: all;
  /* 调试用：可以临时添加背景色查看位置 */
  /* background: rgba(255, 0, 0, 0.1); */
}

.dock-item {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.25s cubic-bezier(0.25, 0.8, 0.25, 1);
  background: rgba(255, 255, 255, 0.1);
  border: 1px solid rgba(255, 255, 255, 0.2);
  position: relative;
  overflow: hidden;
  user-select: none;
  pointer-events: auto;
  transform: translateY(0) scale(1);
  will-change: transform;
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
  transform: translateY(-2px) scale(1.02);
  background: rgba(255, 255, 255, 0.25);
  border: 1px solid rgba(255, 255, 255, 0.3);
  box-shadow: 0 4px 15px rgba(0, 0, 0, 0.15);
  transition: all 0.2s ease;
}

.dock-item:hover::before {
  opacity: 1;
}

.dock-item:active {
  transform: translateY(-2px) scale(1.02);
  background: rgba(255, 255, 255, 0.3);
  transition: all 0.1s ease;
}

.dock-item.active {
  background: rgba(255, 255, 255, 0.35);
  transform: translateY(-2px);
  border: 1px solid rgba(255, 255, 255, 0.4);
  box-shadow: 0 4px 15px rgba(0, 0, 0, 0.15);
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

/* 圆形气泡样式 */
.dock-bubble {
  width: 60px;
  height: 60px;
  border-radius: 50%;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  backdrop-filter: blur(20px);
  border: 2px solid rgba(255, 255, 255, 0.8);
  box-shadow: 0 8px 32px rgba(0, 0, 0, 0.3);
  display: flex;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  transition: all 0.3s cubic-bezier(0.25, 0.8, 0.25, 1);
  z-index: 10000;
  position: relative;
}

.dock-bubble:hover {
  transform: scale(1.2);
  box-shadow: 0 12px 40px rgba(0, 0, 0, 0.4);
  background: linear-gradient(135deg, #5a67d8 0%, #6b46c1 100%);
}

.dock-bubble .el-icon {
  font-size: 28px;
  color: white;
  text-shadow: 0 2px 4px rgba(0, 0, 0, 0.3);
}

.dock-bubble::before {
  content: '';
  position: absolute;
  top: 2px;
  left: 2px;
  right: 2px;
  bottom: 2px;
  border-radius: 50%;
  background: linear-gradient(135deg, rgba(255, 255, 255, 0.3) 0%, rgba(255, 255, 255, 0.1) 100%);
  pointer-events: none;
}

.bubble-left {
  animation: slideInFromLeft 0.3s ease-out;
}

.bubble-right {
  animation: slideInFromRight 0.3s ease-out;
}

@keyframes slideInFromLeft {
  from {
    transform: translateX(-100px);
    opacity: 0;
  }
  to {
    transform: translateX(0);
    opacity: 1;
  }
}

@keyframes slideInFromRight {
  from {
    transform: translateX(100px);
    opacity: 0;
  }
  to {
    transform: translateX(0);
    opacity: 1;
  }
}

/* dock容器样式 */
.dock-container {
  position: relative;
  z-index: 9999;
}

/* 气泡提示样式 */
.bubble-tooltip {
  position: absolute;
  top: -45px;
  left: 50%;
  transform: translateX(-50%);
  background: rgba(0, 0, 0, 0.8);
  color: white;
  padding: 8px 12px;
  border-radius: 6px;
  font-size: 12px;
  white-space: nowrap;
  z-index: 10001;
  animation: tooltip-fade-in 0.3s ease forwards;
}

.bubble-tooltip::after {
  content: '';
  position: absolute;
  top: 100%;
  left: 50%;
  transform: translateX(-50%);
  border: 6px solid transparent;
  border-top-color: rgba(0, 0, 0, 0.8);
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
</style> 