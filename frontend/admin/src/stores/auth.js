import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')
  const adminId = ref(parseInt(localStorage.getItem('admin_id') || '0'))
  const account = ref(localStorage.getItem('account') || '')
  const name = ref(localStorage.getItem('name') || '')
  const avatar = ref(localStorage.getItem('avatar') || '')
  const staffId = ref(parseInt(localStorage.getItem('staff_id') || '0'))
  const isAgent = ref(parseInt(localStorage.getItem('is_agent') || '0'))
  const permissions = ref(JSON.parse(localStorage.getItem('permissions') || '[]'))

  const canAccessWorkbench = computed(() => isAgent.value === 1)

  function setAuth(data) {
    token.value = data.token
    adminId.value = data.admin_id
    account.value = data.account
    name.value = data.name
    avatar.value = data.avatar
    staffId.value = data.staff_id || 0
    isAgent.value = data.is_agent || 0
    permissions.value = data.permissions || []
    localStorage.setItem('token', data.token)
    localStorage.setItem('admin_id', String(data.admin_id))
    localStorage.setItem('account', data.account)
    localStorage.setItem('name', data.name)
    localStorage.setItem('avatar', data.avatar || '')
    localStorage.setItem('staff_id', String(data.staff_id || 0))
    localStorage.setItem('is_agent', String(data.is_agent || 0))
    localStorage.setItem('permissions', JSON.stringify(data.permissions || []))
  }

  function hasPermission(code) {
    if (permissions.value.includes('*')) return true
    return permissions.value.includes(code)
  }

  function clearAuth() {
    token.value = ''
    adminId.value = 0
    account.value = ''
    name.value = ''
    avatar.value = ''
    staffId.value = 0
    isAgent.value = 0
    permissions.value = []
    localStorage.removeItem('token')
    localStorage.removeItem('admin_id')
    localStorage.removeItem('account')
    localStorage.removeItem('name')
    localStorage.removeItem('avatar')
    localStorage.removeItem('staff_id')
    localStorage.removeItem('is_agent')
    localStorage.removeItem('permissions')
  }

  return { token, adminId, account, name, avatar, staffId, isAgent, canAccessWorkbench, permissions, setAuth, hasPermission, clearAuth }
})
