<template>
  <el-card>
    <template #header>
      <span>操作日志</span>
    </template>

    <!-- 筛选区域 -->
    <el-form :model="filters" inline style="margin-bottom: 16px;">
      <el-form-item label="管理员ID">
        <el-input v-model="filters.admin_id" placeholder="请输入管理员ID" clearable />
      </el-form-item>
      <el-form-item label="操作动作">
        <el-input v-model="filters.log_action" placeholder="请输入操作动作" clearable />
      </el-form-item>
      <el-form-item label="操作状态">
        <el-select v-model="filters.log_status" placeholder="全部" clearable filterable style="width: 120px;">
          <el-option label="全部" :value="undefined" />
          <el-option label="成功" :value="1" />
          <el-option label="失败" :value="0" />
        </el-select>
      </el-form-item>
      <el-form-item label="时间范围">
        <el-date-picker
          v-model="dateRange"
          type="daterange"
          range-separator="至"
          start-placeholder="开始日期"
          end-placeholder="结束日期"
          value-format="x"
          style="width: 260px;"
        />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="handleSearch">查询</el-button>
        <el-button @click="handleReset">重置</el-button>
      </el-form-item>
    </el-form>

    <!-- 批量操作 -->
    <div style="margin-bottom: 12px;">
      <el-button
        type="danger"
        :disabled="selectedIds.length === 0"
        @click="handleBatchDelete"
      >
        批量删除{{ selectedIds.length > 0 ? `(${selectedIds.length})` : '' }}
      </el-button>
    </div>

    <!-- 数据表格 -->
    <el-table
      :data="tableData"
      v-loading="loading"
      stripe
      @selection-change="handleSelectionChange"
    >
      <el-table-column type="selection" width="50" />
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="admin_name" label="管理员" min-width="120" />
      <el-table-column prop="log_action" label="操作动作" min-width="140" show-overflow-tooltip />
      <el-table-column prop="log_method" label="请求方法" width="100" align="center" />
      <el-table-column prop="request_url" label="请求URL" min-width="160" show-overflow-tooltip />
      <el-table-column prop="created_ip" label="IP地址" width="140" />
      <el-table-column prop="log_status" label="状态" width="80" align="center">
        <template #default="{ row }">
          <el-tag :type="row.log_status === 1 ? 'success' : 'danger'" size="small">
            {{ row.log_status === 1 ? '成功' : '失败' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="操作时间" width="180">
        <template #default="{ row }">
          {{ formatTime(row.created_at) }}
        </template>
      </el-table-column>
      <el-table-column label="操作" width="80" fixed="right" align="center">
        <template #default="{ row }">
          <el-button type="danger" link size="small" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <div style="margin-top: 16px; display: flex; justify-content: flex-end;">
      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.page_size"
        :total="pagination.total"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="fetchData"
        @current-change="fetchData"
      />
    </div>
  </el-card>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'

const loading = ref(false)
const tableData = ref([])
const selectedIds = ref([])
const dateRange = ref([])

const filters = ref({
  admin_id: '',
  log_action: '',
  log_status: undefined
})

const pagination = ref({
  page: 1,
  page_size: 10,
  total: 0
})

function formatTime(ts) {
  if (!ts) return '-'
  if (String(ts).length === 10) ts = Number(ts) * 1000
  return new Date(Number(ts)).toLocaleString('zh-CN')
}

async function fetchData() {
  loading.value = true
  try {
    const params = {
      page: pagination.value.page,
      page_size: pagination.value.page_size
    }
    if (filters.value.admin_id) params.admin_id = filters.value.admin_id
    if (filters.value.log_action) params.log_action = filters.value.log_action
    if (filters.value.log_status !== undefined && filters.value.log_status !== '') {
      params.log_status = filters.value.log_status
    }
    if (dateRange.value && dateRange.value.length === 2) {
      params.start_time = Math.floor(dateRange.value[0] / 1000)
      params.end_time = Math.floor(dateRange.value[1] / 1000)
    }

    const res = await api.get('/log/list', { params })
    if (res.code === 0) {
      const d = res.data
      tableData.value = d.list || []
      pagination.value.total = d.total || 0
    }
  } finally {
    loading.value = false
  }
}

function handleSearch() {
  pagination.value.page = 1
  fetchData()
}

function handleReset() {
  filters.value = {
    admin_id: '',
    log_action: '',
    log_status: undefined
  }
  dateRange.value = []
  pagination.value.page = 1
  fetchData()
}

function handleSelectionChange(selection) {
  selectedIds.value = selection.map(row => row.id)
}

async function handleDelete(row) {
  ElMessageBox.confirm(
    `确定要删除该日志记录吗？`,
    '删除确认',
    { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
  ).then(async () => {
    const res = await api.delete(`/log/${row.id}`)
    if (res.code === 0) {
      ElMessage.success('删除成功')
      fetchData()
    } else {
      ElMessage.error(res.msg || '删除失败')
    }
  }).catch(() => {})
}

async function handleBatchDelete() {
  if (selectedIds.value.length === 0) {
    ElMessage.warning('请先选择要删除的记录')
    return
  }
  ElMessageBox.confirm(
    `确定要删除选中的 ${selectedIds.value.length} 条日志记录吗？`,
    '批量删除确认',
    { confirmButtonText: '确定', cancelButtonText: '取消', type: 'warning' }
  ).then(async () => {
    const res = await api.post('/log/batch-delete', { ids: selectedIds.value })
    if (res.code === 0) {
      ElMessage.success('批量删除成功')
      selectedIds.value = []
      fetchData()
    } else {
      ElMessage.error(res.msg || '批量删除失败')
    }
  }).catch(() => {})
}

onMounted(() => {
  fetchData()
})
</script>
