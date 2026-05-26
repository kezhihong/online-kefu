<template>
  <div class="role-management">
    <!-- Filter -->
    <el-card class="filter-card">
      <el-form :model="filters" inline>
        <el-form-item label="关键词">
          <el-input v-model="filters.keyword" placeholder="角色名称/编码" clearable style="width: 200px;" @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="filters.status" clearable filterable placeholder="全部" style="width: 120px;">
            <el-option label="启用" :value="1" />
            <el-option label="禁用" :value="0" />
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
          <span>角色列表</span>
          <el-button type="primary" @click="handleCreate">新建角色</el-button>
        </div>
      </template>
      <el-table :data="list" v-loading="loading" border stripe>
        <el-table-column prop="name" label="角色名称" min-width="120" />
        <el-table-column prop="code" label="角色编码" min-width="120" />
        <el-table-column prop="description" label="描述" min-width="180" show-overflow-tooltip>
          <template #default="{ row }">
            {{ row.description || '-' }}
          </template>
        </el-table-column>
        <el-table-column label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">
              {{ row.status === 1 ? '启用' : '禁用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column label="创建时间" width="170">
          <template #default="{ row }">
            {{ formatTime(row.created_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="280" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link @click="handleEdit(row)">编辑</el-button>
            <el-button type="primary" link @click="handleAssignPerms(row)">分配权限</el-button>
            <el-button type="danger" link @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- Empty state -->
      <div v-if="!loading && list.length === 0" class="empty-state">
        <el-empty description="暂无角色数据" />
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
      width="500px"
      :close-on-click-modal="false"
      @closed="handleDialogClosed"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="80px">
        <el-form-item label="角色名称" prop="name">
          <el-input v-model="form.name" placeholder="请输入角色名称" maxlength="50" show-word-limit />
        </el-form-item>
        <el-form-item label="角色编码" prop="code">
          <el-input v-model="form.code" placeholder="请输入角色编码" maxlength="50" show-word-limit />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="form.description" type="textarea" :rows="3" placeholder="请输入描述" maxlength="200" show-word-limit />
        </el-form-item>
        <el-form-item label="状态">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" active-text="启用" inactive-text="禁用" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>

    <!-- Assign Permissions Dialog -->
    <el-dialog
      v-model="permDialogVisible"
      title="分配权限"
      fullscreen
      :close-on-click-modal="false"
      @opened="handlePermDialogOpened"
    >
      <div v-loading="loadingPermTree" style="min-height: 200px;">
        <el-tree
          v-if="permTree.length > 0"
          ref="permTreeRef"
          :data="permTree"
          show-checkbox
          node-key="id"
          default-expand-all
          :props="{ label: 'name', children: 'children' }"
          style="max-width: 500px;"
        />
        <el-empty v-if="!loadingPermTree && permTree.length === 0" description="暂无权限数据" />
      </div>
      <template #footer>
        <el-button @click="permDialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="savingPerms" @click="handleSavePerms">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, nextTick } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'

// --------------- Filters ---------------
const filters = reactive({
  keyword: '',
  status: undefined
})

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
  name: '',
  code: '',
  description: '',
  status: 1
})

const rules = {
  name: [{ required: true, message: '请输入角色名称', trigger: 'blur' }],
  code: [{ required: true, message: '请输入角色编码', trigger: 'blur' }]
}

const dialogTitle = computed(() => isEdit.value ? '编辑角色' : '新建角色')

// --------------- Permissions Dialog ---------------
const permDialogVisible = ref(false)
const savingPerms = ref(false)
const loadingPermTree = ref(false)
const permTree = ref([])
const permTreeRef = ref(null)
const currentRoleId = ref(null)
const currentRoleName = ref('')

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

function resetPagination() {
  pagination.page = 1
  pagination.pageSize = 10
  pagination.total = 0
}

// --------------- Fetch List ---------------
async function fetchList() {
  loading.value = true
  try {
    const params = {
      page: pagination.page,
      page_size: pagination.pageSize
    }
    if (filters.keyword) params.keyword = filters.keyword
    if (filters.status !== undefined && filters.status !== '') params.status = filters.status

    const res = await api.get('/role/list', { params })
    if (res.code === 0) {
      list.value = res.data.list || []
      pagination.total = res.data.total || 0
    } else {
      ElMessage.error(res.msg || '获取角色列表失败')
    }
  } catch (e) {
    ElMessage.error('获取角色列表失败')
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
  resetPagination()
  fetchList()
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
    name: row.name || '',
    code: row.code || '',
    description: row.description || '',
    status: row.status
  })
  dialogVisible.value = true
}

function resetForm() {
  form.name = ''
  form.code = ''
  form.description = ''
  form.status = 1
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
      const res = await api.put(`/role/${editId.value}`, { ...form, id: editId.value })
      if (res.code === 0) {
        ElMessage.success('修改成功')
        dialogVisible.value = false
        fetchList()
      } else {
        ElMessage.error(res.msg || '修改失败')
      }
    } else {
      const res = await api.post('/role/create', { ...form })
      if (res.code === 0) {
        ElMessage.success('创建成功')
        dialogVisible.value = false
        fetchList()
      } else {
        ElMessage.error(res.msg || '创建失败')
      }
    }
  } catch (e) {
    ElMessage.error('操作失败')
  } finally {
    submitting.value = false
  }
}

