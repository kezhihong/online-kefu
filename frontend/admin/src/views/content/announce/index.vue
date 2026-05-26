<template>
  <div>
    <!-- Filters -->
    <el-card shadow="never" style="margin-bottom: 16px;">
      <el-form :inline="true" :model="filters" size="default">
        <el-form-item label="状态">
          <el-select v-model="filters.status" clearable filterable placeholder="全部" style="width: 160px;" @change="handleSearch">
            <el-option label="全部" value="" />
            <el-option label="草稿" value="0" />
            <el-option label="已发布" value="1" />
            <el-option label="已下架" value="2" />
          </el-select>
        </el-form-item>
        <el-form-item label="优先级">
          <el-select v-model="filters.priority" clearable filterable placeholder="全部" style="width: 160px;" @change="handleSearch">
            <el-option label="全部" value="" />
            <el-option label="普通" value="1" />
            <el-option label="重要" value="2" />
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
        <el-button type="primary" @click="openDialog('create')">新增公告</el-button>
      </div>
      <el-table v-loading="loading" :data="list" border stripe style="width: 100%;">
        <el-table-column prop="title" label="标题" min-width="200" show-overflow-tooltip />
        <el-table-column prop="priority" label="优先级" width="80">
          <template #default="{ row }">
            <el-tag :type="row.priority === 2 ? 'danger' : 'info'" size="small">{{ row.priority === 2 ? '重要' : '普通' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="publish_at" label="发布时间" width="160">
          <template #default="{ row }">{{ formatTime(row.publish_at) }}</template>
        </el-table-column>
        <el-table-column prop="expire_at" label="过期时间" width="160">
          <template #default="{ row }">{{ row.expire_at ? formatTime(row.expire_at) : '-' }}</template>
        </el-table-column>
        <el-table-column prop="created_at" label="创建时间" width="160">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="240" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" size="small" link @click="openDialog('edit', row)">编辑</el-button>
            <el-button type="danger" size="small" link @click="handleDelete(row)">删除</el-button>
            <el-button v-if="row.status === 0" type="success" size="small" link @click="handlePublish(row, 1)">发布</el-button>
            <el-button v-if="row.status === 1" type="warning" size="small" link @click="handlePublish(row, 2)">下架</el-button>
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
    <el-dialog v-model="dialogVisible" :title="dialogTitle" width="600px" :close-on-click-modal="false" @closed="formRef?.resetFields()">
      <el-form ref="formRef" :model="form" :rules="rules" label-width="80px" label-position="top">
        <el-form-item label="标题" prop="title">
          <el-input v-model="form.title" placeholder="请输入公告标题" />
        </el-form-item>
        <el-form-item label="内容" prop="content">
          <el-input v-model="form.content" type="textarea" :rows="8" placeholder="请输入公告内容" />
        </el-form-item>
        <el-form-item label="优先级" prop="priority">
          <el-radio-group v-model="form.priority">
            <el-radio :value="1">普通</el-radio>
            <el-radio :value="2">重要</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="状态" prop="status">
          <el-radio-group v-model="form.status">
            <el-radio :value="0">草稿</el-radio>
            <el-radio :value="1">发布</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="发布时间" prop="publish_at">
          <el-date-picker
            v-model="form.publish_at"
            type="datetime"
            placeholder="选择发布时间"
            format="YYYY-MM-DD HH:mm:ss"
            value-format="YYYY-MM-DD HH:mm:ss"
            style="width: 100%;"
          />
        </el-form-item>
        <el-form-item label="过期时间" prop="expire_at">
          <el-date-picker
            v-model="form.expire_at"
            type="datetime"
            placeholder="选择过期时间（可选）"
            format="YYYY-MM-DD HH:mm:ss"
            value-format="YYYY-MM-DD HH:mm:ss"
            style="width: 100%;"
          />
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

const filters = ref({ status: '', priority: '' })
const pagination = ref({ page: 1, page_size: 10, total: 0 })

const form = ref({
  id: '',
  title: '',
  content: '',
  priority: 1,
  status: 0,
  publish_at: '',
  expire_at: ''
})

const rules = {
  title: [{ required: true, message: '请输入标题', trigger: 'blur' }],
  content: [{ required: true, message: '请输入内容', trigger: 'blur' }],
  priority: [{ required: true, message: '请选择优先级', trigger: 'change' }],
  status: [{ required: true, message: '请选择状态', trigger: 'change' }],
  publish_at: [{ required: true, message: '请选择发布时间', trigger: 'change' }]
}

const dialogTitle = computed(() => dialogMode.value === 'create' ? '新增公告' : '编辑公告')

const statusMap = { 0: '草稿', 1: '已发布', 2: '已下架' }
const statusTagMap = { 0: 'info', 1: 'success', 2: 'warning' }

function statusLabel(s) { return statusMap[s] || '未知' }
function statusTagType(s) { return statusTagMap[s] || 'info' }

function formatTime(ts) {
  if (!ts) return '-'
  const d = new Date(ts * 1000)
  const pad = n => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

function toUnixTs(dateStr) {
  if (!dateStr) return 0
  return Math.floor(new Date(dateStr).getTime() / 1000)
}

onMounted(() => fetchList())

async function fetchList() {
  loading.value = true
  try {
    const res = await api.get('/announcement/list', { params: { ...filters.value, page: pagination.value.page, page_size: pagination.value.page_size } })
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
  filters.value = { status: '', priority: '' }
  handleSearch()
}

function openDialog(mode, row) {
  dialogMode.value = mode
  if (mode === 'edit' && row) {
    form.value = {
      id: row.id,
      title: row.title,
      content: row.content,
      priority: row.priority,
      status: row.status,
      publish_at: row.publish_at ? formatTime(row.publish_at) : '',
      expire_at: row.expire_at ? formatTime(row.expire_at) : ''
    }
  } else {
    form.value = { id: '', title: '', content: '', priority: 1, status: 0, publish_at: '', expire_at: '' }
  }
  dialogVisible.value = true
}

async function handleSubmit() {
  const valid = await formRef.value.validate().catch(() => false)
  if (!valid) return
  submitting.value = true
  try {
    const payload = {
      title: form.value.title,
      content: form.value.content,
      priority: form.value.priority,
      status: form.value.status,
      publish_at: toUnixTs(form.value.publish_at),
      expire_at: toUnixTs(form.value.expire_at)
    }
    if (dialogMode.value === 'create') {
      const res = await api.post('/announcement/create', payload)
      if (res.code === 0) {
        ElMessage.success('创建成功')
        dialogVisible.value = false
        fetchList()
      } else { ElMessage.error(res.msg) }
    } else {
      const res = await api.put(`/announcement/${form.value.id}`, payload)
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

async function handlePublish(row, status) {
  const label = status === 1 ? '发布' : '下架'
  try {
    const res = await api.put(`/announcement/${row.id}/publish`, { id: row.id, status })
    if (res.code === 0) {
      ElMessage.success(`${label}成功`)
      fetchList()
    } else { ElMessage.error(res.msg) }
  } catch {
    ElMessage.error(`${label}失败`)
  }
}

function handleDelete(row) {
  ElMessageBox.confirm(`确定要删除公告「${row.title}」吗？`, '确认删除', { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' })
    .then(async () => {
      const res = await api.delete(`/announcement/${row.id}`)
      if (res.code === 0) {
        ElMessage.success('删除成功')
        fetchList()
      } else { ElMessage.error(res.msg) }
    })
    .catch(() => {})
}
</script>
