<template>
  <div class="admin-management">
    <!-- Filter -->
    <el-card class="filter-card">
      <el-form :model="filters" inline>
        <el-form-item label="关键词">
          <el-input v-model="filters.keyword" placeholder="账号/姓名" clearable style="width: 200px;" @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="filters.status" clearable filterable placeholder="全部" style="width: 120px;">
            <el-option label="启用" :value="1" />
            <el-option label="禁用" :value="0" />
          </el-select>
        </el-form-item>
        <el-form-item label="角色">
          <el-select v-model="filters.role_id" clearable filterable placeholder="全部" style="width: 160px;">
            <el-option v-for="r in roleOptions" :key="r.id" :label="r.name" :value="r.id" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- Table -->
    <el-card>
      <template #header>
        <div class="card-header">
          <span>管理员列表</span>
          <el-button type="primary" @click="handleCreate">新建管理员</el-button>
        </div>
      </template>
      <el-table :data="list" v-loading="loading" border stripe>
        <el-table-column prop="account" label="账号" min-width="110" />
        <el-table-column prop="name" label="姓名" min-width="100" />
        <el-table-column prop="phone" label="手机号" min-width="120">
          <template #default="{ row }">
            {{ row.phone || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="email" label="邮箱" min-width="160" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.email || '-' }}
          </template>
        </el-table-column>
        <el-table-column prop="staff_id" label="坐席ID" min-width="100">
          <template #default="{ row }">
            {{ row.staff_id || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="状态" width="70" align="center">
          <template #default="{ row }">
            <el-switch
              :model-value="row.status === 1"
              @change="(val) => handleStatusChange(row, val)"
            />
          </template>
        </el-table-column>
        <el-table-column label="坐席" width="70" align="center">
          <template #default="{ row }">
            <el-switch
              :model-value="row.is_agent === 1"
              @change="(val) => handleEnableAgent(row, val)"
            />
          </template>
        </el-table-column>
        <el-table-column label="角色" min-width="150">
          <template #default="{ row }">
            <template v-if="row.roles && row.roles.length">
              <el-tag v-for="role in row.roles" :key="role.id" size="small" style="margin-right: 4px; margin-bottom: 2px;">
                {{ role.name }}
              </el-tag>
            </template>
            <span v-else style="color: #c0c4cc;">-</span>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="170">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="340" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleEdit(row)">编辑</el-button>
            <el-button type="primary" link @click="handleAssignRoles(row)">分配角色</el-button>
            <el-button type="danger" link @click="handleForceLogout(row)">强制下线</el-button>
            <el-button type="danger" link @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- Empty state -->
      <div v-if="!loading && list.length === 0" class="empty-state">
        <el-empty description="暂无管理员数据" />
      </div>

      <!-- Pagination -->
      <div v-if="pagination.total > 0" class="pagination-wrap">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.pageSize"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          @size-change="handleSearch"
          @current-change="handleSearch"
        />
      </div>
    </el-card>

    <!-- Create/Edit Dialog -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="550px"
      :close-on-click-modal="false"
      @closed="handleDialogClosed"
    >
      <el-form ref="formRef" :model="form" :rules="formRules" label-width="80px">
        <el-form-item v-if="!isEdit" label="账号" prop="account">
          <el-input v-model="form.account" placeholder="请输入登录账号" maxlength="50" show-word-limit />
        </el-form-item>
        <el-form-item label="密码" prop="password">
          <el-input
            v-model="form.password"
            type="password"
            show-password
            :placeholder="isEdit ? '留空则不修改密码' : '请输入密码'"
            maxlength="32"
          />
        </el-form-item>
        <el-form-item label="姓名" prop="name">
          <el-input v-model="form.name" placeholder="请输入姓名" maxlength="50" show-word-limit />
        </el-form-item>
        <el-form-item label="头像" prop="avatar">
          <el-input v-model="form.avatar" placeholder="请输入头像URL" maxlength="200" />
        </el-form-item>
        <el-form-item label="手机号" prop="phone">
          <el-input v-model="form.phone" placeholder="请输入手机号" maxlength="20" />
        </el-form-item>
        <el-form-item label="邮箱" prop="email">
          <el-input v-model="form.email" placeholder="请输入邮箱" maxlength="100" />
        </el-form-item>
        <el-form-item v-if="!isEdit" label="角色" prop="role_ids">
          <el-select v-model="form.role_ids" multiple filterable placeholder="请选择角色" style="width: 100%;">
            <el-option v-for="r in roleOptions" :key="r.id" :label="r.name" :value="r.id" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="!isEdit" label="状态">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" active-text="启用" inactive-text="禁用" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- Assign Roles Dialog -->
    <el-dialog
      v-model="roleDialogVisible"
      title="分配角色"
      width="450px"
      :close-on-click-modal="false"
      @opened="handleRoleDialogOpened"
    >
      <el-form ref="roleFormRef" :model="roleForm" label-width="80px">
        <el-form-item label="角色" prop="role_ids">
          <el-select v-model="roleForm.role_ids" multiple filterable placeholder="请选择角色" style="width: 100%;">
            <el-option v-for="r in roleOptions" :key="r.id" :label="r.name" :value="r.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="roleDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="savingRoles" @click="handleSaveRoles">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'

// --------------- Filters ---------------
const filters = reactive({
  keyword: '',
  status: undefined,
  role_id: undefined
})

// --------------- Role options (shared) ---------------
const roleOptions = ref([])

// --------------- List & Pagination ---------------
const list = ref([])
const loading = ref(false)
const pagination = reactive({
  page: 1,
  pageSize: 10,
  total: 0
})

// --------------- Create/Edit Dialog ---------------
const dialogVisible = ref(false)
const isEdit = ref(false)
const editId = ref(null)
const submitting = ref(false)
const formRef = ref(null)

const form = reactive({
  account: '',
  password: '',
  name: '',
  avatar: '',
  phone: '',
  email: '',
  role_ids: [],
  status: 1
})

const createRules = {
  account: [{ required: true, message: '请输入登录账号', trigger: 'blur' }],
  password: [{ required: true, min: 6, message: '密码至少为6位', trigger: 'blur' }],
  name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  role_ids: [{ required: true, message: '请选择角色', trigger: 'change' }]
}

const editRules = {
  name: [{ required: true, message: '请输入姓名', trigger: 'blur' }]
}

const formRules = computed(() => isEdit.value ? editRules : createRules)

const dialogTitle = computed(() => isEdit.value ? '编辑管理员' : '新建管理员')

// --------------- Assign Roles Dialog ---------------
const roleDialogVisible = ref(false)
const assigningUserId = ref(null)
const savingRoles = ref(false)
const roleFormRef = ref(null)
const roleForm = reactive({
  role_ids: []
})

// --------------- Helpers ---------------
function formatTime(timestamp) {
  if (!timestamp) return '-'
  const d = new Date(timestamp * 1000)
  const Y = d.getFullYear()
  const M = String(d.getMonth() + 1).padStart(2, '0')
  const D = String(d.getDate()).padStart(2, '0')
  const h = String(d.getHours()).padStart(2, '0')
  const m = String(d.getMinutes()).padStart(2, '0')
  const s = String(d.getSeconds()).padStart(2, '0')
  return `${Y}-${M}-${D} ${h}:${m}:${s}`
}

function findRowById(id) {
  return list.value.find(item => item.id === id)
}

// --------------- Fetch Data ---------------
async function fetchRoles() {
  try {
    const res = await api.get('/role/list', { params: { page: 1, page_size: 999 } })
    if (res.code === 0) {
      roleOptions.value = res.data.list || []
    }
  } catch {
    // silently fail; role dropdowns will just be empty
  }
}

async function fetchList() {
  loading.value = true
  try {
    const params = {
      page: pagination.page,
      page_size: pagination.pageSize
    }
    if (filters.keyword) params.keyword = filters.keyword
    if (filters.status !== undefined && filters.status !== '') params.status = filters.status
    if (filters.role_id !== undefined && filters.role_id !== '') params.role_id = filters.role_id

    const res = await api.get('/user/list', { params })
    if (res.code === 0) {
      list.value = res.data.list || []
      pagination.total = res.data.total || 0
    } else {
      ElMessage.error(res.msg || '获取管理员列表失败')
    }
  } catch {
    ElMessage.error('获取管理员列表失败')
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  pagination.page = 1
  fetchList()
}

function handleReset() {
  filters.keyword = ''
  filters.status = undefined
  filters.role_id = undefined
  pagination.page = 1
  fetchList()
}

// --------------- Status Toggle ---------------
async function handleStatusChange(row, val) {
  const newStatus = val ? 1 : 0
  try {
    const res = await api.put(`/user/${row.id}/status`, {
      id: row.id,
      status: newStatus
    })
    if (res.code === 0) {
      row.status = newStatus
      ElMessage.success(newStatus === 1 ? '已启用' : '已禁用')
    } else {
      ElMessage.error(res.msg || '操作失败')
    }
  } catch {
    ElMessage.error('操作失败')
  }
}

// --------------- Enable Agent ---------------
async function handleEnableAgent(row, val) {
  const enabled = val ? 1 : 0
  try {
    await ElMessageBox.confirm(
      enabled === 1
        ? `确认启用管理员「${row.name}」的坐席功能？`
        : `确认禁用管理员「${row.name}」的坐席功能？`,
      '提示',
      { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
    )
  } catch {
    return
  }

  try {
    const res = await api.put(`/user/${row.id}/enable-agent`, {
      admin_id: row.id,
      enabled
    })
    if (res.code === 0) {
      ElMessage.success(enabled === 1 ? '坐席功能已启用' : '坐席功能已禁用')
      fetchList()
    } else {
      ElMessage.error(res.msg || '操作失败')
    }
  } catch {
    ElMessage.error('操作失败')
  }
}

// --------------- Create / Edit ---------------
function handleCreate() {
  isEdit.value = false
  editId.value = null
  resetForm()
  dialogVisible.value = true
}

function handleEdit(row) {
  isEdit.value = true
  editId.value = row.id
  Object.assign(form, {
    account: row.account || '',
    password: '',
    name: row.name || '',
    avatar: row.avatar || '',
    phone: row.phone || '',
    email: row.email || '',
    role_ids: row.roles ? row.roles.map(r => r.id) : [],
    status: row.status
  })
  formRef.value?.clearValidate()
  dialogVisible.value = true
}

function resetForm() {
  Object.assign(form, {
    account: '',
    password: '',
    name: '',
    avatar: '',
    phone: '',
    email: '',
    role_ids: [],
    status: 1
  })
  formRef.value?.clearValidate()
}

function handleDialogClosed() {
  resetForm()
}

async function handleSubmit() {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  submitting.value = true
  try {
    if (isEdit.value) {
      const body = {
        id: editId.value,
        name: form.name,
        avatar: form.avatar,
        phone: form.phone,
        email: form.email
      }
      if (form.password) {
        body.password = form.password
      }
      const res = await api.put(`/user/${editId.value}`, body)
      if (res.code === 0) {
        ElMessage.success('修改成功')
        dialogVisible.value = false
        fetchList()
      } else {
        ElMessage.error(res.msg || '修改失败')
      }
    } else {
      const res = await api.post('/user/create', { ...form })
      if (res.code === 0) {
        ElMessage.success('创建成功')
        dialogVisible.value = false
        fetchList()
      } else {
        ElMessage.error(res.msg || '创建失败')
      }
    }
  } catch {
    ElMessage.error('操作失败')
  } finally {
    submitting.value = false
  }
}

// --------------- Delete ---------------
async function handleDelete(row) {
  try {
    await ElMessageBox.confirm(
      `确认删除管理员「${row.name}（${row.account}）」吗？删除后不可恢复。`,
      '删除确认',
      { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
    )
  } catch {
    return
  }

  try {
    const res = await api.delete(`/user/${row.id}`)
    if (res.code === 0) {
      ElMessage.success('删除成功')
      if (list.value.length === 1 && pagination.page > 1) {
        pagination.page--
      }
      fetchList()
    } else {
      ElMessage.error(res.msg || '删除失败')
    }
  } catch {
    ElMessage.error('删除失败')
  }
}

// --------------- Assign Roles ---------------
function handleAssignRoles(row) {
  assigningUserId.value = row.id
  // Pre-select current roles
  roleForm.role_ids = row.roles ? row.roles.map(r => r.id) : []
  roleDialogVisible.value = true
}

function handleRoleDialogOpened() {
  roleFormRef.value?.clearValidate()
}

async function handleSaveRoles() {
  if (!roleForm.role_ids || roleForm.role_ids.length === 0) {
    try {
      await ElMessageBox.confirm(
        '未选择任何角色，确认清空该管理员的所有角色吗？',
        '提示',
        { confirmButtonText: '确认清空', cancelButtonText: '取消', type: 'warning' }
      )
    } catch {
      return
    }
  }

  savingRoles.value = true
  try {
    const res = await api.put(`/user/${assigningUserId.value}/roles`, {
      admin_id: assigningUserId.value,
      role_ids: roleForm.role_ids
    })
    if (res.code === 0) {
      ElMessage.success('角色分配成功')
      roleDialogVisible.value = false

      // Update local row roles without refetching
      const row = findRowById(assigningUserId.value)
      if (row) {
        const selected = roleOptions.value.filter(r => roleForm.role_ids.includes(r.id))
        row.roles = selected.map(r => ({ id: r.id, name: r.name, code: r.code }))
      }
    } else {
      ElMessage.error(res.msg || '角色分配失败')
    }
  } catch {
    ElMessage.error('角色分配失败')
  } finally {
    savingRoles.value = false
  }
}

// --------------- Force Logout ---------------
async function handleForceLogout(row) {
  try {
    await ElMessageBox.confirm(
      `确认强制下线管理员「${row.name}（${row.account}）」？此操作将使该管理员退出登录。`,
      '强制下线确认',
      { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
    )
  } catch {
    return
  }

  try {
    const res = await api.put(`/user/${row.id}/force-logout`, {
      admin_id: row.id
    })
    if (res.code === 0) {
      ElMessage.success('已强制下线')
    } else {
      ElMessage.error(res.msg || '操作失败')
    }
  } catch {
    ElMessage.error('操作失败')
  }
}

// --------------- Init ---------------
onMounted(async () => {
  await Promise.all([fetchList(), fetchRoles()])
})
</script>

<style scoped>
.admin-management {
  min-height: 400px;
}

.filter-card {
  margin-bottom: 16px;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.pagination-wrap {
  display: flex;
  justify-content: flex-end;
  margin-top: 16px;
}

.empty-state {
  padding: 40px 0;
}
</style>
