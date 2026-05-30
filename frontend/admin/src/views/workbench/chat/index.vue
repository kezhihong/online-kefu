<template>
  <div class="chat-workspace">
    <!-- 无会话选中时 -->
    <div v-if="!wb.activeSession" class="chat-empty">
      <el-empty description="请选择左侧会话开始沟通" :image-size="100" />
    </div>

    <!-- 有会话时 -->
    <template v-else>
      <!-- 聊天头部 -->
      <div class="chat-header">
        <div class="chat-visitor-info">
          <el-avatar :size="32" :src="wb.activeSession.visitorAvatar">{{ wb.activeSession.visitorName[0] }}</el-avatar>
          <div>
            <div class="chat-visitor-name">{{ wb.activeSession.visitorName }}</div>
            <div class="chat-session-meta">
              会话 {{ wb.activeSession.id }}
              · {{ wb.activeSession.channel === 0 ? 'H5' : 'PC' }}
            </div>
          </div>
        </div>
        <div class="chat-header-actions">
          <el-button size="small" link @click="wb.closeSession(wb.activeSession.id)">
            <el-icon><Close /></el-icon>
          </el-button>
        </div>
      </div>

      <!-- 消息列表 -->
      <div class="chat-messages" ref="msgContainer">
        <div v-if="wb.activeMessages.length === 0" class="msg-empty-hint">
          会话已建立，开始沟通吧
        </div>
        <div
          v-for="msg in wb.activeMessages"
          :key="msg.msgId"
          :class="['msg-row', msg.fromType === 2 ? 'msg-self' : 'msg-other']"
        >
          <el-avatar v-if="msg.fromType === 1" :size="30" style="flex-shrink: 0;">
            {{ wb.activeSession.visitorName[0] }}
          </el-avatar>
          <div :class="['msg-bubble', msg.fromType === 2 ? 'bubble-self' : 'bubble-other']">
            <!-- 文本消息 -->
            <div v-if="msg.type === 1" class="msg-text">{{ msg.content?.text || msg.content }}</div>
            <!-- 图片消息 -->
            <el-image
              v-else-if="msg.type === 2"
              :src="msg.content?.url"
              style="max-width: 240px; border-radius: 4px;"
              fit="contain"
              :preview-src-list="[msg.content?.url]"
            />
            <!-- 文件消息 -->
            <div v-else-if="msg.type === 5" class="msg-file">
              <el-icon><Document /></el-icon>
              <span>{{ msg.content?.file_name || '文件' }}</span>
            </div>
            <!-- 其他类型 -->
            <div v-else class="msg-text">[{{ msgTypeLabel(msg.type) }}]</div>

            <div class="msg-time">{{ formatMsgTime(msg.sendTime) }}</div>
          </div>
          <el-avatar v-if="msg.fromType === 2" :size="30" :src="auth.avatar" style="flex-shrink: 0;">
            {{ auth.name[0] }}
          </el-avatar>
        </div>
      </div>

      <!-- 快捷回复栏 -->
      <div class="quick-reply-bar" v-if="quickReplies.length > 0">
        <el-button
          v-for="qr in quickReplies"
          :key="qr.id"
          size="small"
          round
          @click="insertQuickReply(qr)"
        >{{ qr.title }}</el-button>
      </div>

      <!-- 输入区域 -->
      <div class="chat-input-area">
        <div class="input-toolbar">
          <el-upload
            :show-file-list="false"
            :before-upload="handleImageUpload"
            accept="image/*"
          >
            <el-button link><el-icon :size="18"><Picture /></el-icon></el-button>
          </el-upload>
          <el-upload
            :show-file-list="false"
            :before-upload="handleFileUpload"
          >
            <el-button link><el-icon :size="18"><Folder /></el-icon></el-button>
          </el-upload>
        </div>
        <div class="input-wrapper">
          <el-input
            v-model="inputText"
            type="textarea"
            :rows="3"
            placeholder="输入消息，Ctrl+Enter 发送"
            resize="none"
            @keydown.enter.ctrl="sendTextMessage"
          />
        </div>
        <div class="input-footer">
          <span class="input-hint">Ctrl+Enter 发送</span>
          <el-button type="primary" size="small" :disabled="!inputText.trim()" @click="sendTextMessage">
            发送 (S)
          </el-button>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, watch, nextTick, onMounted } from 'vue'
import { Close, Picture, Folder, Document } from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'
import { useWorkbenchStore } from '@/stores/workbench'

const auth = useAuthStore()
const wb = useWorkbenchStore()

const msgContainer = ref(null)
const inputText = ref('')

// 快捷回复（模拟数据，后续从接口获取）
const quickReplies = ref([
  { id: 1, title: '您好，请问有什么可以帮您？', content: '您好，请问有什么可以帮您？' },
  { id: 2, title: '请稍候，我帮您查询一下', content: '请稍候，我帮您查询一下' },
  { id: 3, title: '感谢您的咨询，祝您生活愉快！', content: '感谢您的咨询，祝您生活愉快！' },
  { id: 4, title: '非常抱歉给您带来不便', content: '非常抱歉给您带来不便' },
])

