import { defineStore } from 'pinia'
import { ref } from 'vue'

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('token') || '')
  const adminId = ref(parseInt(localStorage.getItem('admin_id') || '0'))
  const account = ref(localStorage.getItem('account') || '')
  const name = ref(localStorage.getItem('name') || '')
  const avatar = ref(localStorage.getItem('avatar') || '')
  const permissions = ref(JSON.parse(localStorage.getItem('permissions') || '[]'))

  function setAuth(data) {
    token.value = data.token
    adminId.value = data.admin_id
    account.value = data.account
    name.value = data.name
    avatar.value = data.avatar
    permissions.value = data.permissions || []
    localStorage.setItem('token', data.token)
    localStorage.setItem('admin_id', String(data.admin_id))
    localStorage.setItem('account', data.account)
    localStorage.setItem('name', data.name)
    localStorage.setItem('avatar', data.avatar || '')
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
    permissions.value = []
    localStorage.removeItem('token')
    localStorage.removeItem('admin_id')
    localStorage.removeItem('account')
    localStorage.removeItem('name')
    localStorage.removeItem('avatar')
    localStorage.removeItem('permissions')
  }

  return { token, adminId, account, name, avatar, permissions, setAuth, hasPermission, clearAuth }
})
