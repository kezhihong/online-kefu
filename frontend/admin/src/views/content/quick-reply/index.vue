<template>
  <div class="quick-reply-container">
    <div class="left-panel">
      <div class="panel-header">
        <span class="panel-title">快捷回复分类</span>
        <el-button type="primary" size="small" @click="openAddRootCategory">新增根分类</el-button>
      </div>
      <el-tree
        ref="treeRef"
        :data="categoryTree"
        node-key="id"
        default-expand-all
        highlight-current
        :expand-on-click-node="false"
        @node-click="onCategoryClick"
        @node-contextmenu="onCategoryContextMenu"
      >
        <template #default="{ data }">
          <span class="tree-node-label">{{ data.name }}</span>
        </template>
      </el-tree>

      <!-- Custom context menu -->
      <div
        v-show="contextMenu.visible"
        class="context-menu"
        :style="{ left: contextMenu.x + 'px', top: contextMenu.y + 'px' }"
      >
        <div class="context-menu-item" @click.stop="openAddChildCategory">新增子分类</div>
        <div class="context-menu-item" @click.stop="openEditCategory">编辑分类</div>
        <div class="context-menu-item danger" @click.stop="handleDeleteCategory">删除分类</div>
      </div>
    </div>

    <div class="right-panel">
      <div class="panel-header">
        <span class="panel-title">快捷回复列表</span>
      </div>

      <div class="filter-bar">
        <el-select v-model="filter.type" placeholder="类型" clearable filterable style="width: 120px;">
          <el-option label="全部" value="" />
          <el-option label="文本" :value="1" />
          <el-option label="图片" :value="2" />
          <el-option label="富文本" :value="3" />
        </el-select>
        <el-input
          v-model="filter.keyword"
          placeholder="搜索标题"
          clearable
          style="width: 200px;"
          @keyup.enter="fetchReplyList"
        />
        <el-button type="primary" @click="fetchReplyList">搜索</el-button>
        <el-button type="success" @click="openCreateReply">新增回复</el-button>
      </div>

      <el-table :data="replyList" border stripe v-loading="replyLoading" style="width: 100%;">
        <el-table-column prop="title" label="标题" min-width="150" />
        <el-table-column label="类型" width="80" align="center">
          <template #default="{ row }">
            <el-tag :type="typeTagStyle(row.type)" size="small">{{ typeLabel(row.type) }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="内容" min-width="200">
          <template #default="{ row }">
            <span class="content-truncate">{{ truncateText(row.content, 40) }}</span>
          </template>
        </el-table-column>
        <el-table-column prop="sort" label="排序" width="70" align="center" />
        <el-table-column label="创建时间" width="160" align="center">
          <template #default="{ row }">{{ formatTime(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="140" align="center" fixed="right">
          <template #default="{ row }">
            <el-button type="primary" link size="small" @click="openEditReply(row)">编辑</el-button>
            <el-button type="danger" link size="small" @click="handleDeleteReply(row)">删除</el-button>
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
        @size-change="fetchReplyList"
        @current-change="fetchReplyList"
      />
    </div>

    <!-- Category Dialog -->
    <el-dialog
      v-model="categoryDialog.visible"
      :title="categoryDialog.mode === 'create' ? '新增分类' : '编辑分类'"
      width="450px"
      :close-on-click-modal="false"
      @closed="resetCategoryForm"
    >
      <el-form ref="categoryFormRef" :model="categoryForm" :rules="categoryRules" label-position="top">
        <el-form-item label="分类名称" prop="name">
          <el-input v-model="categoryForm.name" placeholder="请输入分类名称" />
        </el-form-item>
        <el-form-item label="上级分类" prop="parent_id">
          <el-tree-select
            v-model="categoryForm.parent_id"
            :data="treeSelectData"
            check-strictly
            placeholder="请选择上级分类（留空为根分类）"
            filterable
            clearable
            style="width: 100%;"
          />
        </el-form-item>
        <el-form-item label="排序" prop="sort">
          <el-input v-model="categoryForm.sort" placeholder="请输入排序值，越小越靠前" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="categoryDialog.visible = false">取消</el-button>
        <el-button type="primary" :loading="categoryDialog.loading" @click="submitCategory">确认</el-button>
      </template>
    </el-dialog>

    <!-- Quick Reply Dialog -->
    <el-dialog
      v-model="replyDialog.visible"
      :title="replyDialog.mode === 'create' ? '新增快捷回复' : '编辑快捷回复'"
      width="550px"
      :close-on-click-modal="false"
      @closed="resetReplyForm"
    >
      <el-form ref="replyFormRef" :model="replyForm" :rules="replyRules" label-position="top">
        <el-form-item label="所属分类" prop="category_id">
          <el-tree-select
            v-model="replyForm.category_id"
            :data="categoryTree"
            check-strictly
            placeholder="请选择分类"
            filterable
            style="width: 100%;"
          />
        </el-form-item>
        <el-form-item label="标题" prop="title">
          <el-input v-model="replyForm.title" placeholder="请输入标题" />
        </el-form-item>
        <el-form-item label="类型" prop="type">
          <el-radio-group v-model="replyForm.type">
            <el-radio :value="1">文本</el-radio>
            <el-radio :value="2">图片</el-radio>
            <el-radio :value="3">富文本</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="内容" prop="content">
          <el-input v-model="replyForm.content" type="textarea" :rows="4" placeholder="请输入回复内容" />
        </el-form-item>
        <el-form-item label="排序" prop="sort">
          <el-input v-model="replyForm.sort" placeholder="请输入排序值，越小越靠前" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="replyDialog.visible = false">取消</el-button>
        <el-button type="primary" :loading="replyDialog.loading" @click="submitReply">确认</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import api from '@/api'

// ============ Category Tree ============
const treeRef = ref(null)
const categoryTree = ref([])
const currentCategoryId = ref(null)
const treeSelectData = computed(() => {
  return [{ id: 0, name: '根分类', children: categoryTree.value }]
})

// Context menu
const contextMenu = reactive({
  visible: false,
  x: 0,
  y: 0,
  node: null
})

async function fetchCategoryTree() {
  const res = await api.get('/quick-reply/category/tree')
  if (res.code === 0) {
    categoryTree.value = res.data || []
  } else {
    ElMessage.error(res.msg)
  }
}

function onCategoryClick(data) {
  if (currentCategoryId.value === data.id) {
    currentCategoryId.value = null
  } else {
    currentCategoryId.value = data.id
  }
  pagination.page = 1
  fetchReplyList()
}

function onCategoryContextMenu(event, data, node) {
  event.preventDefault()
  contextMenu.visible = true
  contextMenu.x = event.clientX
  contextMenu.y = event.clientY
  contextMenu.node = { data, node }
}

function closeContextMenu() {
  contextMenu.visible = false
  contextMenu.node = null
}

document.addEventListener('click', closeContextMenu)

// ============ Category CRUD ============
const categoryDialog = reactive({
  visible: false,
  mode: 'create',
  loading: false
})

const categoryFormRef = ref(null)
const categoryForm = reactive({
  id: null,
  name: '',
  parent_id: null,
  sort: ''
})

const categoryRules = {
  name: [{ required: true, message: '请输入分类名称', trigger: 'blur' }],
  sort: [{ required: true, message: '请输入排序值', trigger: 'blur' }]
}

function openAddRootCategory() {
  categoryDialog.mode = 'create'
  categoryForm.id = null
  categoryForm.name = ''
  categoryForm.parent_id = null
  categoryForm.sort = ''
  categoryDialog.visible = true
}

function openAddChildCategory() {
  const data = contextMenu.node?.data
  if (!data) return
  categoryDialog.mode = 'create'
  categoryForm.id = null
  categoryForm.name = ''
  categoryForm.parent_id = data.id
  categoryForm.sort = ''
  closeContextMenu()
  categoryDialog.visible = true
}

function openEditCategory() {
  const data = contextMenu.node?.data
  if (!data) return
  categoryDialog.mode = 'edit'
  categoryForm.id = data.id
  categoryForm.name = data.name
  categoryForm.parent_id = data.parent_id || null
  categoryForm.sort = String(data.sort ?? '')
  closeContextMenu()
  categoryDialog.visible = true
}

function resetCategoryForm() {
  categoryFormRef.value?.resetFields()
  categoryForm.id = null
  categoryForm.name = ''
  categoryForm.parent_id = null
  categoryForm.sort = ''
}

async function submitCategory() {
  const valid = await categoryFormRef.value.validate().catch(() => false)
  if (!valid) return
  categoryDialog.loading = true
  try {
    const body = {
      name: categoryForm.name,
      parent_id: categoryForm.parent_id || 0,
      sort: Number(categoryForm.sort) || 0
    }
    let res
    if (categoryDialog.mode === 'create') {
      res = await api.post('/quick-reply/category/create', body)
    } else {
      res = await api.put(`/quick-reply/category/${categoryForm.id}`, { id: categoryForm.id, ...body })
    }
    if (res.code === 0) {
      ElMessage.success(categoryDialog.mode === 'create' ? '新增成功' : '编辑成功')
      categoryDialog.visible = false
      fetchCategoryTree()
    } else {
      ElMessage.error(res.msg)
    }
  } finally {
    categoryDialog.loading = false
  }
}

async function handleDeleteCategory() {
  const data = contextMenu.node?.data
  if (!data) return
  closeContextMenu()
  try {
    await ElMessageBox.confirm('删除该分类将同时删除其下的所有子分类和快捷回复，确定删除？', '确认删除', {
      type: 'warning',
      confirmButtonText: '确定',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  try {
    const res = await api.delete(`/quick-reply/category/${data.id}`)
    if (res.code === 0) {
      ElMessage.success('删除成功')
      if (currentCategoryId.value === data.id) {
        currentCategoryId.value = null
      }
      fetchCategoryTree()
      fetchReplyList()
    } else {
      ElMessage.error(res.msg || '删除失败')
    }
  } catch {
    ElMessage.error('删除失败，请稍后重试')
  }
}

// ============ Quick Reply List ============
const replyList = ref([])
const replyLoading = ref(false)

const filter = reactive({
  type: '',
  keyword: ''
})

const pagination = reactive({
  page: 1,
  page_size: 10,
  total: 0
})

async function fetchReplyList() {
  replyLoading.value = true
  try {
    const params = {
      page: pagination.page,
      page_size: pagination.page_size
    }
    if (currentCategoryId.value) params.category_id = currentCategoryId.value
    if (filter.type !== '') params.type = filter.type
    if (filter.keyword) params.keyword = filter.keyword

    const res = await api.get('/quick-reply/list', { params })
    if (res.code === 0) {
      replyList.value = res.data.list || []
      pagination.total = res.data.total || 0
    } else {
      ElMessage.error(res.msg)
    }
  } finally {
    replyLoading.value = false
  }
}

// ============ Quick Reply CRUD ============
const replyDialog = reactive({
  visible: false,
  mode: 'create',
  loading: false
})

const replyFormRef = ref(null)
const replyForm = reactive({
  id: null,
  category_id: null,
  title: '',
  type: 1,
  content: '',
  sort: ''
})

const replyRules = {
  category_id: [{ required: true, message: '请选择分类', trigger: 'change' }],
  title: [{ required: true, message: '请输入标题', trigger: 'blur' }],
  type: [{ required: true, message: '请选择类型', trigger: 'change' }],
  content: [{ required: true, message: '请输入内容', trigger: 'blur' }],
  sort: [{ required: true, message: '请输入排序值', trigger: 'blur' }]
}

function openCreateReply() {
  replyDialog.mode = 'create'
  replyForm.id = null
  replyForm.category_id = currentCategoryId.value || null
  replyForm.title = ''
  replyForm.type = 1
  replyForm.content = ''
  replyForm.sort = ''
  replyDialog.visible = true
}

function openEditReply(row) {
  replyDialog.mode = 'edit'
  replyForm.id = row.id
  replyForm.category_id = row.category_id
  replyForm.title = row.title
  replyForm.type = row.type
  replyForm.content = row.content
  replyForm.sort = String(row.sort ?? '')
  replyDialog.visible = true
}

function resetReplyForm() {
  replyFormRef.value?.resetFields()
  replyForm.id = null
  replyForm.category_id = null
  replyForm.title = ''
  replyForm.type = 1
  replyForm.content = ''
  replyForm.sort = ''
}

async function submitReply() {
  const valid = await replyFormRef.value.validate().catch(() => false)
  if (!valid) return
  replyDialog.loading = true
  try {
    const body = {
      category_id: replyForm.category_id,
      title: replyForm.title,
      type: replyForm.type,
      content: replyForm.content,
      sort: Number(replyForm.sort) || 0
    }
    let res
    if (replyDialog.mode === 'create') {
      res = await api.post('/quick-reply/create', body)
    } else {
      res = await api.put(`/quick-reply/${replyForm.id}`, { id: replyForm.id, ...body })
    }
    if (res.code === 0) {
      ElMessage.success(replyDialog.mode === 'create' ? '新增成功' : '编辑成功')
      replyDialog.visible = false
      fetchReplyList()
    } else {
      ElMessage.error(res.msg)
    }
  } finally {
    replyDialog.loading = false
  }
}

async function handleDeleteReply(row) {
  try {
    await ElMessageBox.confirm(`确定删除快捷回复「${row.title}」？`, '确认删除', {
      type: 'warning',
      confirmButtonText: '确定',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  try {
    const res = await api.delete(`/quick-reply/${row.id}`)
    if (res.code === 0) {
      ElMessage.success('删除成功')
      fetchReplyList()
    } else {
      ElMessage.error(res.msg || '删除失败')
    }
  } catch {
    ElMessage.error('删除失败，请稍后重试')
  }
}

// ============ Utilities ============
function typeLabel(type) {
  const map = { 1: '文本', 2: '图片', 3: '富文本' }
  return map[type] || '未知'
}

function typeTagStyle(type) {
  const map = { 1: 'primary', 2: 'success', 3: 'warning' }
  return map[type] || 'info'
}

function truncateText(text, len) {
  if (!text) return ''
  return text.length > len ? text.slice(0, len) + '...' : text
}

function formatTime(ts) {
  if (!ts) return '-'
  const d = new Date(ts * 1000)
  const pad = (n) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}:${pad(d.getSeconds())}`
}

// ============ Init ============
onMounted(() => {
  fetchCategoryTree()
  fetchReplyList()
})
</script>

<style scoped>
.quick-reply-container {
  display: flex;
  gap: 16px;
  height: calc(100vh - 140px);
}

.left-panel {
  width: 250px;
  min-width: 250px;
  background: #fff;
  border-radius: 4px;
  padding: 16px;
  overflow-y: auto;
  position: relative;
}

.right-panel {
  flex: 1;
  background: #fff;
  border-radius: 4px;
  padding: 16px;
  overflow-y: auto;
}

.panel-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 12px;
  padding-bottom: 10px;
  border-bottom: 1px solid #ebeef5;
}

.panel-title {
  font-size: 15px;
  font-weight: 600;
  color: #303133;
}

.filter-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 16px;
  flex-wrap: wrap;
}

.content-truncate {
  color: #909399;
  font-size: 13px;
}

.tree-node-label {
  font-size: 14px;
}

/* Context menu */
.context-menu {
  position: fixed;
  z-index: 3000;
  background: #fff;
  border: 1px solid #e4e7ed;
  border-radius: 4px;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.12);
  min-width: 130px;
  padding: 4px 0;
}

.context-menu-item {
  padding: 8px 16px;
  font-size: 13px;
  cursor: pointer;
  color: #606266;
  transition: background 0.2s;
}

.context-menu-item:hover {
  background: #f5f7fa;
}

.context-menu-item.danger {
  color: #f56c6c;
}

.context-menu-item.danger:hover {
  background: #fef0f0;
}
</style>
