<template>
  <div class="work-order-container">
    <div class="filter-bar">
      <el-select v-model="filter.status" placeholder="状态" clearable filterable style="width: 130px;">
        <el-option label="全部" value="" />
        <el-option label="待处理" :value="0" />
        <el-option label="处理中" :value="1" />
        <el-option label="已完成" :value="2" />
        <el-option label="已关闭" :value="3" />
      </el-select>
      <el-select v-model="filter.priority" placeholder="优先级" clearable filterable style="width: 120px;">
        <el-option label="全部" value="" />
        <el-option label="低" :value="1" />
        <el-option label="中" :value="2" />
        <el-option label="高" :value="3" />
      </el-select>
      <el-input
        v-model="filter.assignee_id"
        placeholder="处理人ID"
        clearable
        style="width: 150px;"
        @keyup.enter="fetchList"
      />
      <el-input
        v-model="filter.keyword"
        placeholder="搜索工单标题"
        clearable
        style="width: 200px;"
        @keyup.enter="fetchList"
      />
      <el-button type="primary" @click="fetchList">搜索</el-button>
    </div>

    <el-table :data="list" border stripe v-loading="loading" style="width: 100%;">
      <el-table-column prop="order_no" label="工单编号" width="180" />
      <el-table-column prop="title" label="标题" min-width="180" show-overflow-tooltip />
      <el-table-column label="状态" width="90" align="center">
        <template #default="{ row }">
          <el-tag :type="statusTagType(row.status)" size="small">{{ statusLabel(row.status) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="优先级" width="80" align="center">
        <template #default="{ row }">
          <el-tag :type="priorityTagType(row.priority)" size="small">{{ priorityLabel(row.priority) }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="assignee_id" label="处理人" width="100" align="center" />
      <el-table-column prop="department" label="部门" width="120" align="center" />
      <el-table-column label="创建时间" width="160" align="center">
        <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
      </el-table-column>
      <el-table-column label="操作" width="200" align="center" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" link size="small" @click="openDetail(row)">详情</el-button>
          <el-button type="warning" link size="small" @click="openAssign(row)">分配</el-button>
          <el-button
            type="danger"
            link
            size="small"
            :disabled="row.status === 3"
            @click="handleClose(row)"
          >关闭</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination
      v-model:current-page="pagination.page"
      v-model:page-size="pagination.page_size"
      :total="pagination.total"
      :page-sizes="[10, 20, 50, 100]"
      layout="total, sizes, prev, pager, next, jumper"
      style="margin-top: 16px; justify-content: flex-end;"
      @size-change="fetchList"
      @current-change="fetchList"
    />

    <!-- Detail Dialog -->
    <el-dialog v-model="detailDialog.visible" title="工单详情" width="600px" :close-on-click-modal="false">
      <el-descriptions :column="2" border>
        <el-descriptions-item label="工单编号">{{ detailDialog.data.order_no }}</el-descriptions-item>
        <el-descriptions-item label="标题">{{ detailDialog.data.title }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="statusTagType(detailDialog.data.status)" size="small">{{ statusLabel(detailDialog.data.status) }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="优先级">
          <el-tag :type="priorityTagType(detailDialog.data.priority)" size="small">{{ priorityLabel(detailDialog.data.priority) }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="描述" :span="2">{{ detailDialog.data.description || '-' }}</el-descriptions-item>
        <el-descriptions-item label="会话ID">{{ detailDialog.data.session_id || '-' }}</el-descriptions-item>
        <el-descriptions-item label="访客ID">{{ detailDialog.data.visitor_id || '-' }}</el-descriptions-item>
        <el-descriptions-item label="客服ID">{{ detailDialog.data.staff_id || '-' }}</el-descriptions-item>
        <el-descriptions-item label="处理人">{{ detailDialog.data.assignee_id || '-' }}</el-descriptions-item>
        <el-descriptions-item label="部门">{{ detailDialog.data.department || '-' }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ formatTime(detailDialog.data.created_at) }}</el-descriptions-item>
        <el-descriptions-item label="更新时间">{{ formatTime(detailDialog.data.updated_at) }}</el-descriptions-item>
        <el-descriptions-item v-if="detailDialog.data.closed_at" label="关闭时间" :span="2">{{ formatTime(detailDialog.data.closed_at) }}</el-descriptions-item>
      </el-descriptions>
      <template #footer>
        <el-button @click="detailDialog.visible = false">关闭</el-button>
      </template>
    </el-dialog>

    <!-- Assign Dialog -->
    <el-dialog
      v-model="assignDialog.visible"
      title="分配工单"
      width="450px"
      :close-on-click-modal="false"
      @closed="resetAssignForm"
    >
      <el-form ref="assignFormRef" :model="assignForm" :rules="assignRules" label-position="top">
        <el-form-item label="工单编号">
          <el-input :model-value="assignDialog.data?.order_no" disabled />
        </el-form-item>
        <el-form-item label="处理人ID" prop="assignee_id">
          <el-input v-model="assignForm.assignee_id" placeholder="请输入处理人（坐席）ID" />
        </el-form-item>
        <el-form-item label="部门" prop="department">
          <el-input v-model="assignForm.department" placeholder="请输入部门" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="assignDialog.visible = false">取消</el-button>
        <el-button type="primary" :loading="assignDialog.loading" @click="submitAssign">确认分配</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'

// ============ List ============
const list = ref([])
const loading = ref(false)

const filter = reactive({
  status: '',
  priority: '',
  assignee_id: '',
  keyword: ''
})

const pagination = reactive({
  page: 1,
  page_size: 10,
  total: 0
})

async function fetchList() {
  loading.value = true
  try {
    const params = {
      page: pagination.page,
      page_size: pagination.page_size
    }
    if (filter.status !== '') params.status = filter.status
    if (filter.priority !== '') params.priority = filter.priority
    if (filter.assignee_id) params.assignee_id = filter.assignee_id
    if (filter.keyword) params.keyword = filter.keyword

    const res = await api.get('/work-order/list', { params })
    if (res.code === 0) {
      list.value = res.data.list || []
      pagination.total = res.data.total || 0
    } else {
      ElMessage.error(res.msg)
    }
  } finally {
    loading.value = false
  }
}

// ============ Detail Dialog ============
const detailDialog = reactive({
  visible: false,
  data: {}
})

async function openDetail(row) {
  const res = await api.get(`/work-order/${row.id}`)
  if (res.code === 0) {
    detailDialog.data = res.data
    detailDialog.visible = true
  } else {
    ElMessage.error(res.msg)
  }
}

// ============ Assign Dialog ============
const assignDialog = reactive({
  visible: false,
  loading: false,
  data: null
})

const assignFormRef = ref(null)
const assignForm = reactive({
  assignee_id: '',
  department: ''
})

const assignRules = {
  assignee_id: [{ required: true, message: '请输入处理人ID', trigger: 'blur' }],
  department: [{ required: true, message: '请输入部门', trigger: 'blur' }]
}

function openAssign(row) {
  assignDialog.data = row
  assignForm.assignee_id = row.assignee_id || ''
  assignForm.department = row.department || ''
  assignDialog.visible = true
}

function resetAssignForm() {
  assignFormRef.value?.resetFields()
  assignForm.assignee_id = ''
  assignForm.department = ''
  assignDialog.data = null
}

async function submitAssign() {
  const valid = await assignFormRef.value.validate().catch(() => false)
  if (!valid) return
  assignDialog.loading = true
  try {
    const res = await api.put(`/work-order/${assignDialog.data.id}/assign`, {
      id: assignDialog.data.id,
      assignee_id: assignForm.assignee_id,
      department: assignForm.department
    })
    if (res.code === 0) {
      ElMessage.success('分配成功')
      assignDialog.visible = false
      fetchList()
    } else {
      ElMessage.error(res.msg)
    }
  } finally {
    assignDialog.loading = false
  }
}

// ============ Close ============
async function handleClose(row) {
  if (row.status === 3) {
    ElMessage.warning('该工单已关闭')
    return
  }
  try {
    await ElMessageBox.confirm(`确定关闭工单「${row.order_no}」？`, '确认关闭', {
      type: 'warning',
      confirmButtonText: '确定',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  const res = await api.put(`/work-order/${row.id}/close`, { id: row.id })
  if (res.code === 0) {
    ElMessage.success('工单已关闭')
    fetchList()
  } else {
    ElMessage.error(res.msg)
  }
}

// ============ Utilities ============
function statusLabel(status) {
  const map = { 0: '待处理', 1: '处理中', 2: '已完成', 3: '已关闭' }
  return map[status] ?? '未知'
}

function statusTagType(status) {
  const map = { 0: 'danger', 1: 'warning', 2: 'success', 3: 'info' }
  return map[status] ?? 'info'
}

function priorityLabel(priority) {
  const map = { 1: '低', 2: '中', 3: '高' }
  return map[priority] ?? '未知'
}

function priorityTagType(priority) {
  const map = { 1: 'info', 2: 'warning', 3: 'danger' }
  return map[priority] ?? 'info'
}

function formatTime(ts) {
  if (!ts) return '-'
  const d = new Date(ts * 1000)
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

// ============ Init ============
onMounted(() => {
  fetchList()
})
</script>

<style scoped>
.work-order-container {
  background: #fff;
  border-radius: 4px;
  padding: 16px;
}

.filter-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 16px;
  flex-wrap: wrap;
}
</style>
