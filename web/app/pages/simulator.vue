<script setup lang="ts">
const config = useRuntimeConfig()
const deviceToken = ref('')
const connectionStatus = ref('未连接')
const sessionId = ref('')
const sessionPending = ref(false)
const sessionActive = ref(false)
const sharing = ref(false)
const statusMessage = ref('此页面可在 Windows 浏览器中模拟电视端，使用系统屏幕共享权限提供测试画面。')
const errorMessage = ref('')
const localVideo = ref<HTMLVideoElement | null>(null)
let socket: WebSocket | null = null
let peer: RTCPeerConnection | null = null
let localStream: MediaStream | null = null
let pendingCandidates: RTCIceCandidateInit[] = []

const sendSocket = (data: Record<string, any>) => {
  if (socket?.readyState !== WebSocket.OPEN) throw new Error('设备连接已断开')
  socket.send(JSON.stringify(data))
}
const sendSignal = (type: 'answer' | 'ice-candidate' | 'end', payload: Record<string, any>) => {
  if (!sessionId.value) return
  sendSocket({ type: 'webrtc.signal', session_id: sessionId.value, signal_type: type, payload })
}
const stopSharing = (notifyServer = true) => {
  if (notifyServer && peer && sessionActive.value && socket?.readyState === WebSocket.OPEN) {
    try { sendSignal('end', { reason: 'windows_simulator_stopped' }) } catch { /* 连接可能已经关闭 */ }
  }
  peer?.close()
  peer = null
  localStream?.getTracks().forEach(track => track.stop())
  localStream = null
  if (localVideo.value) localVideo.value.srcObject = null
  pendingCandidates = []
  sharing.value = false
}
const closeConnection = () => {
  stopSharing(false)
  socket?.close(1000, 'simulator stopped')
  socket = null
  sessionId.value = ''
  sessionPending.value = false
  sessionActive.value = false
  connectionStatus.value = '未连接'
}
const connectDevice = async () => {
  errorMessage.value = ''
  if (!deviceToken.value.trim()) {
    errorMessage.value = '请输入电视设备独立 Token。'
    return
  }
  if (socket && socket.readyState <= WebSocket.OPEN) return
  connectionStatus.value = '正在获取一次性连接凭证'
  try {
    const { websocket_ticket } = await $fetch<{ websocket_ticket: string }>('/api/v1/tv/simulator-ticket', {
      baseURL: config.public.apiBase,
      method: 'POST',
      headers: { Authorization: 'Bearer ' + deviceToken.value.trim() },
      body: {},
    })
    if (connectionStatus.value !== '正在获取一次性连接凭证') return
    const endpoint = new URL('/api/v1/ws', config.public.apiBase)
    endpoint.protocol = endpoint.protocol === 'https:' ? 'wss:' : 'ws:'
    endpoint.searchParams.set('ticket', websocket_ticket)
    const ws = new WebSocket(endpoint)
    socket = ws
    connectionStatus.value = '正在连接'
    ws.onopen = () => {
      if (socket !== ws) return
      connectionStatus.value = '已连接'
      statusMessage.value = '设备身份验证成功，等待网页端请求控制。'
    }
    ws.onmessage = (event) => {
      if (socket !== ws) return
      try {
        const message = JSON.parse(String(event.data))
        if (message.type === 'session.requested') {
          sessionId.value = message.session_id
          sessionPending.value = true
          sessionActive.value = false
          statusMessage.value = '收到远程控制请求。请在此页面明确批准或拒绝。'
        } else if (message.type === 'session.ended') {
          stopSharing(false)
          sessionId.value = ''
          sessionPending.value = false
          sessionActive.value = false
          statusMessage.value = '控制会话已结束，屏幕共享已停止。'
        } else if (message.type === 'remote.command') {
          sendSocket({ type: 'command.ack', command_id: message.command_id, status: 'simulated', at: new Date().toISOString() })
          statusMessage.value = '收到遥控指令：' + message.command + '（模拟回执）'
        } else if (message.type === 'webrtc.signal') {
          void handleSignal(message.signal_type, message.payload)
        } else {
          statusMessage.value = '服务端消息：' + message.type
        }
      } catch (error: any) {
        errorMessage.value = error?.message || '处理服务端消息失败'
      }
    }
    ws.onerror = () => {
      if (socket === ws) errorMessage.value = 'WebSocket 连接失败，请检查服务地址和设备 Token。'
    }
    ws.onclose = () => {
      if (socket !== ws) return
      stopSharing(false)
      socket = null
      sessionId.value = ''
      sessionPending.value = false
      sessionActive.value = false
      connectionStatus.value = '已断开'
      statusMessage.value = '设备连接已断开。'
    }
  } catch (error: any) {
    errorMessage.value = error?.data?.error || error?.message || '获取设备连接凭证失败'
    connectionStatus.value = '连接失败'
  }
}
const respondToSession = (approved: boolean) => {
  if (!sessionId.value) return
  try {
    sendSocket({ type: 'session.response', session_id: sessionId.value, approved })
    sessionPending.value = false
    sessionActive.value = approved
    statusMessage.value = approved ? '已批准本次控制。接下来可手动启动屏幕共享。' : '已拒绝本次控制请求。'
    if (!approved) sessionId.value = ''
  } catch (error: any) {
    errorMessage.value = error?.message || '发送授权结果失败'
  }
}
const startSharing = async () => {
  if (!sessionActive.value || socket?.readyState !== WebSocket.OPEN || sharing.value) return
  errorMessage.value = ''
  if (!navigator.mediaDevices?.getDisplayMedia) {
    errorMessage.value = '当前浏览器不支持屏幕共享，请使用最新版 Chrome 或 Edge。'
    return
  }
  try {
    const stream = await navigator.mediaDevices.getDisplayMedia({
      video: { frameRate: { ideal: 15, max: 20 } },
      audio: false,
    })
    if (!sessionActive.value || socket?.readyState !== WebSocket.OPEN) {
      stream.getTracks().forEach(track => track.stop())
      return
    }
    localStream = stream
    if (localVideo.value) {
      localVideo.value.srcObject = stream
      void localVideo.value.play().catch(() => undefined)
    }
    const iceConfig = await $fetch<{ ice_servers: RTCIceServer[] }>(
      '/api/v1/sessions/' + encodeURIComponent(sessionId.value) + '/ice-servers',
      { baseURL: config.public.apiBase, headers: { Authorization: 'Bearer ' + deviceToken.value.trim() } },
    )
    const connection = new RTCPeerConnection({ iceServers: iceConfig.ice_servers })
    peer = connection
    stream.getTracks().forEach(track => connection.addTrack(track, stream))
    connection.onicecandidate = (event) => {
      if (!event.candidate || peer !== connection) return
      try { sendSignal('ice-candidate', event.candidate.toJSON()) } catch (error: any) {
        errorMessage.value = error?.message || '发送 ICE 候选地址失败'
      }
    }
    connection.onconnectionstatechange = () => {
      statusMessage.value = 'WebRTC 连接状态：' + connection.connectionState
    }
    const updateConnectionPath = async () => {
      const stats = await connection.getStats()
      let selectedPairId: string | undefined
      const candidatePairs: any[] = []
      stats.forEach((item: any) => {
        if (item.type === 'transport' && item.selectedCandidatePairId) selectedPairId = item.selectedCandidatePairId
        if (item.type === 'candidate-pair' && item.state === 'succeeded') candidatePairs.push(item)
      })
      const pair = (selectedPairId ? stats.get(selectedPairId) : undefined)
        ?? candidatePairs.find((item: any) => item.selected)
        ?? candidatePairs.find((item: any) => item.nominated)
      if (!pair) return
      const localCandidate = stats.get(pair.localCandidateId) as any
      if (!localCandidate) {
        statusMessage.value = 'ICE 已连接，但暂时无法识别实际传输路径。'
        return
      }
      statusMessage.value = localCandidate.candidateType === 'relay'
        ? 'ICE 已建立：当前通过 TURN 中继传输画面。'
        : 'ICE 已建立：当前使用 P2P 直连传输画面。'
    }
    connection.oniceconnectionstatechange = () => {
      if (connection.iceConnectionState === 'connected' || connection.iceConnectionState === 'completed') {
        void updateConnectionPath()
      } else if (connection.iceConnectionState === 'disconnected') {
        statusMessage.value = 'ICE 网络暂时中断，正在等待网络恢复。'
      } else if (connection.iceConnectionState === 'failed') {
        errorMessage.value = 'ICE 连接失败。请检查 TURN 服务、域名解析和防火墙端口。'
      }
    }
    stream.getVideoTracks()[0]?.addEventListener('ended', () => stopSharing())
    sharing.value = true
    statusMessage.value = '本机屏幕已授权共享，等待网页控制端发起视频连接。'
  } catch (error: any) {
    stopSharing(false)
    if (error?.name === 'NotAllowedError') statusMessage.value = '你取消了屏幕共享授权，未采集画面。'
    else errorMessage.value = error?.message || '启动屏幕共享失败'
  }
}
const handleSignal = async (type: string, payload: any) => {
  if (type === 'end') {
    stopSharing(false)
    statusMessage.value = '网页端已结束实时画面连接。'
    return
  }
  if (!peer || !sharing.value) {
    statusMessage.value = '收到视频连接请求，但尚未在本机启动屏幕共享。'
    return
  }
  try {
    if (type === 'offer') {
      await peer.setRemoteDescription(new RTCSessionDescription(payload))
      for (const candidate of pendingCandidates) await peer.addIceCandidate(new RTCIceCandidate(candidate))
      pendingCandidates = []
      const answer = await peer.createAnswer()
      await peer.setLocalDescription(answer)
      sendSignal('answer', { type: answer.type, sdp: answer.sdp || '' })
      statusMessage.value = '已返回视频协商应答，正在建立 P2P 连接。'
    } else if (type === 'ice-candidate') {
      const candidate = payload as RTCIceCandidateInit
      if (peer.remoteDescription) await peer.addIceCandidate(new RTCIceCandidate(candidate))
      else pendingCandidates.push(candidate)
    }
  } catch (error: any) {
    errorMessage.value = error?.message || 'WebRTC 信令处理失败'
  }
}
const stopSession = () => {
  stopSharing()
  if (sessionId.value && socket?.readyState === WebSocket.OPEN) {
    try { sendSocket({ type: 'session.response', session_id: sessionId.value, approved: false }) } catch { /* 忽略断线 */ }
  }
  sessionId.value = ''
  sessionPending.value = false
  sessionActive.value = false
}
onUnmounted(closeConnection)
</script>

