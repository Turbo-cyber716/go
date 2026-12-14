<script setup lang="ts">
const config = useRuntimeConfig()
const isRegister = ref(false)
const email = ref('')
const password = ref('')
const loading = ref(false)
const errorMessage = ref('')
const currentUser = ref<{ id: number; email: string } | null>(null)

const submit = async () => {
  errorMessage.value = ''
  loading.value = true
  try {
    const endpoint = isRegister.value ? '/api/v1/auth/register' : '/api/v1/auth/login'
    const result = await $fetch<{ access_token: string }>(endpoint, {
      baseURL: config.public.apiBase,
      method: 'POST',
      body: { email: email.value, password: password.value },
    })
    localStorage.setItem('tclrc_access_token', result.access_token)
    currentUser.value = await $fetch('/api/v1/auth/me', {
      baseURL: config.public.apiBase,
      headers: { Authorization: `Bearer ${result.access_token}` },
    })
  } catch (error: any) {
    errorMessage.value = error?.data?.error || '请求失败，请检查服务端和数据库连接。'
  } finally {
    loading.value = false
  }
}

onMounted(async () => {
  const token = localStorage.getItem('tclrc_access_token')
  if (!token) return
  try {
    currentUser.value = await $fetch<{ id: number; email: string }>('/api/v1/auth/me', {
      baseURL: config.public.apiBase,
      headers: { Authorization: `Bearer ${token}` },
    })
  } catch {
    localStorage.removeItem('tclrc_access_token')
  }
})

const logout = () => {
  localStorage.removeItem('tclrc_access_token')
  currentUser.value = null
}
</script>

<template>
  <main class="auth-page">
    <section class="auth-card">
      <a class="brand" href="/">TCL Remote Care</a>
      <template v-if="!currentUser">
        <p class="eyebrow">{{ isRegister ? 'CREATE YOUR ACCOUNT' : 'WELCOME BACK' }}</p>
        <h1>{{ isRegister ? '创建账号' : '登录控制台' }}</h1>
        <p class="sub">{{ isRegister ? '注册后即可开始绑定 Android TV 设备。' : '登录后管理已绑定的电视设备。' }}</p>
        <form @submit.prevent="submit">
          <label for="email">邮箱</label>
          <input id="email" v-model.trim="email" type="email" autocomplete="email" required maxlength="190" placeholder="name@example.com">
          <label for="password">密码</label>
          <input id="password" v-model="password" :autocomplete="isRegister ? 'new-password' : 'current-password'" type="password" minlength="10" maxlength="72" required placeholder="至少 10 个字符">
          <p v-if="errorMessage" class="error">{{ errorMessage }}</p>
          <button :disabled="loading">{{ loading ? '请稍候…' : (isRegister ? '创建账号' : '登录') }}</button>
        </form>
        <p class="switch">{{ isRegister ? '已有账号？' : '还没有账号？' }}<button class="text-button" @click="isRegister = !isRegister; errorMessage = ''">{{ isRegister ? '返回登录' : '立即注册' }}</button></p>
      </template>
      <template v-else>
        <p class="eyebrow">AUTHENTICATED</p>
        <h1>登录成功</h1>
        <p class="sub">当前账号：{{ currentUser.email }}</p>
        <p class="notice">账号认证已接通。下一阶段将接入电视设备配对和在线状态。</p>
        <button @click="logout">退出登录</button>
      </template>
    </section>
    <footer>远程画面只会在控制会话发起并获得电视端授权后采集。</footer>
  </main>
</template>

<style scoped>
.auth-page{min-height:100vh;display:grid;place-items:center;padding:32px 20px;background:radial-gradient(ellipse at 50% 0%,#1c2944 0%,#0b0d12 55%);color:#f5f7fb;font-family:Inter,"Segoe UI",sans-serif}
.auth-card{width:min(100%,440px);padding:36px;border:1px solid #2a3242;border-radius:18px;background:#11151deF;box-shadow:0 24px 90px #0006}
.brand{display:inline-block;margin-bottom:54px;color:#f5f7fb;font-weight:700;text-decoration:none;letter-spacing:-.03em}
.eyebrow{color:#91a8e8;font-size:11px;letter-spacing:.18em}
h1{margin:12px 0;font-size:34px;letter-spacing:-.05em}
.sub,.switch,footer{color:#9aa6b8;line-height:1.7}
form{display:grid;gap:10px;margin-top:28px}
label{margin-top:8px;color:#c8d0dc;font-size:13px}
input{width:100%;padding:13px 14px;border:1px solid #343d4d;border-radius:8px;background:#0b0f17;color:#fff;font:inherit;outline:none}
input:focus{border-color:#829df1}
form button,.auth-card>button{margin-top:12px;padding:14px;border:0;border-radius:8px;background:#819cf0;color:#101626;font-weight:700;cursor:pointer}
button:disabled{opacity:.6;cursor:wait}
.error{color:#ff9696;font-size:13px}
.switch{margin-top:24px;font-size:13px}
.text-button{padding:0;margin-left:8px;border:0;background:none;color:#9db2ff;cursor:pointer}
.notice{margin:24px 0;padding:14px;border:1px solid #334568;border-radius:8px;color:#c1cdec;font-size:14px;line-height:1.7}
footer{margin-top:24px;text-align:center;font-size:12px}
@media(max-width:480px){.auth-card{padding:26px}}
</style>
