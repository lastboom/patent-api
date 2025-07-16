import { createRouter, createWebHistory } from 'vue-router'
import Layout from '@/views/Layout.vue'
import Login from '@/views/Login.vue'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: Login,
    meta: { title: '用户登录', requiresAuth: false }
  },
  {
    path: '/',
    component: Layout,
    redirect: '/dashboard',
    meta: { requiresAuth: true },
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/Dashboard.vue'),
        meta: { title: '仪表盘', requiresAuth: true }
      },
      {
        path: 'notices',
        name: 'Notices',
        component: () => import('@/views/Notices.vue'),
        meta: { title: '通知书管理', requiresAuth: true }
      },
      {
        path: 'notices/:id',
        name: 'NoticeDetail',
        component: () => import('@/views/NoticeDetail.vue'),
        meta: { title: '通知书详情', requiresAuth: true }
      },
      {
        path: 'upload',
        name: 'Upload',
        component: () => import('@/views/Upload.vue'),
        meta: { title: '文件上传', requiresAuth: true }
      },
      {
        path: 'stats',
        name: 'Stats',
        component: () => import('@/views/Stats.vue'),
        meta: { title: '统计信息', requiresAuth: true }
      },
      {
        path: 'expired',
        name: 'Expired',
        component: () => import('@/views/Expired.vue'),
        meta: { title: '即将到期', requiresAuth: true }
      },
      {
        path: 'customers',
        name: 'Customers',
        component: () => import('@/views/Customers.vue'),
        meta: { title: '客户管理', requiresAuth: true }
      },
      {
        path: 'agents',
        name: 'Agents',
        component: () => import('@/views/Agents.vue'),
        meta: { title: '代理人管理', requiresAuth: true }
      },
      {
        path: 'fee-records',
        name: 'FeeRecords',
        component: () => import('@/views/FeeRecords.vue'),
        meta: { title: '费用记录管理', requiresAuth: true }
      },
      {
        path: 'fee-rules',
        name: 'FeeRules',
        component: () => import('@/views/FeeRules.vue'),
        meta: { title: '费用计算规则', requiresAuth: true }
      },
      {
        path: 'fee-schedules',
        name: 'FeeSchedules',
        component: () => import('@/views/FeeSchedules.vue'),
        meta: { title: '缴费计划管理', requiresAuth: true }
      },
      {
        path: 'fee-reminders',
        name: 'FeeReminders',
        component: () => import('@/views/FeeReminders.vue'),
        meta: { title: '缴费提醒管理', requiresAuth: true }
      },
      {
        path: 'unified-reminders',
        name: 'UnifiedReminders',
        component: () => import('@/views/UnifiedReminders.vue'),
        meta: { title: '统一提醒系统', requiresAuth: true }
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// 路由守卫
router.beforeEach((to, from, next) => {
  const token = localStorage.getItem('token')
  
  // 如果访问登录页面且已登录，跳转到首页
  if (to.path === '/login' && token) {
    next('/')
    return
  }
  
  // 如果需要认证的页面但未登录，跳转到登录页
  if (to.meta.requiresAuth && !token) {
    next('/login')
    return
  }
  
  next()
})

export default router 