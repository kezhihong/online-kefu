<template>
  <div class="workbench-layout">
    <!-- 顶部导航栏 -->
    <header class="wb-header">
      <div class="wb-header-left">
        <span class="wb-logo">客服坐席系统</span>
        <span class="wb-agent-name">{{ auth.name }}</span>
      </div>
      <div class="wb-header-center">
        <!-- 坐席状态切换 -->
        <div class="status-switcher">
          <el-radio-group v-model="wb.agentStatus" size="small" @change="onStatusChange">
            <el-radio-button :value="1">
              <el-icon><CircleCheck /></el-icon> 在线
            </el-radio-button>
            <el-radio-button :value="2">
              <el-icon><RemoveFilled /></el-icon> 忙碌
            </el-radio-button>
            <el-radio-button :value="3">
              <el-icon><Coffee /></el-icon> 小休
            </el-radio-button>
            <el-radio-button :value="0">
              <el-icon><SwitchButton /></el-icon> 离线
            </el-radio-button>
          </el-radio-group>
        </div>
      </div>
      <div class="wb-header-right">
        <span class="serve-info">
          接待中: <b>{{ wb.currentServe }}</b> / {{ wb.maxServe }}
        </span>
        <span class="queue-info" v-if="wb.queueCount > 0">
          排队: <b>{{ wb.queueCount }}</b>
        </span>
        <el-badge :value="wb.unreadCount" :hidden="wb.unreadCount === 0" :max="99">
          <el-icon :size="20"><Bell /></el-icon>
        </el-badge>
        <span :class="['ws-indicator', { connected: wb.wsConnected }]">
          {{ wb.wsConnected ? '已连接' : '连接中...' }}
        </span>
      </div>
    </header>

    <!-- 三栏主体 -->
    <div class="wb-body">
      <!-- 左侧：会话列表 -->
      <aside class="wb-panel wb-session-list" :style="{ width: leftPanelWidth + 'px' }">
        <div class="panel-header">
          <span>会话列表</span>
          <el-button link type="primary" size="small" @click="leftCollapsed = !leftCollapsed">
            <el-icon><DArrowLeft v-if="!leftCollapsed" /><DArrowRight v-else /></el-icon>
          </el-button>
        </div>
        <div v-if="!leftCollapsed" class="panel-body">
          <!-- Tab 切换 -->
          <div class="tab-bar">
            <div
              :class="['tab-item', { active: activeTab === 'queue' }]"
              @click="activeTab = 'queue'"
            >
              排队中
              <span v-if="wb.queueCount > 0" class="tab-badge">{{ wb.queueCount }}</span>
            </div>
            <div
              :class="['tab-item', { active: activeTab === 'active' }]"
              @click="activeTab = 'active'"
            >
              会话中
              <span v-if="activeSessions.length > 0" class="tab-badge tab-badge-active">{{ activeSessions.length }}</span>
            </div>
          </div>

          <!-- 排队列表 -->
          <div v-if="activeTab === 'queue'" class="tab-content">
            <div v-if="queueSessions.length === 0" class="tab-empty">暂无排队访客</div>
            <div
              v-for="s in queueSessions"
              :key="'q-' + s.id"
              class="queue-item"
              @dblclick="handleAccept(s.session_id)"
            >
              <el-avatar :size="36" :src="s.visitorAvatar">{{ s.visitorName[0] }}</el-avatar>
              <div class="queue-item-info">
                <span class="queue-name">{{ s.visitorName }}</span>
                <span class="queue-wait">等待中 · 第 {{ s.queuePosition || '--' }} 位</span>
                <span class="queue-preview">{{ s.lastMessage || '暂无消息' }}</span>
              </div>
              <el-button size="small" type="primary" plain @click.stop="handleAccept(s.session_id)">接起</el-button>
            </div>
          </div>

          <!-- 进行中会话 -->
          <div v-if="activeTab === 'active'" class="tab-content">
            <div v-if="activeSessions.length === 0" class="tab-empty">暂无进行中会话</div>
            <div
              v-for="s in activeSessions"
              :key="s.session_id"
              :class="['session-item', { active: wb.activeSessionId === s.session_id }]"
              @click="wb.selectSession(s.session_id)"
            >
              <el-badge :value="s.unread" :hidden="!s.unread" class="session-badge">
                <el-avatar :size="40" :src="s.visitorAvatar">{{ s.visitorName[0] }}</el-avatar>
              </el-badge>
              <div class="session-info">
                <div class="session-top">
                  <span class="session-name">{{ s.visitorName }}</span>
                  <span class="session-time">{{ formatTime(s.lastMessageTime) }}</span>
                </div>
                <div class="session-preview">{{ s.lastMessage || '新会话' }}</div>
              </div>
            </div>
          </div>
        </div>
      </aside>

      <!-- 可拖拽分隔条 -->
      <div class="wb-resizer" @mousedown="startResize('left', $event)"></div>

      <!-- 中间：消息区域 -->
      <main class="wb-panel wb-chat-area">
        <router-view />
      </main>

      <!-- 可拖拽分隔条 -->
      <div class="wb-resizer" @mousedown="startResize('right', $event)"></div>

      <!-- 右侧：客户信息 -->
      <aside class="wb-panel wb-customer-info" :style="{ width: rightPanelWidth + 'px' }">
        <div class="panel-header">
          <span>客户信息</span>
          <el-button link type="primary" size="small" @click="rightCollapsed = !rightCollapsed">
            <el-icon><DArrowRight v-if="!rightCollapsed" /><DArrowLeft v-else /></el-icon>
          </el-button>
        </div>
        <div v-if="!rightCollapsed" class="panel-body">
          <CustomerInfoPanel v-if="wb.activeSession" :session="wb.activeSession" />
          <el-empty v-else description="请选择会话" :image-size="60" />
        </div>
      </aside>
    </div>

    <!-- 底部状态栏 -->
    <footer class="wb-footer">
      <span>{{ auth.name }} · 工号 {{ auth.staffId }}</span>
    </footer>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import {
  CircleCheck, RemoveFilled, Coffee, SwitchButton,
  Bell, DArrowLeft, DArrowRight
} from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { useWorkbenchStore } from '@/stores/workbench'
import CustomerInfoPanel from './CustomerInfoPanel.vue'