// 滚动到底部
function scrollToBottom() {
  nextTick(() => {
    if (msgContainer.value) {
      msgContainer.value.scrollTop = msgContainer.value.scrollHeight
    }
  })
}

watch(() => wb.activeMessages.length, scrollToBottom)
watch(() => wb.activeSessionId, () => { inputText.value = ''; scrollToBottom() })

function sendTextMessage() {
  const text = inputText.value.trim()
  if (!text) return
  // 通过 WebSocket 发送，后端会回显消息（带服务端 msg_id），
  // 由 handleNewMessage 统一添加到消息列表，避免乐观更新导致重复。
  wb.sendMessage(wb.activeSession.id, { text })
  inputText.value = ''
}

function insertQuickReply(qr) {
  inputText.value = qr.content
}

function msgTypeLabel(type) {
  return { 2: '图片', 3: '语音', 4: '视频', 5: '文件', 6: '富文本' }[type] || '消息'
}

function formatMsgTime(ts) {
  if (!ts) return ''
  return new Date(ts * 1000).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
}

function handleImageUpload(file) {
  // TODO: upload to OSS and send as image message
  console.log('Image upload:', file.name)
  return false
}

function handleFileUpload(file) {
  // TODO: upload file and send
  console.log('File upload:', file.name)
  return false
}

onMounted(() => {
  // 消息由 WebSocket 实时推送，无需模拟数据
  scrollToBottom()
})
</script>

<style scoped>
.chat-workspace {
  display: flex;
  flex-direction: column;
  height: 100%;
  background: var(--bg-page);
}

.chat-empty {
  flex: 1;
  display: flex;
  align-items: center;
  justify-content: center;
}

/* ===== 聊天头部 ===== */
.chat-header {
  height: 52px;
  padding: 0 16px;
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-shrink: 0;
  background: var(--bg-white);
  border-bottom: 1px solid var(--border-light);
}

.chat-visitor-info {
  display: flex;
  align-items: center;
  gap: 10px;
}

.chat-visitor-name {
  font-size: 14px;
  font-weight: 500;
  color: var(--text-primary);
}

.chat-session-meta {
  font-size: 12px;
  color: var(--text-secondary);
  margin-top: 2px;
}

.chat-header-actions {
  display: flex;
  align-items: center;
}

/* ===== 消息列表 ===== */
.chat-messages {
  flex: 1;
  overflow-y: auto;
  padding: 20px 20px;
  display: flex;
  flex-direction: column;
  gap: 16px;
  background: var(--bg-page);
}

.msg-empty-hint {
  text-align: center;
  color: var(--text-secondary);
  font-size: 13px;
  margin-top: 40px;
}

.msg-row {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  max-width: 75%;
}

.msg-self {
  align-self: flex-end;
  flex-direction: row-reverse;
}

.msg-other {
  align-self: flex-start;
}

/* ===== 消息气泡 ===== */
.msg-bubble {
  padding: 10px 14px;
  border-radius: 10px;
  position: relative;
}

.bubble-self {
  background: linear-gradient(135deg, var(--color-primary) 0%, var(--color-primary-dark) 100%);
  color: #fff;
  border-bottom-right-radius: 4px;
  box-shadow: 0 2px 8px rgba(74, 144, 217, 0.25);
}

.bubble-other {
  background: var(--bg-white);
  color: var(--text-primary);
  border-bottom-left-radius: 4px;
  box-shadow: 0 1px 4px rgba(0, 0, 0, 0.06);
}

.msg-text {
  font-size: 14px;
  line-height: 1.6;
  word-break: break-word;
}

.msg-time {
  font-size: 11px;
  margin-top: 4px;
  opacity: 0.7;
  text-align: right;
}

.msg-file {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 13px;
}

/* ===== 快捷回复 ===== */
.quick-reply-bar {
  padding: 8px 12px;
  display: flex;
  gap: 6px;
  flex-wrap: wrap;
  flex-shrink: 0;
  background: var(--bg-white);
  border-top: 1px solid var(--border-light);
}

/* ===== 输入区域 ===== */
.chat-input-area {
  flex-shrink: 0;
  background: var(--bg-white);
  border-top: 1px solid var(--border-light);
}

.input-toolbar {
  padding: 6px 12px 0;
  display: flex;
  gap: 4px;
}

.input-wrapper {
  padding: 0 12px;
}

.input-wrapper :deep(.el-textarea__inner) {
  border: none;
  box-shadow: none;
  padding: 8px 0;
  font-size: 14px;
  resize: none;
  background: transparent;
}

.input-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
  padding: 0 12px 10px;
}

.input-hint {
  font-size: 12px;
  color: var(--text-placeholder);
}
</style>
