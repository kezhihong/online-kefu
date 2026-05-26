<template>
  <div>
    <!-- Filters -->
    <el-card shadow="never" style="margin-bottom: 16px;">
      <el-form :inline="true" :model="filters" size="default">
        <el-form-item label="类型">
          <el-select v-model="filters.type" clearable filterable placeholder="全部" style="width: 180px;" @change="handleSearch">
            <el-option label="全部" value="" />
            <el-option label="客户标签" value="1" />
            <el-option label="会话标签" value="2" />
          </el-select>
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <!-- Table -->
    <el-card shadow="never">
      <div style="margin-bottom: 16px;">
        <el-button type="primary" @click="openDialog('create')">新增标签</el-button>
      </div>
      <el-table v-loading="loading" :data="list" border stripe style="width: 100%;">
        <el-table-column prop="name" label="名称" min-width="180" show-overflow-tooltip />
        <el-table-column prop="type" label="类型" width="120">
          <template #default="{ row }">
            <el-tag :type="row.type === 1 ? '' : 'info'" size="small">{{ row.type === 1 ? '客户标签' : '会话标签' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="color" label="颜色" width="100">
          <template #default="{ row }">
            <div style="display: flex; align-items: center; gap: 6px;">
              <span :style="{ display: 'inline-block', width: '16px', height: '16px', borderRadius: '4px', backgroundColor: row.color, border: '1px solid #dcdfe6' }" />
              <span style="font-size: 12px;">{{ row.color }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="row.status === 1 ? 'success' : 'info'" size="small">{{ row.status === 1 ? '启用' : '禁用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" size="small" link @click="openDialog('edit', row)">编辑</el-button>
            <el-button type="danger" size="small" link @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>

      <div style="margin-top: 16px; display: flex; justify-content: flex-end;">
        <el-pagination
          v-model:current-page="pagination.page"
          v-model:page-size="pagination.page_size"
          :total="pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next"
          @current-change="fetchList"
          @size-change="fetchList"
        />
      </div>
    </el-card>

    <!-- Dialog -->
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="480px" :close-on-click-modal="false" @closed="formRef?.resetFields()">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="80px" label-position="top">
        <el-form-item label="名称" prop="name">
          <el-input v-model="form.name" placeholder="请输入标签名称" />
        </el-form-item>
        <el-form-item label="类型" prop="type">
          <el-radio-group v-model="form.type">
            <el-radio :value="1">客户标签</el-radio>
            <el-radio :value="2">会话标签</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="颜色" prop="color">
          <el-color-picker v-model="form.color" show-alpha />
          <span style="margin-left: 12px; font-size: 13px; color: #909399;">{{ form.color }}</span>
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-switch v-model="form.status" :active-value="1" :inactive-value="0" active-text="启用" inactive-text="禁用" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitting" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'

const loading = ref(false)
const submitting = ref(false)
const list = ref([])
const dialogVisible = ref(false)
const dialogMode = ref('create')
const formRef = ref(null)

const filters = ref({ type: '' })
const pagination = ref({ page: 1, page_size: 10, total: 0 })

const form = ref({
  id: '',
  name: '',
  type: 1,
  color: '#1890ff',
  status: 1
})

const rules = {
  name: [{ required: true, message: '请输入标签名称', trigger: 'blur' }],
  type: [{ required: true, message: '请选择标签类型', trigger: 'change' }],
  color: [{ required: true, message: '请选择颜色', trigger: 'change' }]
}

const dialogTitle = computed(() => dialogMode.value === 'create' ? '新增标签' : '编辑标签')

function formatTime(ts) {
  if (!ts) return '-'
  const d = new Date(ts * 1000)
  const pad = n => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

onMounted(() => fetchList())

async function fetchList() {
  loading.value = true
  try {
    const res = await api.get('/tag/list', { params: { ...filters.value, page: pagination.value.page, page_size: pagination.value.page_size } })
    if (res.code === 0) {
      list.value = res.data.list || []
      pagination.value.total = res.data.total || 0
    } else {
      ElMessage.error(res.msg)
    }
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  pagination.value.page = 1
  fetchList()
}

function handleReset() {
  filters.value = { type: '' }
  handleSearch()
}

function openDialog(mode, row) {
  dialogMode.value = mode
  if (mode === 'edit' && row) {
    form.value = {
      id: row.id,
      name: row.name,
      type: row.type,
      color: row.color || '#1890ff',
      status: row.status
    }
  } else {
    form.value = { id: '', name: '', type: 1, color: '#1890ff', status: 1 }
  }
  dialogVisible.value = true
}

async function handleSubmit() {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  submitting.value = true
  try {
    const payload = {
      name: form.value.name,
      type: form.value.type,
      color: form.value.color,
      status: form.value.status
    }
    if (dialogMode.value === 'create') {
      const res = await api.post('/tag/create', payload)
      if (res.code === 0) {
        ElMessage.success('创建成功')
        dialogVisible.value = false
        fetchList()
      } else { ElMessage.error(res.msg) }
    } else {
      const res = await api.put(`/tag/${form.value.id}`, payload)
      if (res.code === 0) {
        ElMessage.success('更新成功')
        dialogVisible.value = false
        fetchList()
      } else { ElMessage.error(res.msg) }
    }
  } finally {
    submitting.value = false
  }
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定要删除标签「${row.name}」吗？`, '确认删除', { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' })
    .then(async () => {
      const res = await api.delete(`/tag/${row.id}`)
      if (res.code === 0) {
        ElMessage.success('删除成功')
        fetchList()
      } else { ElMessage.error(res.msg) }
    })
    .catch(() => {})
}
</script>