const auth = useAuthStore()
const wb = useWorkbenchStore()

// 面板折叠/展开
const leftCollapsed = ref(false)
const rightCollapsed = ref(false)
const leftPanelWidth = ref(320)
const rightPanelWidth = ref(280)
const minPanelWidth = 220
const maxLeftWidth = 450
const maxRightWidth = 400

// Tab 切换（默认排队，有进行中会话则显示会话）
const activeTab = ref('queue') // 'queue' | 'active'

// 排队中的会话
const queueSessions = computed(() =>{
    console.log('queueSessions')
    console.log(wb.sessions)
     return  wb.sessions.filter(s => s.status === 0)
}

)

// 进行中的会话（按最后消息时间倒序）
const activeSessions = computed(() =>
  wb.sessions
    .filter(s => s.status !== 0)
    .sort((a, b) => (b.lastMessageTime || 0) - (a.lastMessageTime || 0))
)

function onStatusChange(val) {
  wb.setAgentStatus(val)
}

function handleAccept(sessionId) {
  // 乐观更新：立即标记为进行中，防止 queue_update 过滤时误删
  const session = wb.sessions.find(s => s.session_id === sessionId)
  if (session) session.status = 1
  wb.acceptSession(sessionId)
  // 切换到"会话中" Tab 并选中该会话
  activeTab.value = 'active'
  wb.selectSession(sessionId)
}

// 拖拽调整面板宽度
let resizing = null
function startResize(side, e) {
  resizing = side
  document.addEventListener('mousemove', onResize)
  document.addEventListener('mouseup', stopResize)
  e.preventDefault()
}
function onResize(e) {
  if (resizing === 'left') {
    leftPanelWidth.value = Math.min(maxLeftWidth, Math.max(minPanelWidth, e.clientX))
  } else if (resizing === 'right') {
    rightPanelWidth.value = Math.min(maxRightWidth, Math.max(minPanelWidth, window.innerWidth - e.clientX))
  }
}
function stopResize() {
  resizing = null
  document.removeEventListener('mousemove', onResize)
  document.removeEventListener('mouseup', stopResize)
}

function formatTime(ts) {
  if (!ts) return ''
  const d = new Date(ts * 1000)
  const now = new Date()
  if (d.toDateString() === now.toDateString()) {
    return d.toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  }
  return d.toLocaleDateString('zh-CN', { month: '2-digit', day: '2-digit' })
}

onMounted(() => {
  wb.connectWebSocket()
  // WebSocket 连接后自动接收 initial_state 消息，无需模拟数据
  wb.agentStatus = 1 // 默认上线
})

onUnmounted(() => {
  wb.disconnectWebSocket()
})
</script>

<style scoped>
.workbench-layout {
  display: flex;
  flex-direction: column;
  height: 100vh;
  background: var(--bg-page);
  color: var(--text-primary);
  font-family: 'Helvetica Neue', 'PingFang SC', 'Microsoft YaHei', sans-serif;
}

