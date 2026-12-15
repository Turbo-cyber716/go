<script setup lang="ts">
const config = useRuntimeConfig()
const token = ref('')
const code = ref('')
const devices = ref<any[]>([])
const selectedId = ref<number | null>(null)
const loading = ref(false)
const sending = ref(false)
const message = ref('')
const errorMessage = ref('')
const lastCommand = ref('')
const sessionStatus = ref('none')
const sessionId = ref('')
const remoteVideo = ref<HTMLVideoElement | null>(null)
const viewing = ref(false)
let sessionRefreshTimer: ReturnType<typeof setInterval> | undefined
let deviceRefreshTimer: ReturnType<typeof setInterval> | undefined
let refreshingDevices = false
let rtcPeer: RTCPeerConnection | null = null
let signalPollTimer: ReturnType<typeof setInterval> | undefined
let signalCursor = 0
let signalPolling = false
let offerSent = false
let pendingLocalCandidates: RTCIceCandidateInit[] = []
let pendingRemoteCandidates: RTCIceCandidateInit[] = []
let iceRestartAttempts = 0

const headers = computed(() => ({ Authorization: `Bearer ${token.value}` }))
const selectedDevice = computed(() => devices.value.find(device => device.id === selectedId.value) || null)
watch(selectedId, () => { sessionStatus.value = 'none'; sessionId.value = ''; void loadControlSession() })
watch(sessionStatus, (status) => { if (status !== 'active' && viewing.value) void stopLiveView(false) })
const loadDevices = async (silent = false) => {
  if (!token.value || refreshingDevices) return
  refreshingDevices = true
  if (!silent) loading.value = true
  if (!silent) errorMessage.value = ''
  try {
    const result = await $fetch<{ items: any[] }>('/api/v1/devices', { baseURL: config.public.apiBase, headers: headers.value })
    devices.value = result.items
    if (!devices.value.some(device => device.id === selectedId.value)) selectedId.value = devices.value[0]?.id ?? null
  } catch (error: any) {
    if (!silent) errorMessage.value = error?.data?.error || '设备列表加载失败'
  } finally {
    refreshingDevices = false
    if (!silent) loading.value = false
  }
}
const bindDevice = async () => {
  message.value = ''; errorMessage.value = ''
  try {
    await $fetch('/api/v1/devices/pair', { baseURL: config.public.apiBase, method: 'POST', headers: headers.value, body: { code: code.value.trim() } })
    code.value = ''; message.value = '绑定成功。'; await loadDevices()
  } catch (error: any) { errorMessage.value = error?.data?.error || '绑定失败，请检查配对码是否有效。' }
}
const unpairDevice = async (device: any) => {
  if (!window.confirm(`确定解除绑定“${device.device_name}”吗？如果这是最后一个绑定账号，设备凭证也会被撤销。`)) return
  errorMessage.value = ''
  message.value = ''
  try {
    const result = await $fetch<{ unpaired: boolean; credential_revoked: boolean }>(`/api/v1/devices/${device.id}`, {
      baseURL: config.public.apiBase, method: 'DELETE', headers: headers.value,
    })
    message.value = result.credential_revoked ? '已解除绑定，设备凭证已撤销。' : '已解除当前账号绑定。'
    await loadDevices()
  } catch (error: any) {
    errorMessage.value = error?.data?.error || '解除绑定失败'
  }
}
const loadControlSession = async () => {
  if (!token.value || !selectedDevice.value) { sessionStatus.value = 'none'; sessionId.value = ''; return }
  try {
    const result = await $fetch<{ session: { id: string; status: string } | null }>('/api/v1/devices/' + selectedDevice.value.id + '/session', { baseURL: config.public.apiBase, headers: headers.value })
    sessionId.value = result.session?.id || ''
    sessionStatus.value = result.session?.status || 'none'
  } catch { /* transient polling error */ }
}
const requestControlSession = async () => {
  if (!selectedDevice.value || selectedDevice.value.status !== 'online') return
  errorMessage.value = ''; message.value = ''
  try {
    const result = await $fetch<{ session_id: string; status: string }>('/api/v1/devices/' + selectedDevice.value.id + '/sessions', { baseURL: config.public.apiBase, method: 'POST', headers: headers.value, body: {} })
    sessionId.value = result.session_id; sessionStatus.value = result.status
    message.value = '已向电视发送授权请求，请在电视屏幕上确认。'
  } catch (error: any) { errorMessage.value = error?.data?.error || '发起控制会话失败' }
}
const endControlSession = async () => {
  if (!sessionId.value) return
  try {
    await $fetch('/api/v1/sessions/' + sessionId.value + '/end', { baseURL: config.public.apiBase, method: 'POST', headers: headers.value, body: {} })
    sessionStatus.value = 'ended'; message.value = '远程控制会话已结束。'
  } catch (error: any) { errorMessage.value = error?.data?.error || '结束会话失败' }
}
const sendWebRTCSignal = async (type: 'offer' | 'ice-candidate' | 'end', payload: Record<string, any>) => {
  if (!sessionId.value) throw new Error('控制会话不存在')
  await $fetch('/api/v1/sessions/' + sessionId.value + '/signals', {
    baseURL: config.public.apiBase,
    method: 'POST',
    headers: headers.value,
    body: { type, payload },
  })
}
const stopLiveView = async (notifyTV = true) => {
  if (notifyTV && rtcPeer && sessionStatus.value === 'active') {
    try { await sendWebRTCSignal('end', { reason: 'web_user_stopped' }) } catch { /* session may already be closed */ }
  }
  if (signalPollTimer) clearInterval(signalPollTimer)
  signalPollTimer = undefined
  rtcPeer?.close()
  rtcPeer = null
  if (remoteVideo.value) remoteVideo.value.srcObject = null
  viewing.value = false
  offerSent = false
  pendingLocalCandidates = []
  pendingRemoteCandidates = []
}
const pollWebRTCSignals = async () => {
  if (!rtcPeer || signalPolling || !sessionId.value) return
  signalPolling = true
  try {
    const result = await $fetch<{ items: Array<{ id: number; type: string; payload: any }> }>(
      '/api/v1/sessions/' + sessionId.value + '/signals?after=' + signalCursor,
      { baseURL: config.public.apiBase, headers: headers.value },
    )
    for (const signal of result.items) {
      signalCursor = Math.max(signalCursor, signal.id)
      if (!rtcPeer) break
      if (signal.type === 'answer') {
        await rtcPeer.setRemoteDescription(new RTCSessionDescription(signal.payload))
        for (const candidate of pendingRemoteCandidates) await rtcPeer.addIceCandidate(new RTCIceCandidate(candidate))
        pendingRemoteCandidates = []
      } else if (signal.type === 'ice-candidate') {
        const candidate = signal.payload as RTCIceCandidateInit
        if (rtcPeer.remoteDescription) await rtcPeer.addIceCandidate(new RTCIceCandidate(candidate))
        else pendingRemoteCandidates.push(candidate)
      } else if (signal.type === 'end') {
        await stopLiveView(false)
        message.value = '电视端已结束屏幕共享。'
        break
      }
    }
  } catch (error: any) {
    if (error?.data?.error === 'active_control_session_required') {
      await stopLiveView(false)
      message.value = '控制会话已结束，屏幕连接已关闭。'
    }
  } finally {
    signalPolling = false
  }
}
const restartLiveViewIce = async () => {
  const peer = rtcPeer
  if (!peer || !sessionId.value) return
  try {
    offerSent = false
    pendingLocalCandidates = []
    peer.restartIce()
    const offer = await peer.createOffer({ iceRestart: true })
    await peer.setLocalDescription(offer)
    await sendWebRTCSignal('offer', { type: offer.type, sdp: offer.sdp || '' })
    offerSent = true
    for (const candidate of pendingLocalCandidates) await sendWebRTCSignal('ice-candidate', candidate)
    pendingLocalCandidates = []
    message.value = '正在重新协商 ICE 网络路径…'
  } catch (error: any) {
    errorMessage.value = error?.data?.error || error?.message || 'ICE 自动重连失败，请重新连接电视画面。'
  }
}
const startLiveView = async () => {
  if (sessionStatus.value !== 'active' || !selectedDevice.value || selectedDevice.value.status !== 'online') return
  if (viewing.value) return
  errorMessage.value = ''
  message.value = '正在建立安全信令连接…请先确认电视端已手动开启屏幕共享。'
  try {
    signalCursor = 0
    iceRestartAttempts = 0
    offerSent = false
    pendingLocalCandidates = []
    pendingRemoteCandidates = []
    const iceConfig = await $fetch<{ ice_servers: RTCIceServer[] }>(
      '/api/v1/sessions/' + encodeURIComponent(sessionId.value) + '/ice-servers',
      { baseURL: config.public.apiBase, headers: headers.value },
    )
    const peer = new RTCPeerConnection({ iceServers: iceConfig.ice_servers })
    rtcPeer = peer
    viewing.value = true
    peer.ontrack = (event) => {
      if (remoteVideo.value) {
        remoteVideo.value.srcObject = event.streams[0] || new MediaStream([event.track])
        void remoteVideo.value.play().catch(() => undefined)
      }
      message.value = '已收到电视视频轨道，正在显示画面。'
    }
    peer.onicecandidate = (event) => {
      if (!event.candidate) return
      const candidate = event.candidate.toJSON()
      if (!offerSent) pendingLocalCandidates.push(candidate)
      else void sendWebRTCSignal('ice-candidate', candidate).catch((error: any) => {
        errorMessage.value = error?.data?.error || '发送网络候选地址失败'
      })
    }
    peer.onconnectionstatechange = () => {
      if (peer.connectionState === 'connected') message.value = 'WebRTC 已连接，等待电视视频画面。'
      if (['failed', 'disconnected', 'closed'].includes(peer.connectionState)) {
        message.value = '视频连接状态：' + peer.connectionState
      }
    }
    const updateConnectionPath = async () => {
      const stats = await peer.getStats()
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
        message.value = 'WebRTC 已连接，但暂时无法识别实际传输路径。'
        return
      }
      message.value = localCandidate.candidateType === 'relay'
        ? 'WebRTC 已建立：当前通过 TURN 中继传输电视画面。'
        : 'WebRTC 已建立：当前使用 P2P 直连传输电视画面。'
    }
    peer.oniceconnectionstatechange = () => {
      if (peer.iceConnectionState === 'connected' || peer.iceConnectionState === 'completed') {
        void updateConnectionPath()
      } else if (peer.iceConnectionState === 'disconnected') {
        message.value = 'ICE 网络暂时中断，正在等待网络恢复。'
      } else if (peer.iceConnectionState === 'failed') {
        if (iceRestartAttempts < 1) {
          iceRestartAttempts += 1
          message.value = 'ICE 连接失败，正在自动尝试重新协商网络路径…'
          void restartLiveViewIce()
        } else {
          message.value = 'ICE 自动重连失败。请检查 TURN 服务、域名解析和防火墙端口，然后重新连接。'
        }
      }
    }
    signalPollTimer = setInterval(() => { void pollWebRTCSignals() }, 700)
    peer.addTransceiver('video', { direction: 'recvonly' })
    const offer = await peer.createOffer()
    await peer.setLocalDescription(offer)
    await sendWebRTCSignal('offer', { type: offer.type, sdp: offer.sdp || '' })
    offerSent = true
    for (const candidate of pendingLocalCandidates) await sendWebRTCSignal('ice-candidate', candidate)
    pendingLocalCandidates = []
    message.value = '连接请求已发送。请等待电视端返回视频协商结果。'
  } catch (error: any) {
    await stopLiveView(false)
    errorMessage.value = error?.data?.error || error?.message || '无法启动实时画面'
  }
}
const sendCommand = async (command: string) => {
  if (!selectedDevice.value || selectedDevice.value.status !== 'online' || sessionStatus.value !== 'active' || sending.value) return
  sending.value = true; errorMessage.value = ''; lastCommand.value = command
  try {
    const result = await $fetch<{ command_id: string; status: string }>(`/api/v1/devices/${selectedDevice.value.id}/commands`, {
      baseURL: config.public.apiBase, method: 'POST', headers: headers.value, body: { command },
    })
    const labels: Record<string, string> = {
      executed: '电视已执行',
      unsupported_or_permission_disabled: '电视未执行：不支持该操作或未开启辅助权限',
      pending: '指令已发送，电视暂未返回结果',
      simulated: 'Windows 模拟器已接收（不代表真实电视已执行）',
    }
    message.value = `${labels[result.status] || '电视返回未知状态'}：${command}（${result.command_id.slice(0, 8)}）`
  } catch (error: any) {
    errorMessage.value = error?.data?.error || '指令发送失败'
    if (error?.data?.error === 'device_offline') await loadDevices()
  } finally { sending.value = false }
}
const logout = () => { localStorage.removeItem('tclrc_access_token'); navigateTo('/login') }
onMounted(() => {
  token.value = localStorage.getItem('tclrc_access_token') || ''
  if (!token.value) { navigateTo('/login'); return }
  loadDevices()
  deviceRefreshTimer = setInterval(() => loadDevices(true), 10000)
  sessionRefreshTimer = setInterval(loadControlSession, 2000)
})
onUnmounted(() => {
  void stopLiveView(false)
  if (deviceRefreshTimer) clearInterval(deviceRefreshTimer)
  if (sessionRefreshTimer) clearInterval(sessionRefreshTimer)
})
</script>