<template>
  <main class="simulator">
    <header><a href="/">TCL Remote Care</a><span>Windows 虚拟电视</span></header>
    <section class="intro">
      <p class="eyebrow">WINDOWS TV SIMULATOR</p>
      <h1>用浏览器模拟一台电视</h1>
      <p>无需实体电视。通过设备 Token 连接服务端，在 Windows 浏览器中批准控制请求，并使用浏览器屏幕共享模拟电视画面。</p>
    </section>
    <section class="panel">
      <h2>设备连接</h2>
      <label for="device-token">电视设备独立 Token</label>
      <input id="device-token" v-model="deviceToken" type="password" autocomplete="off" placeholder="粘贴电视注册成功后返回的 device_token">
      <div class="actions">
        <button :disabled="['正在获取一次性连接凭证', '正在连接', '已连接'].includes(connectionStatus)" @click="connectDevice">连接模拟电视</button>
        <button class="secondary" :disabled="['未连接', '已断开'].includes(connectionStatus)" @click="closeConnection">断开连接</button>
        <span class="status">{{ connectionStatus }}</span>
      </div>
      <p class="hint">浏览器先用设备 Token 换取 60 秒有效、只能使用一次的 WebSocket 凭证。原始 Token 不会通过 WebSocket URL 发送，也不会写入本地存储。</p>
    </section>
    <p v-if="errorMessage" class="error">{{ errorMessage }}</p>
    <section class="panel">
      <div class="section-title"><h2>电视端授权</h2><span class="status">{{ sessionActive ? '已授权' : sessionPending ? '等待确认' : '无活动会话' }}</span></div>
      <p>{{ statusMessage }}</p>
      <div v-if="sessionPending" class="actions">
        <button @click="respondToSession(true)">允许本次远程控制</button>
        <button class="danger" @click="respondToSession(false)">拒绝</button>
      </div>
      <div v-else-if="sessionActive" class="actions">
        <button :disabled="sharing" @click="startSharing">开始共享 Windows 屏幕</button>
        <button class="secondary" :disabled="!sharing" @click="stopSharing()">停止共享</button>
        <button class="danger" @click="stopSession">结束控制会话</button>
      </div>
      <video ref="localVideo" autoplay muted playsinline />
      <p class="hint">屏幕共享必须由当前电脑用户主动授权。选择整个屏幕、窗口或浏览器标签页均可。该页面模拟的是测试环境，不会控制真实电视。</p>
    </section>
    <footer>此模拟器用于验证 WebSocket 授权、WebRTC SDP/ICE 协商和视频接收链路。真实 Android TV 仍需使用系统 MediaProjection 授权。</footer>
  </main>
