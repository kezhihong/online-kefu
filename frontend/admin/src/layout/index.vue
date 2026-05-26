<template>
  <el-container style="height: 100vh">
    <el-aside :width="isCollapse ? '64px' : '220px'" style="background-color: #304156; transition: width 0.3s; overflow: hidden;">
      <div style="height: 60px; display: flex; align-items: center; justify-content: center; color: #fff; font-size: 18px; font-weight: bold; white-space: nowrap;">
        <span v-if="!isCollapse">在线客服管理</span>
        <span v-else>客服</span>
      </div>
      <el-menu
        :default-active="activeMenu"
        background-color="#304156"
        text-color="#bfcbd9"
        active-text-color="#409eff"
        :collapse="isCollapse"
        :collapse-transition="false"
        router
      >
        <SidebarItem v-for="item in filteredMenuTree" :key="item.id" :item="item" />
      </el-menu>
    </el-aside>

    <el-container>
      <el-header style="height: 60px; display: flex; align-items: center; justify-content: space-between; border-bottom: 1px solid #e6e6e6; background: #fff; padding: 0 20px;">
        <div style="display: flex; align-items: center;">
          <el-icon style="font-size: 20px; cursor: pointer; margin-right: 16px;" @click="isCollapse = !isCollapse">
            <Fold v-if="!isCollapse" />
            <Expand v-else />
          </el-icon>
          <span style="font-size: 16px;">{{ route.meta.title }}</span>
        </div>
        <div style="display: flex; align-items: center; gap: 16px;">
          <el-dropdown trigger="click" @command="handleCommand">
            <span style="cursor: pointer; display: flex; align-items: center; gap: 8px;">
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

      <el-main style="background: #f0f2f5; padding: 20px;">
        <router-view />
      </el-main>
    </el-container>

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
import { Fold, Expand, ArrowDown } from '@element-plus/icons-vue'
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
