<template>
  <el-card>
    <template #header>
      <div style="display: flex; justify-content: space-between; align-items: center;">
        <span>菜单管理</span>
        <el-button type="primary" @click="handleAdd">新增权限</el-button>
      </div>
    </template>

    <el-table
      :data="tableData"
      row-key="id"
      default-expand-all
      :tree-props="{ children: 'children', hasChildren: 'hasChildren' }"
      v-loading="loading"
      stripe
    >
      <el-table-column prop="name" label="名称" min-width="160" />
      <el-table-column prop="code" label="权限编码" min-width="160" />
      <el-table-column prop="type" label="类型" width="90" align="center">
        <template #default="{ row }">
          <el-tag :type="typeTagType(row.type)" size="small">
            {{ typeLabel(row.type) }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="path" label="路由路径" min-width="150" />
      <el-table-column prop="component" label="组件路径" min-width="150" />
      <el-table-column prop="icon" label="图标" width="80" align="center" />
      <el-table-column prop="sort" label="排序" width="70" align="center" />
      <el-table-column prop="status" label="状态" width="80" align="center">
        <template #default="{ row }">
          <el-tag :type="row.status === 1 ? 'success' : 'danger'" size="small">
            {{ row.status === 1 ? '启用' : '禁用' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="180">
        <template #default="{ row }">
          {{ formatTime(row.created_at) }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link size="small" @click="handleEdit(row)">编辑</el-button>
          <el-button type="success" link size="small" @click="handleAddChild(row)">新增子级</el-button>
          <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 新增/编辑弹窗 -->
    <el-dialog
      v-model="dialogVisible"
      :title="dialogTitle"
      width="600px"
      :close-on-click-modal="false"
      @closed="resetForm"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="100px" label-position="right">
        <el-form-item label="上级权限" prop="parent_id">
          <el-tree-select
            v-model="form.parent_id"
            :data="parentOptions"
            :props="{ label: 'name', value: 'id', children: 'children' }"
            placeholder="请选择上级权限（留空为顶级）"
            clearable
            filterable
            check-strictly
            style="width: 100%;"
          />
        </el-form-item>
        <el-form-item label="名称" prop="name">
          <el-input v-model="form.name" placeholder="请输入权限名称" />
        </el-form-item>
        <el-form-item label="权限编码" prop="code">
          <el-input v-model="form.code" placeholder="请输入权限编码" />
        </el-form-item>
        <el-form-item label="类型" prop="type">
          <el-radio-group v-model="form.type">
            <el-radio :value="1">目录</el-radio>
            <el-radio :value="2">菜单</el-radio>
            <el-radio :value="3">按钮</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="路由路径" prop="path">
          <el-input v-model="form.path" placeholder="请输入路由路径" />
        </el-form-item>
        <el-form-item label="组件路径" prop="component">
          <el-input v-model="form.component" placeholder="请输入组件路径" />
        </el-form-item>
        <el-form-item label="图标" prop="icon">
          <el-input v-model="form.icon" placeholder="请输入图标名称" />
        </el-form-item>
        <el-form-item label="排序" prop="sort">
          <el-input v-model="form.sort" placeholder="请输入排序号（数字越大越靠前）" />
        </el-form-item>
        <el-form-item label="隐藏" prop="hidden">
          <el-switch v-model="form.hidden" :active-value="1" :inactive-value="0" />
        </el-form-item>
        <el-form-item v-if="isEdit" label="状态" prop="status">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'

const loading = ref(false)
const tableData = ref([])
const dialogVisible = ref(false)
const submitLoading = ref(false)
const formRef = ref(null)
const isEdit = ref(false)
const editId = ref(null)

const form = ref({
  parent_id: null,
  name: '',
  code: '',
  type: 1,
  path: '',
  component: '',
  icon: '',
  sort: '0',
  hidden: 0,
  status: 1
})

const rules = {
  name: [{ required: true, message: '请输入权限名称', trigger: 'blur' }],
  code: [{ required: true, message: '请输入权限编码', trigger: 'blur' }],
  type: [{ required: true, message: '请选择类型', trigger: 'change' }],
  sort: [{ required: true, message: '请输入排序号', trigger: 'blur' }]
}

const dialogTitle = computed(() => isEdit.value ? '编辑权限' : '新增权限')

const parentOptions = computed(() => {
  function flattenForSelect(nodes, acc = []) {
    nodes.forEach(node => {
      acc.push({ id: node.id, name: node.name, children: node.children || [] })
      if (node.children && node.children.length) {
        flattenForSelect(node.children, acc)
      }
    })
    return acc
  }
  return [{ id: 0, name: '顶级权限', children: flattenForSelect(tableData.value) }]
})

function typeTagType(type) {
  return { 1: '', 2: 'primary', 3: 'success' }[type] || 'info'
}

function typeLabel(type) {
  return { 1: '目录', 2: '菜单', 3: '按钮' }[type] || '未知'
}

function formatTime(ts) {
  if (!ts) return '-'
  if (String(ts).length === 10) ts = Number(ts) * 1000
  return new Date(Number(ts)).toLocaleString('zh-CN')
}

function resetForm() {
  form.value = {
    parent_id: null,
    name: '',
    code: '',
    type: 1,
    path: '',
    component: '',
    icon: '',
    sort: '0',
    hidden: 0,
    status: 1
  }
  isEdit.value = false
  editId.value = null
  formRef.value?.clearValidate()
}

async function fetchData() {
  loading.value = true
  try {
    const res = await api.get('/permission/tree')
    if (res.code === 0) {
      tableData.value = res.data || []
    }
  } finally {
    loading.value = false
  }
}

function handleAdd() {
  resetForm()
  dialogVisible.value = true
}

function handleAddChild(row) {
  resetForm()
  form.value.parent_id = row.id
  dialogVisible.value = true
}

function handleEdit(row) {
  resetForm()
  isEdit.value = true
  editId.value = row.id
  form.value = {
    parent_id: row.parent_id || 0,
    name: row.name,
    code: row.code,
    type: row.type,
    path: row.path || '',
    component: row.component || '',
    icon: row.icon || '',
    sort: String(row.sort !== undefined ? row.sort : 0),
    hidden: row.hidden !== undefined ? row.hidden : 0,
    status: row.status !== undefined ? row.status : 1
  }
  dialogVisible.value = true
}

async function handleSubmit() {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  submitLoading.value = true
  try {
    const body = {
      name: form.value.name,
      code: form.value.code,
      parent_id: form.value.parent_id || 0,
      sort: Number(form.value.sort),
      type: form.value.type,
      path: form.value.path,
      component: form.value.component,
      icon: form.value.icon,
      hidden: form.value.hidden,
      status: form.value.status
    }

    let res
    if (isEdit.value) {
      body.id = editId.value
      res = await api.put(`/permission/${editId.value}`, body)
    } else {
      res = await api.post('/permission/create', body)
    }

    if (res.code === 0) {
      ElMessage.success(isEdit.value ? '编辑成功' : '新增成功')
      dialogVisible.value = false
      fetchData()
    } else {
      ElMessage.error(res.msg || '操作失败')
    }
  } finally {
    submitLoading.value = false
  }
}

function handleDelete(row) {
  ElMessageBox.confirm(
    `确定要删除权限「${row.name}」吗？若存在子级权限，将无法删除。`,
    '删除确认',
    { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
  ).then(async () => {
    const res = await api.delete(`/permission/${row.id}`, { data: { id: row.id } })
    if (res.code === 0) {
      ElMessage.success('删除成功')
      fetchData()
    } else {
      ElMessage.error(res.msg || '删除失败')
    }
  }).catch(() => {})
}

onMounted(() => {
  fetchData()
})
</script>