<template>
  <main class="page">
    <header><a href="/">TCL Remote Care</a><nav><a href="/simulator">Windows 虚拟电视</a><span>设备管理</span><button class="logout" @click="logout">退出</button></nav></header>
    <section class="intro"><p class="eyebrow">YOUR DEVICES</p><h1>电视设备</h1><p>绑定设备并通过网页发送基础遥控指令。</p></section>
    <section class="pair card"><div><h2>绑定新电视</h2><p>在电视端打开 TCL Remote Care，获取 6 位配对码。</p></div><form @submit.prevent="bindDevice"><input v-model="code" inputmode="numeric" pattern="[0-9]{6}" maxlength="6" placeholder="输入 6 位配对码" required><button :disabled="code.trim().length !== 6">绑定设备</button></form></section>
    <p v-if="message" class="success">{{ message }}</p><p v-if="errorMessage" class="error">{{ errorMessage }}</p>
    <section class="list-head"><div><h2>已绑定设备</h2><p class="muted">设备在线状态每 10 秒自动更新</p></div><button class="refresh" @click="loadDevices()">刷新</button></section>
    <p v-if="loading" class="muted">正在加载设备…</p>
    <div v-else-if="!devices.length" class="empty card">还没有绑定电视。当前版本需先在电视端完成注册和配对。</div>
    <section v-else class="workspace">
      <div class="devices">
        <button v-for="device in devices" :key="device.id" class="card device" :class="{ active: selectedId === device.id }" @click="selectedId = device.id">
          <span class="device-line"><strong>{{ device.device_name }}</strong><i :class="['status', device.status]">{{ device.status === 'online' ? '在线' : '离线' }}</i></span>
          <small>{{ [device.manufacturer, device.model].filter(Boolean).join(' · ') || 'Android TV' }}</small>
          <small>Android {{ device.android_version || '未知' }} · App {{ device.app_version || '未知' }}</small>
          <span class="unbind" @click.stop="unpairDevice(device)">解除绑定</span>
        </button>
      </div>
      <section v-if="selectedDevice" class="remote card">
        <div class="remote-heading"><div><p class="eyebrow">REMOTE CONTROL</p><h2>{{ selectedDevice.device_name }}</h2></div><span :class="['status', selectedDevice.status]">{{ selectedDevice.status === 'online' ? '在线' : '离线' }}</span></div>
        <p class="muted">每次远程控制都必须先由电视端用户明确授权。结束会话后，服务端立即拒绝后续遥控命令。</p>
        <div class="session-bar"><span :class="['session-state', sessionStatus]">{{ ({ none: '未开始', requested: '等待电视授权', approved: '已授权', active: '控制中', rejected: '电视已拒绝', ended: '已结束', expired: '已过期' } as Record<string, string>)[sessionStatus] || sessionStatus }}</span><button v-if="!['requested', 'approved', 'active'].includes(sessionStatus)" :disabled="selectedDevice.status !== 'online'" @click="requestControlSession">请求电视授权</button><button v-else class="secondary" @click="endControlSession">结束控制</button></div>
        <section class="live-view">
          <div class="live-actions"><strong>实时画面</strong><button v-if="!viewing" :disabled="sessionStatus !== 'active' || selectedDevice.status !== 'online'" @click="startLiveView">连接电视画面</button><button v-else class="secondary" @click="stopLiveView()">停止画面</button></div>
          <video ref="remoteVideo" autoplay playsinline controls />
          <p class="remote-hint">先在电视端手动开启并授权屏幕共享，再点击连接。系统会优先尝试 P2P 直连；服务端配置 coturn 后，也可协商使用 TURN 中继。</p>
        </section>
        <div class="dpad">
          <button class="key up" :disabled="selectedDevice.status !== 'online' || sessionStatus !== 'active' || sending" aria-label="上" @click="sendCommand('up')">↑</button>
          <button class="key left" :disabled="selectedDevice.status !== 'online' || sessionStatus !== 'active' || sending" aria-label="左" @click="sendCommand('left')">←</button>
          <button class="key enter" :disabled="selectedDevice.status !== 'online' || sessionStatus !== 'active' || sending" @click="sendCommand('enter')">OK</button>
          <button class="key right" :disabled="selectedDevice.status !== 'online' || sessionStatus !== 'active' || sending" aria-label="右" @click="sendCommand('right')">→</button>
          <button class="key down" :disabled="selectedDevice.status !== 'online' || sessionStatus !== 'active' || sending" aria-label="下" @click="sendCommand('down')">↓</button>
        </div>
        <div class="key-row"><button class="secondary" :disabled="selectedDevice.status !== 'online' || sessionStatus !== 'active' || sending" @click="sendCommand('back')">返回</button><button class="secondary" :disabled="selectedDevice.status !== 'online' || sessionStatus !== 'active' || sending" @click="sendCommand('home')">主页</button></div>
        <div class="key-row"><button class="secondary" :disabled="selectedDevice.status !== 'online' || sessionStatus !== 'active' || sending" @click="sendCommand('volume_down')">音量 −</button><button class="secondary" :disabled="selectedDevice.status !== 'online' || sessionStatus !== 'active' || sending" @click="sendCommand('mute')">静音</button><button class="secondary" :disabled="selectedDevice.status !== 'online' || sessionStatus !== 'active' || sending" @click="sendCommand('volume_up')">音量 +</button></div>
        <p class="remote-hint">{{ selectedDevice.status !== 'online' ? '设备离线，遥控按键已禁用' : sessionStatus !== 'active' ? '请先请求授权，并在电视端确认' : (sending ? '正在发送指令…' : (message || '控制会话已授权')) }}</p>
      </section>
    </section>
    <footer>远程画面仅在控制会话获得电视端授权后启动。真实电视按键执行能力取决于 Android 系统权限和设备厂商限制。</footer>
  </main>
