<script setup lang="ts">
const config = useRuntimeConfig()
const token = ref('')
const code = ref('')
const devices = ref<any[]>([])
const loading = ref(false)
const message = ref('')
const errorMessage = ref('')

const headers = computed(() => ({ Authorization: `Bearer ${token.value}` }))

const loadDevices = async () => {
  if (!token.value) return
  loading.value = true
  errorMessage.value = ''
  try {
    const result = await $fetch<{ items: any[] }>('/api/v1/devices', {
      baseURL: config.public.apiBase,
      headers: headers.value,
    })
    devices.value = result.items
  } catch (error: any) {
    errorMessage.value = error?.data?.error || '设备列表加载失败'
  } finally {
    loading.value = false
  }
}

const bindDevice = async () => {
  message.value = ''
  errorMessage.value = ''
  try {
    await $fetch('/api/v1/devices/pair', {
      baseURL: config.public.apiBase,
      method: 'POST',
      headers: headers.value,
      body: { code: code.value.trim() },
    })
    code.value = ''
    message.value = '绑定成功，正在刷新设备列表。'
    await loadDevices()
  } catch (error: any) {
    errorMessage.value = error?.data?.error || '绑定失败，请检查配对码是否有效。'
  }
}

onMounted(() => {
  token.value = localStorage.getItem('tclrc_access_token') || ''
  if (!token.value) {
    navigateTo('/login')
    return
  }
  loadDevices()
})
</script>

<template>
  <main class="page">
    <header><a href="/">TCL Remote Care</a><span>设备管理</span></header>
    <section class="intro">
      <p class="eyebrow">YOUR DEVICES</p>
      <h1>电视设备</h1>
      <p>绑定并查看已接入的 Android TV。设备上线后会自动更新连接状态。</p>
    </section>
    <section class="pair card">
      <div><h2>绑定新电视</h2><p>在电视端打开 TCL Remote Care，获取 6 位配对码。</p></div>
      <form @submit.prevent="bindDevice">
        <input v-model="code" inputmode="numeric" pattern="[0-9]{6}" maxlength="6" placeholder="输入 6 位配对码" required>
        <button :disabled="code.trim().length !== 6">绑定设备</button>
      </form>
    </section>
    <p v-if="message" class="success">{{ message }}</p>
    <p v-if="errorMessage" class="error">{{ errorMessage }}</p>
    <section class="list-head"><h2>已绑定设备</h2><button class="refresh" @click="loadDevices">刷新</button></section>
    <p v-if="loading" class="muted">正在加载设备…</p>
    <div v-else-if="!devices.length" class="empty card">还没有绑定电视。请先在电视端安装并打开 APK。</div>
    <section v-else class="devices">
      <article v-for="device in devices" :key="device.id" class="card device">
        <div class="device-top"><h3>{{ device.device_name }}</h3><span :class="['status', device.status]">{{ device.status === 'online' ? '在线' : '离线' }}</span></div>
        <p>{{ [device.manufacturer, device.model].filter(Boolean).join(' · ') || 'Android TV' }}</p>
        <small>Android {{ device.android_version || '未知版本' }} · App {{ device.app_version || '未知版本' }}</small>
      </article>
    </section>
    <footer>远程画面仅在控制会话获得电视端授权后启动。</footer>
  </main>
</template>

<style scoped>
.page{width:min(960px,calc(100% - 40px));margin:auto;min-height:100vh;color:#f5f7fb;font-family:Inter,"Segoe UI",sans-serif}
header{height:72px;display:flex;align-items:center;justify-content:space-between;border-bottom:1px solid #272d39;color:#9ca9bb;font-size:13px}
header a{color:#fff;text-decoration:none;font-size:16px;font-weight:700}
.intro{padding:66px 0 34px}.eyebrow{color:#91a8e8;font-size:11px;letter-spacing:.18em}h1{font-size:42px;letter-spacing:-.05em;margin:10px 0} .intro>p:last-child,.pair p,.device p,.device small,.muted,footer{color:#98a4b6;line-height:1.7}
.card{background:#121722;border:1px solid #2a3241;border-radius:12px}.pair{padding:22px;display:flex;justify-content:space-between;align-items:center;gap:24px}.pair h2,.list-head h2{margin:0;font-size:18px}.pair p{margin:8px 0 0;font-size:13px}.pair form{display:flex;gap:8px}input{width:190px;padding:12px;border:1px solid #394357;border-radius:8px;background:#0b1018;color:white;font:inherit;letter-spacing:.12em}button{padding:12px 16px;border:0;border-radius:8px;background:#819cf0;color:#111827;font-weight:700;cursor:pointer}button:disabled{opacity:.5}.success{color:#83d6a4}.error{color:#ff9999}.list-head{display:flex;justify-content:space-between;align-items:center;margin:36px 0 16px}.refresh{background:#242d3e;color:#dbe3f2}.empty{padding:30px;text-align:center;color:#9aa6b8}.devices{display:grid;grid-template-columns:repeat(2,1fr);gap:14px}.device{padding:20px}.device-top{display:flex;justify-content:space-between;align-items:center}.device h3{margin:0;font-size:17px}.device p{margin:10px 0 4px}.status{font-size:12px;padding:5px 9px;border-radius:20px;background:#343a46;color:#c2c9d4}.status.online{background:#163c2b;color:#8de0ae}footer{padding:48px 0;font-size:12px}
@media(max-width:650px){.pair{align-items:stretch;flex-direction:column}.pair form{flex-direction:column}.pair input{width:100%}.devices{grid-template-columns:1fr}.intro{padding-top:46px}}
</style>
