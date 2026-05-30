<template>
  <el-container class="layout-container">
    <el-aside :width="isCollapse ? '64px' : '220px'" class="layout-aside">
      <div class="layout-logo">
        <span v-if="!isCollapse">在线客服管理</span>
        <span v-else>客服</span>
      </div>
      <el-menu
        :default-active="activeMenu"
        background-color="var(--sidebar-bg)"
        text-color="var(--sidebar-text)"
        active-text-color="var(--sidebar-active)"
        :collapse="isCollapse"
        :collapse-transition="false"
        router
      >
        <SidebarItem v-for="item in filteredMenuTree" :key="item.id" :item="item" />
      </el-menu>
    </el-aside>

    <el-container>
      <el-header class="layout-header">
        <div class="header-left">
          <el-icon class="collapse-icon" @click="isCollapse = !isCollapse">
            <Fold v-if="!isCollapse" />
            <Expand v-else />
          </el-icon>
          <span class="header-title">{{ route.meta.title }}</span>
        </div>
        <div class="header-right">
          <el-dropdown trigger="click" @command="handleCommand">
            <span class="user-dropdown">
              <el-avatar :size="32" :src="auth.avatar" />
              <span>{{ auth.name }}</span>
              <el-icon><ArrowDown /></el-icon>
            </span>
            <template #dropdown>
              <el-dropdown-menu>
                <el-dropdown-item command="password">修改密码</el-dropdown-item>
                <el-dropdown-item command="logout">退出登录</el-dropdown-item>
              </el-dropdown-menu>
            </template>
          </el-dropdown>
        </div>
      </el-header>

      <el-main class="layout-main">
        <router-view />
      </el-main>
    </el-container>

    <!-- Agent workbench floating button -->
    <div v-if="auth.canAccessWorkbench" class="workbench-float-btn" @click="openWorkbench" title="打开坐席工作台">
      <el-icon :size="22"><Headset /></el-icon>
      <span class="float-btn-text">坐席系统</span>
    </div>

    <!-- Change password dialog -->
    <el-dialog v-model="pwdDialogVisible" title="修改密码" width="400px" :close-on-click-modal="false">
      <el-form ref="pwdFormRef" :model="pwdForm" :rules="pwdRules" label-width="80px">
        <el-form-item label="旧密码" prop="old_password">
          <el-input v-model="pwdForm.old_password" type="password" show-password />
        </el-form-item>
        <el-form-item label="新密码" prop="new_password">
          <el-input v-model="pwdForm.new_password" type="password" show-password />
        </el-form-item>
        <el-form-item label="确认密码" prop="confirm_password">
          <el-input v-model="pwdForm.confirm_password" type="password" show-password />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="pwdDialogVisible = false">取消</el-button>
        <el-button type="primary" @click="handleChangePassword">确认</el-button>
      </template>
    </el-dialog>
  </el-container>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { ElMessage } from 'element-plus'
import { Fold, Expand, ArrowDown, Headset } from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import api from '@/api'
import SidebarItem from './SidebarItem.vue'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()
const isCollapse = ref(false)
const activeMenu = computed(() => route.path)
const rawMenuTree = ref([])

function filterTree(tree) {
  const perms = auth.permissions
  if (perms.includes('*')) return tree

  return tree
    .filter(item => item.hidden !== 1 && item.status === 1)
    .reduce((acc, item) => {
      if (item.type === 1) {
        const children = filterTree(item.children || [])
        if (children.length > 0) {
          acc.push({ ...item, children })
        }
      } else if (item.type === 2 && perms.includes(item.code)) {
        acc.push(item)
      }
      return acc
    }, [])
}

const filteredMenuTree = computed(() => filterTree(rawMenuTree.value))

onMounted(async () => {
  try {
    const res = await api.get('/permission/tree')
    if (res.code === 0) {
      rawMenuTree.value = res.data || []
    }
  } catch (e) {
    // menu fetch failed, sidebar will be empty
  }
})

const pwdDialogVisible = ref(false)
const pwdFormRef = ref(null)
const pwdForm = ref({ old_password: '', new_password: '', confirm_password: '' })
const pwdRules = {
  old_password: [{ required: true, message: '请输入旧密码', trigger: 'blur' }],
  new_password: [{ required: true, min: 8, max: 32, message: '新密码 8-32 位', trigger: 'blur' }],
  confirm_password: [
    { required: true, message: '请确认新密码', trigger: 'blur' },
    { validator: (rule, value, callback) => {
      if (value !== pwdForm.value.new_password) callback(new Error('两次密码不一致'))
      else callback()
    }, trigger: 'blur' }
  ]
}

function handleCommand(cmd) {
  if (cmd === 'password') pwdDialogVisible.value = true
  else if (cmd === 'logout') {
    auth.clearAuth()
    router.push('/login')
  }
}

function openWorkbench() {
  window.open('/workbench', '_blank')
}

async function handleChangePassword() {
  const valid = await pwdFormRef.value.validate().catch(() => false)
  if (!valid) return
  const res = await api.put('/password', {
    old_password: pwdForm.value.old_password,
    new_password: pwdForm.value.new_password
  })
  if (res.code === 0) {
    ElMessage.success('密码修改成功')
    pwdDialogVisible.value = false
    auth.clearAuth()
    router.push('/login')
  } else {
    ElMessage.error(res.msg)
  }
}
</script>

<style scoped>
.layout-container {
  height: 100vh;
}

.layout-aside {
  background-color: var(--sidebar-bg);
  transition: width 0.3s;
  overflow: hidden;
}

.layout-logo {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  font-size: 18px;
  font-weight: bold;
  white-space: nowrap;
  letter-spacing: 2px;
  background: linear-gradient(180deg, rgba(255,255,255,0.06) 0%, transparent 100%);
  border-bottom: 1px solid rgba(255,255,255,0.08);
}

.layout-header {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid var(--border-light);
  background: var(--bg-white);
  padding: 0 20px;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.03);
}

.header-left {
  display: flex;
  align-items: center;
}

.collapse-icon {
  font-size: 20px;
  cursor: pointer;
  margin-right: 16px;
  color: var(--text-secondary);
  transition: color 0.2s;
}

.collapse-icon:hover {
  color: var(--color-primary);
}

.header-title {
  font-size: 16px;
  font-weight: 500;
  color: var(--text-primary);
}

.header-right {
  display: flex;
  align-items: center;
  gap: 16px;
}

.user-dropdown {
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 8px;
}

.layout-main {
  background: var(--bg-page);
  padding: 20px;
}

.workbench-float-btn {
  position: fixed;
  right: 24px;
  bottom: 80px;
  width: 56px;
  height: 56px;
  border-radius: 50%;
  background: var(--gradient-float-btn);
  color: #fff;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  cursor: pointer;
  box-shadow: var(--shadow-float);
  transition: all 0.3s;
  z-index: 1000;
}
.workbench-float-btn:hover {
  transform: scale(1.1);
  box-shadow: 0 6px 24px rgba(74, 144, 217, 0.5);
}
.workbench-float-btn .float-btn-text {
  font-size: 10px;
  margin-top: 2px;
  line-height: 1;
}
</style>
