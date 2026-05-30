import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/login/index.vue'),
    meta: { title: '登录' }
  },
  // ===== 客服坐席工作台（独立布局，无管理后台侧边栏） =====
  {
    path: '/workbench',
    component: () => import('@/views/workbench/layout/index.vue'),
    redirect: '/workbench/chat',
    meta: { title: '客服坐席工作台' },
    children: [
      {
        path: 'chat',
        name: 'WorkbenchChat',
        component: () => import('@/views/workbench/chat/index.vue'),
        meta: { title: '会话工作台' }
      }
    ]
  },
  // ===== 后台管理 =====
  {
    path: '/',
    component: () => import('@/layout/index.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/dashboard/index.vue'),
        meta: { title: '工作台' }
      },
      {
        path: 'system/menu',
        name: 'SystemMenu',
        component: () => import('@/views/system/menu/index.vue'),
        meta: { title: '菜单管理' }
      },
      {
        path: 'system/role',
        name: 'SystemRole',
        component: () => import('@/views/system/role/index.vue'),
        meta: { title: '角色管理' }
      },
      {
        path: 'system/admin',
        name: 'SystemAdmin',
        component: () => import('@/views/system/admin/index.vue'),
        meta: { title: '管理员管理' }
      },
      {
        path: 'system/log',
        name: 'SystemLog',
        component: () => import('@/views/system/log/index.vue'),
        meta: { title: '操作日志' }
      },
      {
        path: 'system/config',
        name: 'SystemConfig',
        component: () => import('@/views/system/config/index.vue'),
        meta: { title: '客服配置' }
      },
      {
        path: 'agent/list',
        name: 'AgentList',
        component: () => import('@/views/agent/list/index.vue'),
        meta: { title: '坐席列表' }
      },
      {
        path: 'content/announce',
        name: 'ContentAnnounce',
        component: () => import('@/views/content/announce/index.vue'),
        meta: { title: '公告管理' }
      },
      {
        path: 'content/tag',
        name: 'ContentTag',
        component: () => import('@/views/content/tag/index.vue'),
        meta: { title: '标签管理' }
      },
      {
        path: 'content/quick-reply',
        name: 'ContentQuickReply',
        component: () => import('@/views/content/quick-reply/index.vue'),
        meta: { title: '快捷回复' }
      },
      {
        path: 'work-order/list',
        name: 'WorkOrderList',
        component: () => import('@/views/work-order/list/index.vue'),
        meta: { title: '工单列表' }
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const auth = useAuthStore()

  // 坐席工作台路由
  if (to.path.startsWith('/workbench')) {
    document.title = to.meta.title ? `${to.meta.title}` : '客服坐席工作台'
    if (!auth.token) return next('/login')
    if (!auth.canAccessWorkbench) return next('/dashboard')
    return next()
  }

  document.title = to.meta.title ? `${to.meta.title} - 后台管理` : '后台管理'
  if (to.path === '/login') {
    if (auth.token) return next('/dashboard')
    return next()
  }
  if (!auth.token) return next('/login')
  next()
})

export default router