</template>

<style scoped>
.page{width:min(960px,calc(100% - 40px));margin:auto;min-height:100vh;color:#f5f7fb;font-family:Inter,"Segoe UI",sans-serif}header{height:72px;display:flex;align-items:center;justify-content:space-between;border-bottom:1px solid #272d39;color:#9ca9bb;font-size:13px}header a{color:#fff;text-decoration:none;font-size:16px;font-weight:700}nav{display:flex;align-items:center;gap:18px}nav a{color:#9db2ff;text-decoration:none;font-size:13px}.logout,.refresh{background:#242d3e;color:#dbe3f2}.intro{padding:54px 0 30px}.eyebrow{color:#91a8e8;font-size:11px;letter-spacing:.18em}h1{font-size:40px;letter-spacing:-.05em;margin:10px 0}.intro>p:last-child,.pair p,.muted,footer{color:#98a4b6;line-height:1.7}.card{background:#121722;border:1px solid #2a3241;border-radius:12px}.pair{padding:22px;display:flex;justify-content:space-between;align-items:center;gap:24px}.pair h2,.list-head h2{margin:0;font-size:18px}.pair p{margin:8px 0 0;font-size:13px}.pair form{display:flex;gap:8px}input{width:190px;padding:12px;border:1px solid #394357;border-radius:8px;background:#0b1018;color:white;font:inherit;letter-spacing:.12em}button{padding:12px 16px;border:0;border-radius:8px;background:#819cf0;color:#111827;font-weight:700;cursor:pointer}button:disabled{opacity:.38;cursor:not-allowed}.success{color:#83d6a4}.error{color:#ff9999}.list-head{display:flex;justify-content:space-between;align-items:center;margin:34px 0 16px}.workspace{display:grid;grid-template-columns: minmax(230px,.8fr) minmax(320px,1.2fr);gap:16px}.devices{display:grid;gap:10px;align-content:start}.device{width:100%;padding:17px;text-align:left;color:#f5f7fb;background:#121722;border:1px solid #2a3241}.device.active{border-color:#819cf0}.device-line{display:flex;justify-content:space-between;gap:10px;align-items:center}.device small{display:block;margin-top:9px;color:#98a4b6}.unbind{display:inline-block;margin-top:12px;color:#f1a0a0;font-size:12px;cursor:pointer}.status{font-style:normal;font-size:11px;padding:5px 9px;border-radius:20px;background:#343a46;color:#c2c9d4;white-space:nowrap}.status.online{background:#163c2b;color:#8de0ae}.remote{padding:22px}.remote-heading{display:flex;justify-content:space-between;align-items:center}.remote-heading h2{margin:7px 0}.remote .muted{font-size:13px}.live-view{margin-top:18px;padding:14px;background:#0c121c;border:1px solid #293449;border-radius:9px}.live-actions{display:flex;align-items:center;justify-content:space-between;gap:12px}.live-view video{display:block;width:100%;max-height:360px;aspect-ratio:16/9;object-fit:contain;background:#05080d;border-radius:8px;margin-top:12px}.live-view .remote-hint{margin-bottom:0}.dpad{width:210px;margin:26px auto;display:grid;grid-template-columns:repeat(3,1fr);grid-template-rows:repeat(3,58px);gap:6px}.key{font-size:22px;background:#293449;color:#eef2ff}.key.up{grid-column:2;grid-row:1}.key.left{grid-column:1;grid-row:2}.key.enter{grid-column:2;grid-row:2;font-size:15px;background:#819cf0}.key.right{grid-column:3;grid-row:2}.key.down{grid-column:2;grid-row:3}.key-row{display:flex;justify-content:center;gap:8px;margin-top:10px}.secondary{background:#293449;color:#e5eaf5;flex:1}.session-bar{display:flex;justify-content:space-between;align-items:center;gap:12px;padding:12px;background:#0c121c;border:1px solid #293449;border-radius:9px}.session-state{font-size:12px;color:#aab7cb}.session-state.active{color:#8de0ae}.session-state.requested{color:#f4cf82}.remote-hint{text-align:center;color:#9ba9c2;font-size:12px;min-height:18px;margin:18px 0 0}.empty{padding:30px;text-align:center;color:#9aa6b8}footer{padding:42px 0;font-size:12px}@media(max-width:680px){.pair{align-items:stretch;flex-direction:column}.pair form{flex-direction:column}.pair input{width:100%}.workspace{grid-template-columns:1fr}.intro{padding-top:40px}}
</style>
