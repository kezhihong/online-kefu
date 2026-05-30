<template>
  <div class="customer-panel">
    <!-- 基本信息 -->
    <div class="info-section">
      <div class="section-title">基本信息</div>
      <div class="visitor-profile">
        <el-avatar :size="56" :src="session.visitorAvatar">{{ session.visitorName[0] }}</el-avatar>
        <div class="visitor-name">{{ session.visitorName }}</div>
      </div>
      <div class="info-item">
        <span class="label">渠道</span>
        <span class="value">{{ session.channel === 0 ? 'H5 网页' : 'PC 网站' }}</span>
      </div>
      <div class="info-item">
        <span class="label">会话状态</span>
        <el-tag :type="statusTagType" size="small">{{ statusText }}</el-tag>
      </div>
    </div>

    <!-- 访客标签 -->
    <div class="info-section">
      <div class="section-title">客户标签</div>
      <div v-if="tags.length > 0" class="tag-list">
        <el-tag v-for="t in tags" :key="t" size="small" style="margin: 2px;">
          {{ t.name }}
        </el-tag>
      </div>
      <span v-else class="no-data">暂无标签</span>
    </div>

    <!-- 历史会话 -->
    <div class="info-section">
      <div class="section-title">
        历史会话
        <el-button link type="primary" size="small" @click="showHistory = !showHistory">
          {{ showHistory ? '收起' : '展开' }}
        </el-button>
      </div>
      <div v-if="showHistory" class="history-list">
        <div v-for="h in historySessions" :key="h.id" class="history-item">
          <span class="history-time">{{ formatTime(h.time) }}</span>
          <span class="history-summary">{{ h.summary }}</span>
        </div>
        <span v-if="historySessions.length === 0" class="no-data">暂无历史会话</span>
      </div>
    </div>

    <!-- 会话操作 -->
    <div class="info-section">
      <div class="section-title">会话操作</div>
      <div class="action-btns">
        <el-button size="small" type="danger" plain @click="handleClose">
          <el-icon><Close /></el-icon> 结束会话
        </el-button>
        <el-button size="small" plain @click="showTransfer = true">
          <el-icon><Share /></el-icon> 转接
        </el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { Close, Share } from '@element-plus/icons-vue'
import { useWorkbenchStore } from '@/stores/workbench'

const props = defineProps({ session: Object })
const wb = useWorkbenchStore()

const showHistory = ref(false)
const showTransfer = ref(false)
const tags = ref([])
const historySessions = ref([])

const statusText = computed(() => {
  const map = { 0: '排队中', 1: '进行中', 2: '已结束', 3: '已转接' }
  return map[props.session.status] || '未知'
})

const statusTagType = computed(() => {
  const map = { 0: 'warning', 1: 'success', 2: 'info', 3: '' }
  return map[props.session.status] || 'info'
})

function handleClose() {
  wb.closeSession(props.session.id)
}

function formatTime(ts) {
  if (!ts) return ''
  return new Date(ts * 1000).toLocaleString('zh-CN')
}
</script>

<style scoped>
.customer-panel {
  font-size: 13px;
  color: var(--text-primary);
}

.info-section {
  padding: 14px 0;
  border-bottom: 1px solid var(--border-light);
}

.section-title {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 10px;
  padding-left: 10px;
  border-left: 3px solid var(--color-primary);
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.visitor-profile {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 12px;
}

.visitor-name {
  font-size: 16px;
  font-weight: 500;
  color: var(--text-primary);
}

.info-item {
  display: flex;
  align-items: center;
  margin-bottom: 6px;
  font-size: 13px;
}

.info-item .label {
  color: var(--text-secondary);
  width: 60px;
  flex-shrink: 0;
}

.info-item .value {
  color: var(--text-regular);
}

.no-data {
  font-size: 12px;
  color: var(--text-placeholder);
}

.tag-list {
  display: flex;
  flex-wrap: wrap;
}

.history-list {
  max-height: 160px;
  overflow-y: auto;
}

.history-item {
  display: flex;
  gap: 8px;
  padding: 6px 0;
  font-size: 12px;
  border-bottom: 1px dashed var(--border-light);
}

.history-item:last-child {
  border-bottom: none;
}

.history-time {
  color: var(--text-placeholder);
  white-space: nowrap;
  font-size: 11px;
}

.history-summary {
  color: var(--text-regular);
}

.action-btns {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
</style>
