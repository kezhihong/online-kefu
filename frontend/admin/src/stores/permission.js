import { defineStore } from 'pinia'
import { ref } from 'vue'

export const usePermissionStore = defineStore('permission', () => {
  const permissions = ref([])
  const menuTree = ref([])

  function setPermissions(perms) {
    permissions.value = perms
  }

  function setMenuTree(tree) {
    menuTree.value = tree
  }

  function hasPermission(code) {
    if (permissions.value.includes('*')) return true
    return permissions.value.includes(code)
  }

  function clearPermissions() {
    permissions.value = []
    menuTree.value = []
  }

  return { permissions, menuTree, setPermissions, setMenuTree, hasPermission, clearPermissions }
})
