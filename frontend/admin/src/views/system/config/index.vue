<template>
  <div>
    <el-card shadow="never" style="margin-bottom: 16px;">
      <el-form :inline="true" :model="filters" size="default">
        <el-form-item label="关键字">
          <el-input v-model="filters.keyword" placeholder="配置键/描述" clearable style="width: 220px;" @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" @click="handleSearch">查询</el-button>
          <el-button @click="handleReset">重置</el-button>
        </el-form-item>
      </el-form>
    </el-card>

    <el-card shadow="never">
      <div style="margin-bottom: 16px;">
        <el-button type="primary" @click="openDialog('create')">新增配置</el-button>
      </div>
      <el-table :data="tableData" v-loading="loading" stripe>
        <el-table-column prop="key" label="配置键" min-width="180" show-overflow-tooltip />
        <el-table-column prop="value" label="配置值" min-width="200" show-overflow-tooltip />
        <el-table-column prop="description" label="描述" min-width="220" show-overflow-tooltip />
        <el-table-column prop="updated_at" label="更新时间" width="180">
          <template #default="{ row }">
            {{ formatTime(row.updated_at) }}
          </template>
        </el-table-column>
        <el-table-column label="操作" width="140" fixed="right" align="center">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="openDialog('edit', row)">编辑</el-button>
            <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-card>

    <el-dialog
      v-model="dialogVisible"
      :title="dialogMode === 'create' ? '新增配置' : '编辑配置'"
      width="500px"
      :close-on-click-modal="false"
      @closed="formRef?.resetFields()"
    >
      <el-form ref="formRef" :model="form" :rules="rules" label-width="80px" label-position="top">
        <el-form-item label="配置键" prop="key">
          <el-input v-model="form.key" placeholder="请输入配置键" :disabled="dialogMode === 'edit'" />
        </el-form-item>
        <el-form-item label="描述" prop="description">
          <el-input v-model="form.description" placeholder="请输入描述" />
        </el-form-item>
        <el-form-item label="配置值" prop="value">
          <el-input v-model="form.value" placeholder="请输入配置值" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogVisible = false">取消</el-button>
        <el-button type="primary" :loading="submitLoading" @click="handleSubmit">确定</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'

const loading = ref(false)
const tableData = ref([])
const dialogVisible = ref(false)
const dialogMode = ref('create')
const submitLoading = ref(false)
const formRef = ref(null)
const editId = ref(null)

const filters = ref({
  keyword: ''
})

const form = ref({
  key: '',
  value: '',
  description: ''
})

const rules = {
  key: [{ required: true, message: '请输入配置键', trigger: 'blur' }],
  value: [{ required: true, message: '请输入配置值', trigger: 'blur' }]
}

function formatTime(ts) {
  if (!ts) return '-'
  if (String(ts).length === 10) ts = Number(ts) * 1000
  return new Date(Number(ts)).toLocaleString('zh-CN')
}

onMounted(() => fetchData())

async function fetchData() {
  loading.value = true
  try {
    const params = {}
    if (filters.value.keyword) params.keyword = filters.value.keyword
    const res = await api.get('/config/list', { params })
    if (res.code === 0) {
      tableData.value = res.data || []
    }
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  fetchData()
}

function handleReset() {
  filters.value = { keyword: '' }
  fetchData()
}

function openDialog(mode, row) {
  dialogMode.value = mode
  if (mode === 'edit' && row) {
    editId.value = row.id
    form.value = {
      key: row.key,
      value: row.value,
      description: row.description
    }
  } else {
    editId.value = null
    form.value = { key: '', value: '', description: '' }
  }
  dialogVisible.value = true
}

async function handleSubmit() {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return

  submitLoading.value = true
  try {
    if (dialogMode.value === 'create') {
      const res = await api.post('/config/create', {
        key: form.value.key,
        value: form.value.value,
        description: form.value.description
      })
      if (res.code === 0) {
        ElMessage.success('创建成功')
        dialogVisible.value = false
        fetchData()
      } else {
        ElMessage.error(res.msg || '创建失败')
      }
    } else {
      const res = await api.put(`/config/${editId.value}`, {
        id: editId.value,
        value: form.value.value,
        description: form.value.description
      })
      if (res.code === 0) {
        ElMessage.success('保存成功')
        dialogVisible.value = false
        fetchData()
      } else {
        ElMessage.error(res.msg || '保存失败')
      }
    }
  } finally {
    submitLoading.value = false
  }
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定要删除配置「${row.key}」吗？`, '确认删除', { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' })
    .then(async () => {
      const res = await api.delete(`/config/${row.id}`)
      if (res.code === 0) {
        ElMessage.success('删除成功')
        fetchData()
      } else {
        ElMessage.error(res.msg || '删除失败')
      }
    })
    .catch(() => {})
}
</script>