// --------------- Delete ---------------
async function handleDelete(row) {
  try {
    await ElMessageBox.confirm(
      `确认删除角色「${row.name}」吗？删除后不可恢复。`,
      '删除确认',
      { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
    )
  } catch {
    return
  }

  try {
    const res = await api.delete(`/role/${row.id}`)
    if (res.code === 0) {
      ElMessage.success('删除成功')
      if (list.value.length === 1 && pagination.page > 1) {
        pagination.page--
      }
      fetchList()
    } else {
      ElMessage.error(res.msg || '删除失败')
    }
  } catch (e) {
    ElMessage.error('删除失败')
  }
}

// --------------- Assign Permissions ---------------
function handleAssignPerms(row) {
  currentRoleId.value = row.id
  currentRoleName.value = row.name
  permDialogVisible.value = true
}

async function handlePermDialogOpened() {
  loadingPermTree.value = true
  try {
    // Fetch tree first, wait for it to render
    const treeRes = await api.get('/permission/tree')
    if (treeRes.code === 0) {
      permTree.value = treeRes.data || []
    } else {
      ElMessage.error(treeRes.msg || '获取权限树失败')
      return
    }

    // Wait for tree DOM to render before setting checked keys
    await nextTick()

    // Then fetch and apply existing permissions
    const roleRes = await api.get(`/role/${currentRoleId.value}`)
    if (roleRes.code === 0 && roleRes.data?.permission_ids?.length > 0) {
      permTreeRef.value?.setCheckedKeys(roleRes.data.permission_ids)
    }
  } catch (e) {
    ElMessage.error('获取权限树失败')
  } finally {
    loadingPermTree.value = false
  }
}

async function handleSavePerms() {
  const checkedKeys = permTreeRef.value?.getCheckedKeys() || []
  const halfCheckedKeys = permTreeRef.value?.getHalfCheckedKeys() || []
  const allKeys = [...checkedKeys, ...halfCheckedKeys]

  if (allKeys.length === 0) {
    try {
      await ElMessageBox.confirm(
        '未选中任何权限，确认清空该角色的所有权限吗？',
        '提示',
        { confirmButtonText: '确认清空', cancelButtonText: '取消', type: 'warning' }
      )
    } catch {
      return
    }
  }

  savingPerms.value = true
  try {
    const res = await api.put(`/role/${currentRoleId.value}/permissions`, {
      role_id: currentRoleId.value,
      permission_ids: allKeys
    })
    if (res.code === 0) {
      ElMessage.success('权限分配成功')
      permDialogVisible.value = false
    } else {
      ElMessage.error(res.msg || '权限分配失败')
    }
  } catch (e) {
    ElMessage.error('权限分配失败')
  } finally {
    savingPerms.value = false
  }
}

// --------------- Init ---------------
onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.role-management {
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