</template>

<style scoped>
.simulator{width:min(900px,calc(100% - 36px));min-height:100vh;margin:auto;color:#f4f6fb;font-family:Inter,"Segoe UI",sans-serif}header{height:72px;display:flex;align-items:center;justify-content:space-between;border-bottom:1px solid #2a3241;color:#9ca9bb;font-size:13px}header a{color:#fff;text-decoration:none;font-weight:700}.intro{padding:52px 0 30px}.eyebrow{color:#91a8e8;font-size:11px;letter-spacing:.18em}h1{margin:10px 0;font-size:clamp(30px,5vw,46px);letter-spacing:-.05em}.intro>p:last-child,.panel>p,.hint,footer{color:#9aa6b8;line-height:1.7}.panel{margin:16px 0;padding:22px;background:#121722;border:1px solid #2a3241;border-radius:12px}.panel h2{margin:0 0 16px;font-size:18px}.panel label{display:block;margin-bottom:8px;color:#cbd3df;font-size:13px}.panel input{width:100%;padding:13px;border:1px solid #394357;border-radius:8px;background:#0b1018;color:white;font:inherit}.actions{display:flex;align-items:center;gap:10px;flex-wrap:wrap;margin-top:14px}button{padding:12px 16px;border:0;border-radius:8px;background:#819cf0;color:#111827;font-weight:700;cursor:pointer}button:disabled{opacity:.4;cursor:not-allowed}.secondary{background:#303a4c;color:#e3eaf5}.danger{background:#66343b;color:#ffe0e3}.status{padding:6px 10px;border-radius:20px;background:#263246;color:#b8c8ed;font-size:12px}.hint{font-size:12px}.section-title{display:flex;justify-content:space-between;align-items:center}.section-title h2{margin:0}.panel video{display:block;width:100%;max-height:420px;aspect-ratio:16/9;object-fit:contain;background:#05080d;border-radius:8px;margin-top:18px}.error{padding:12px;background:#3c2025;border-radius:8px;color:#ffb7be}footer{padding:30px 0 44px;font-size:12px}@media(max-width:560px){.panel{padding:16px}.intro{padding-top:36px}}
</style>
