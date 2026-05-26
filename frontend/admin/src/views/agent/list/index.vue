<template>
  <div>
    <!-- Filters -->
    <el-card shadow="never" style="margin-bottom: 16px;">
      <el-form :inline="true" :model="filters" size="default">
        <el-form-item label="关键字">
          <el-input v-model="filters.keyword" placeholder="姓名/工号" clearable style="width: 200px;" @keyup.enter="handleSearch" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="filters.status" clearable filterable placeholder="全部" style="width: 140px;" @change="handleSearch">
            <el-option label="离线" value="0" />
            <el-option label="在线" value="1" />
            <el-option label="忙碌" value="2" />
            <el-option label="小休" value="3" />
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
        <el-button type="primary" @click="openDialog('create')">新增坐席</el-button>
      </div>
      <el-table v-loading="loading" :data="list" border stripe style="width: 100%;">
        <el-table-column prop="staff_id" label="ID" width="80" />
        <el-table-column prop="staff_name" label="姓名" width="100" />
        <el-table-column prop="staff_no" label="工号" width="120" />
        <el-table-column prop="status" label="状态" width="80">
          <template #default="{ row }">
            <el-tag :type="statusType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="max_serve" label="最大服务数" width="100" />
        <el-table-column prop="current_serve" label="当前服务数" width="100" />
        <el-table-column prop="is_check" label="启用" width="70">
          <template #default="{ row }">
            <el-switch v-model="row.is_check" :active-value="1" :inactive-value="0" inline-prompt active-text="" inactive-text="" @change="handleStatusToggle(row)" />
          </template>
        </el-table-column>
        <el-table-column prop="last_login_time" label="最后登录" width="160">
          <template #default="{ row }">{{ formatTime(row.last_login_time) }}</template>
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
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="520px" :close-on-click-modal="false" @closed="formRef?.resetFields()">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="90px" label-position="top">
        <el-form-item label="姓名" prop="staff_name">
          <el-input v-model="form.staff_name" placeholder="请输入姓名" />
        </el-form-item>
        <el-form-item label="工号" prop="staff_no">
          <el-input v-model="form.staff_no" placeholder="留空则自动生成" />
        </el-form-item>
        <el-form-item label="最大服务数" prop="max_serve">
          <el-input v-model="form.max_serve" placeholder="请输入最大服务数" />
        </el-form-item>
        <el-form-item label="头像" prop="avatar">
          <el-input v-model="form.avatar" placeholder="请输入头像URL" />
        </el-form-item>
        <el-form-item label="手机号" prop="phone">
          <el-input v-model="form.phone" placeholder="请输入手机号" />
        </el-form-item>
        <el-form-item label="启用状态" prop="is_check">
          <el-switch v-model="form.is_check" :active-value="1" :inactive-value="0" />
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

const filters = ref({ keyword: '', status: '' })
const pagination = ref({ page: 1, page_size: 10, total: 0 })

const form = ref({
  staff_id: '',
  staff_name: '',
  staff_no: '',
  max_serve: '',
  avatar: '',
  phone: '',
  is_check: 1
})

const rules = {
  staff_name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  max_serve: [{ required: true, message: '请输入最大服务数', trigger: 'blur' }]
}

const dialogTitle = computed(() => dialogMode.value === 'create' ? '新增坐席' : '编辑坐席')

const statusMap = { 0: '离线', 1: '在线', 2: '忙碌', 3: '小休' }
const statusTypeMap = { 0: 'info', 1: 'success', 2: 'warning', 3: 'warning' }

function statusLabel(status) { return statusMap[status] || '未知' }
function statusType(status) { return statusTypeMap[status] || 'info' }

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
    const res = await api.get('/staff/list', { params: { ...filters.value, page: pagination.value.page, page_size: pagination.value.page_size } })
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
  filters.value = { keyword: '', status: '' }
  handleSearch()
}

function openDialog(mode, row) {
  dialogMode.value = mode
  if (mode === 'edit' && row) {
    form.value = {
      staff_id: row.staff_id,
      staff_name: row.staff_name,
      staff_no: row.staff_no || '',
      max_serve: String(row.max_serve || ''),
      avatar: row.avatar || '',
      phone: row.phone || '',
      is_check: row.is_check
    }
  } else {
    form.value = { staff_id: '', staff_name: '', staff_no: '', max_serve: '', avatar: '', phone: '', is_check: 1 }
  }
  dialogVisible.value = true
}

async function handleSubmit() {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  submitting.value = true
  try {
    const payload = { ...form.value }
    if (payload.max_serve !== '') payload.max_serve = Number(payload.max_serve)
    if (dialogMode.value === 'create') {
      delete payload.staff_id
      const res = await api.post('/staff/create', payload)
      if (res.code === 0) {
        ElMessage.success('创建成功')
        dialogVisible.value = false
        fetchList()
      } else { ElMessage.error(res.msg) }
    } else {
      const id = payload.staff_id
      delete payload.staff_id
      const res = await api.put(`/staff/${id}`, payload)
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

async function handleStatusToggle(row) {
  try {
    const res = await api.put(`/staff/${row.staff_id}/status`, { staff_id: row.staff_id, is_check: row.is_check })
    if (res.code !== 0) {
      row.is_check = row.is_check === 1 ? 0 : 1
      ElMessage.error(res.msg)
    }
  } catch {
    row.is_check = row.is_check === 1 ? 0 : 1
  }
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定要删除坐席「${row.staff_name}」吗？`, '确认删除', { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' })
    .then(async () => {
      const res = await api.delete(`/staff/${row.staff_id}`)
      if (res.code === 0) {
        ElMessage.success('删除成功')
        fetchList()
      } else { ElMessage.error(res.msg) }
    })
    .catch(() => {})
}
</script>