/* ===== 顶部导航 ===== */
.wb-header {
  height: 50px;
  display: flex;
  align-items: center;
  padding: 0 16px;
  flex-shrink: 0;
  background: var(--bg-white);
  border-bottom: 1px solid var(--border-light);
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.04);
}
.wb-header-left {
  display: flex;
  align-items: center;
  gap: 12px;
}
.wb-logo {
  font-weight: 600;
  font-size: 15px;
  color: var(--color-primary);
  letter-spacing: 1px;
}
.wb-agent-name {
  font-size: 12px;
  color: var(--text-secondary);
}
.wb-header-center {
  flex: 1;
  display: flex;
  justify-content: center;
}
.wb-header-right {
  display: flex;
  align-items: center;
  gap: 16px;
  font-size: 13px;
  color: var(--text-regular);
}

.serve-info {
  color: var(--text-secondary);
}
.serve-info b {
  color: var(--color-primary);
  font-weight: 600;
}
.queue-info {
  color: var(--color-warning);
}
.queue-info b {
  font-weight: 600;
}
.ws-indicator {
  font-size: 12px;
  color: var(--color-danger);
}
.ws-indicator.connected {
  color: var(--color-success);
}

/* ===== 主体三栏 ===== */
.wb-body {
  flex: 1;
  display: flex;
  overflow: hidden;
}

.wb-panel {
  display: flex;
  flex-direction: column;
  background: var(--bg-white);
}

.wb-session-list {
  flex-shrink: 0;
  border-right: 1px solid var(--border-light);
}

.wb-chat-area {
  flex: 1;
  min-width: 400px;
}

.wb-customer-info {
  flex-shrink: 0;
  border-left: 1px solid var(--border-light);
}

.wb-resizer {
  width: 2px;
  cursor: col-resize;
  background: transparent;
  flex-shrink: 0;
  transition: background 0.2s;
}
.wb-resizer:hover {
  background: var(--color-primary);
}

/* ===== Tab 切换 ===== */
.tab-bar {
  display: flex;
  border-bottom: 1px solid #ebeef5;
  margin-bottom: 8px;
  flex-shrink: 0;
}
.tab-item {
  flex: 1;
  text-align: center;
  padding: 10px 0;
  font-size: 13px;
  color: #909399;
  cursor: pointer;
  border-bottom: 2px solid transparent;
  transition: all 0.2s;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  user-select: none;
}
.tab-item:hover {
  color: #606266;
}
.tab-item.active {
  color: #409eff;
  border-bottom-color: #409eff;
  font-weight: 500;
}
.tab-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: 9px;
  font-size: 11px;
  font-weight: 600;
  color: #fff;
  background: #e6a23c;
}
.tab-badge-active {
  background: #409eff;
}
.tab-content {
  flex: 1;
  overflow-y: auto;
}
.tab-empty {
  text-align: center;
  color: #c0c4cc;
  font-size: 13px;
  padding: 30px 0;
}

/* ===== 面板头部 ===== */
.panel-header {
  height: 40px;
  padding: 0 12px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  border-bottom: 1px solid var(--border-light);
  font-size: 13px;
  font-weight: 500;
  flex-shrink: 0;
  color: var(--text-primary);
}

.panel-body {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  padding: 8px;
}

/* ===== 排队列表项 ===== */
.queue-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  cursor: pointer;
  border-radius: var(--radius-base);
  margin-bottom: 4px;
  background: #fdf6ec;
  border: 1px solid #faecd8;
  transition: background 0.2s;
}
.queue-item:hover {
  background: #faecd8;
}
.queue-item-info {
  flex: 1;
  min-width: 0;
}
.queue-name {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-primary);
}
.queue-wait {
  font-size: 11px;
  color: var(--color-warning);
  display: block;
  margin-top: 2px;
}

.queue-preview {
  font-size: 11px;
  color: var(--text-secondary);
  display: block;
  margin-top: 2px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* ===== 会话列表项 ===== */
.session-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 12px;
  cursor: pointer;
  border-radius: var(--radius-base);
  transition: all 0.2s;
  border: 1px solid transparent;
}
.session-item:hover {
  background: #f5f7fa;
}
.session-item.active {
  background: var(--color-primary-bg);
  border-color: #d9ecff;
}

.session-badge {
  flex-shrink: 0;
}

.session-info {
  flex: 1;
  min-width: 0;
}

.session-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 4px;
}

.session-name {
  font-size: 13px;
  font-weight: 500;
  color: var(--text-primary);
}

.session-time {
  font-size: 11px;
  color: var(--text-placeholder);
}

.session-preview {
  font-size: 12px;
  color: var(--text-secondary);
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* ===== 底部状态栏 ===== */
.wb-footer {
  height: 28px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 12px;
  color: var(--text-secondary);
  flex-shrink: 0;
  background: var(--bg-white);
  border-top: 1px solid var(--border-light);
}
</style>
