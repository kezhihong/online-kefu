import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { useAuthStore } from '@/stores/auth'
import api from '@/api'

/**
 * 坐席工作台 Store
 * 管理坐席状态、会话列表、消息、WebSocket 连接
 */
export const useWorkbenchStore = defineStore('workbench', () => {
  const auth = useAuthStore()

  // ============ 坐席状态 ============
  const agentStatus = ref(0) // 0=离线, 1=在线, 2=忙碌, 3=小休
  const currentServe = ref(0)
  const maxServe = ref(5)
  const wsConnected = ref(false)

  // ============ 会话 ============
  const sessions = ref([])           // 所有会话（进行中 + 排队）
  const activeSessionId = ref(null)  // 当前选中的会话
  const queueCount = ref(0)          // 排队人数
  const sessionVersion = ref(0)      // 当前已同步的版本号，用于 VT 增量同步

  const activeSession = computed(() =>
    sessions.value.find(s => s.session_id === activeSessionId.value) || null
  )

  // ============ 消息 ============
  const messages = ref({})  // { [sessionId]: Message[] }

  const activeMessages = computed(() => {
    if (!activeSessionId.value) return []
    return messages.value[activeSessionId.value] || []
  })

  // ============ 未读计数 ============
  const unreadCount = computed(() => {
    let count = 0
    sessions.value.forEach(s => {
      if (s.session_id !== activeSessionId.value && s.unread > 0) {
        count += s.unread
      }
    })
    return count
  })

  // ============ WebSocket ============
  let ws = null
  let reconnectTimer = null
  let heartbeatTimer = null

  function connectWebSocket() {
    if (!auth.token) return

    const protocol = location.protocol === 'https:' ? 'wss:' : 'ws:'
    const url = `${protocol}//${location.host}/api/v1/ws?token=${auth.token}&staff_id=${auth.staffId}`

    ws = new WebSocket(url)

    ws.onopen = () => {
      wsConnected.value = true
      console.log('[Workbench] WebSocket connected')
      startHeartbeat()
      // HTTP API 兜底加载（WebSocket initial_state 也会推送）
      fetchSessions()
    }

    ws.onmessage = (event) => {
      try {
        const msg = JSON.parse(event.data)
        handleWSMessage(msg)
      } catch (e) {
        console.error('[Workbench] Invalid message:', e)
      }
    }

    ws.onclose = () => {
      wsConnected.value = false
      stopHeartbeat()
      scheduleReconnect()
    }

    ws.onerror = (err) => {
      console.error('[Workbench] WebSocket error:', err)
    }
  }

  function handleWSMessage(msg) {
    switch (msg.type) {
      case 'initial_state':
        handleInitialState(msg.data)
        break
      case 'new_session':
        handleNewSession(msg.data)
        break
      case 'session_accepted':
        handleSessionAccepted(msg.data)
        break
      case 'message':
      case 'new_message':
        handleNewMessage(msg.data)
        break
      case 'session_closed':
        handleSessionClosed(msg.data)
        break
      case 'queue_update':
        handleQueueUpdate(msg.data)
        break
      case 'agent_status':
        agentStatus.value = msg.data.status || 0
        currentServe.value = msg.data.current_serve || 0
        break
      case 'heartbeat_ack':
        break
    }
  }

  // 通用：将会话数据 upsert 到列表
  function upsertSession(data) {
    console.log("update",data.status)
    const existing = sessions.value.find(s => s.session_id === data.session_id)
    const sessionData = {
      id: data.session_id,
      session_id: data.session_id,
      visitorId: data.visitor_id,
      visitorName: data.visitor_name || '访客',
      visitorAvatar: data.visitor_avatar || '',
      status: data.status ?? 0,
      channel: data.channel || 0,
      staffId: data.staff_id || 0,
      queuePosition: data.queue_position ?? 0,
      lastMessage: data.last_message || '',
      lastMessageTime: data.last_message_time || 0,
      unread: existing ? existing.unread : 0
    }
    if (existing) {
      Object.assign(existing, sessionData)
    } else {
      sessions.value.unshift(sessionData)
      if (!messages.value[data.session_id]) {
        messages.value[data.session_id] = []
      }
    }
  }

  function handleInitialState(data) {
    // 坐席上线通知：通过 HTTP sessions 接口统一加载（不处理内联 queue/active）
    // 首次连接 version=0 触发全量加载
    fetchSessions(data.version || 0)
  }

  function handleNewSession(data) {
    upsertSession(data)
  }

  function handleSessionAccepted(data) {
    // 会话被接起（可能是自己或其他坐席）
    upsertSession({ ...data, status: 1 })
    // 从排队列表移除会在 queue_update 中处理
  }

  function handleQueueUpdate(data) {
    // 新版 queue_update 仅携带 {action:"refresh"}，通知前端重新拉取 HTTP API
    // 旧版兼容：携带 sessions 数组和 count
    if (data.action === 'refresh' || (!data.sessions && !data.count)) {
      fetchSessions()
      return
    }

    // 旧版兼容：处理携带完整排队列表的 queue_update
    const queueList = data.sessions || []
    const queueIds = new Set(queueList.map(s => s.session_id))
    queueCount.value = data.count || queueList.length

    // 更新/添加排队会话
    queueList.forEach(s => {
      upsertSession({ ...s, status: 0 })
    })

    // 移除不在排队列表中且状态为 0 的会话（已被接起或结束）
    sessions.value = sessions.value.filter(s => {
      if (s.status === 0 && !queueIds.has(s.session_id)) {
        // 同时清理消息
        delete messages.value[s.session_id]
        return false
      }
      return true
    })

    // 更新当前服务数
    currentServe.value = sessions.value.filter(s => s.status === 1).length
  }

  function handleNewMessage(data) {
    const { session_id: sessionId } = data
    if (!messages.value[sessionId]) {
      messages.value[sessionId] = []
    }
    messages.value[sessionId].push({
      msgId: data.msg_id,
      sessionId: data.session_id,
      type: data.msg_type || 1,
      fromType: data.from_type || 1, // 1=客户, 2=坐席
      fromId: data.from_id || '',
      fromName: data.from_name || '',
      content: data.content || {},
      sendTime: data.send_time || 0,
      status: data.status || 2
    })

    // 更新会话预览
    const session = sessions.value.find(s => s.session_id === sessionId)
    if (session) {
      const text = typeof data.content === 'string' ? data.content : (data.content?.text || '[消息]')
      session.lastMessage = text
      session.lastMessageTime = data.send_time || 0
      if (session.session_id !== activeSessionId.value) {
        session.unread = (session.unread || 0) + 1
      }
      // 排到列表顶部
      const idx = sessions.value.indexOf(session)
      if (idx > 0) {
        sessions.value.splice(idx, 1)
        sessions.value.unshift(session)
      }
    }
  }

  function handleSessionClosed(data) {
    const sid = data.session_id
    sessions.value = sessions.value.filter(s => s.session_id !== sid)
    delete messages.value[sid]
    if (activeSessionId.value === sid) {
      activeSessionId.value = sessions.value.length > 0 ? sessions.value[0].session_id : null
    }
    currentServe.value = sessions.value.filter(s => s.status === 1).length
  }

  function sendMessage(sessionId, content) {
    if (!ws || ws.readyState !== WebSocket.OPEN) return
    ws.send(JSON.stringify({
      type: 'message',
      data: {
        session_id: sessionId,
        content: content,
        msg_type: 1,
        from_type: 2,
        from_id: String(auth.staffId),
        from_name: auth.name,
        send_time: Math.floor(Date.now() / 1000)
      }
    }))
  }

  function startHeartbeat() {
    heartbeatTimer = setInterval(() => {
      if (ws && ws.readyState === WebSocket.OPEN) {
        ws.send(JSON.stringify({ type: 'heartbeat' }))
      }
    }, 15000)
  }

  function stopHeartbeat() {
    if (heartbeatTimer) {
      clearInterval(heartbeatTimer)
      heartbeatTimer = null
    }
  }

  function scheduleReconnect() {
    if (reconnectTimer) return
    reconnectTimer = setTimeout(() => {
      reconnectTimer = null
      connectWebSocket()
    }, 3000)
  }

  function disconnectWebSocket() {
    stopHeartbeat()
    if (reconnectTimer) {
      clearTimeout(reconnectTimer)
      reconnectTimer = null
    }
    if (ws) {
      ws.close()
      ws = null
    }
    wsConnected.value = false
  }

  // ============ HTTP API ============
  async function fetchSessions(sinceVersion) {
    try {
      const since = sinceVersion || 0
      const url = since > 0 ? `/sessions?since=${since}` : '/sessions'
      const res = await api.get(url)
      if (res.code === 0 && res.data) {
        const queue = res.data.queue || []
        const active = res.data.active || []
        if (since > 0 && res.data.version) {
          // VT 增量模式：合并变更到现有列表
          queue.forEach(s => upsertSession({ ...s, status: 0 }))
          active.forEach(s => upsertSession({ ...s, status: 1 }))
          // 清理已关闭的会话（增量不返回的已结束/已接起会话会通过 queue_update 自然淘汰）
          sessionVersion.value = res.data.version
          console.log('[Workbench] VT incremental:', queue.length, 'queued,', active.length, 'active, version', res.data.version)
        } else {
          // 全量模式（首次加载或兜底）
          sessions.value = []
          queue.forEach(s => upsertSession({ ...s, status: 0 }))
          active.forEach(s => upsertSession({ ...s, status: 1 }))
          sessionVersion.value = res.data.version || 0
          console.log('[Workbench] Loaded sessions via API (full):', queue.length, 'queued,', active.length, 'active, version', sessionVersion.value)
        }
        currentServe.value = active.length
        queueCount.value = queue.length
      }
    } catch (e) {
      console.error('[Workbench] Failed to fetch sessions:', e)
    }
  }

  async function fetchMessages(sessionId) {
    try {
      const res = await api.get(`/sessions/${sessionId}/messages?page=1&page_size=200`)
      if (res.code === 0 && res.data && res.data.list) {
        // 将后端 MessageInfo 映射为前端消息格式
        const list = res.data.list.map(msg => ({
          msgId: msg.msg_id,
          sessionId: msg.session_id,
          type: msg.type || 1,
          fromType: msg.from_type || 1,
          fromId: msg.from_id || '',
          fromName: msg.from_name || '',
          content: parseContent(msg.content, msg.type),
          sendTime: msg.send_time || 0,
          status: msg.status || 2
        }))
        messages.value[sessionId] = list
        console.log('[Workbench] Loaded', list.length, 'messages for session', sessionId)
      }
    } catch (e) {
      console.error('[Workbench] Failed to fetch messages:', e)
    }
  }

  // parseContent 将后端 JSON content 字符串解析为前端对象格式
  function parseContent(content, type) {
    if (!content) return { text: '' }
    try {
      const obj = typeof content === 'string' ? JSON.parse(content) : content
      return obj
    } catch {
      // 纯文本字符串
      return { text: String(content) }
    }
  }

  // ============ 坐席操作 ============
  function setAgentStatus(status) {
    agentStatus.value = status
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: 'status_change',
        data: { status }
      }))
    }
  }

  function selectSession(sessionId) {
    activeSessionId.value = sessionId
    const session = sessions.value.find(s => s.session_id === sessionId)
    if (session) {
      session.unread = 0
    }
    // 如果该会话消息尚未加载，从后端拉取历史记录
    if (!messages.value[sessionId] || messages.value[sessionId].length === 0) {
      fetchMessages(sessionId)
    }
  }

  function acceptSession(sessionId) {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: 'accept_session',
        data: { session_id: sessionId }
      }))
    } else {
      // HTTP 后备方案：WebSocket 断开时通过 HTTP 接起
      api.post(`/sessions/${sessionId}/accept`, { session_id: sessionId, staff_id: auth.staffId })
        .then(res => {
          if (res.code === 0 && res.data) {
            handleSessionAccepted(res.data)
          }
        })
        .catch(e => console.error('[Workbench] HTTP accept failed:', e))
    }
  }

  function closeSession(sessionId) {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: 'close_session',
        data: { session_id: sessionId }
      }))
    }
  }

  function transferSession(sessionId, targetStaffId) {
    if (ws && ws.readyState === WebSocket.OPEN) {
      ws.send(JSON.stringify({
        type: 'transfer_session',
        data: { session_id: sessionId, target_staff_id: targetStaffId }
      }))
    }
  }

  return {
    // 状态
    agentStatus, currentServe, maxServe, wsConnected,
    // 会话
    sessions, activeSessionId, queueCount, sessionVersion, activeSession,
    // 消息
    messages, activeMessages, unreadCount,
    // 操作
    connectWebSocket, disconnectWebSocket,
    fetchSessions, fetchMessages,
    setAgentStatus, selectSession,
    acceptSession, closeSession, transferSession,
    sendMessage
  }
})
