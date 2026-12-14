<script setup lang="ts">
const features = [
  { title: '设备在线状态', description: '集中查看已绑定电视的连接状态。' },
  { title: '远程遥控', description: '提供方向、确认、返回、主页和音量控制。' },
  { title: '按需画面', description: '仅在控制会话获准后请求启动实时画面。' },
]
</script>

<template>
  <main class="shell">
    <header><strong>TCL Remote Care</strong><span>● 项目初始化</span></header>
    <section class="hero">
      <p class="eyebrow">ANDROID TV · REMOTE ASSISTANCE</p>
      <h1>让远程电视协助<br><em>简单而可靠。</em></h1>
      <p class="intro">管理已绑定的 Android TV 设备，在获得电视端授权后发起远程控制。</p>
    </section>
    <section class="cards">
      <article v-for="(item, index) in features" :key="item.title">
        <small>0{{ index + 1 }}</small><h2>{{ item.title }}</h2><p>{{ item.description }}</p>
      </article>
    </section>
    <footer>远程画面仅在用户主动发起且电视端授权后采集。</footer>
  </main>
</template>

<style>
:root{color-scheme:dark;font-family:Inter,"Segoe UI",sans-serif;background:#0b0d12;color:#f5f7fb}*{box-sizing:border-box}body{margin:0}.shell{width:min(1120px,calc(100% - 48px));margin:auto}header{height:76px;display:flex;align-items:center;justify-content:space-between;border-bottom:1px solid #252a35}header span,footer,.cards p,.intro{color:#9aa6b8}header span{font-size:13px}.hero{padding:clamp(76px,12vw,140px) 0 84px;max-width:760px}.eyebrow{color:#8c9ab0;font-size:11px;letter-spacing:.2em}h1{font-size:clamp(44px,8vw,82px);line-height:1.06;letter-spacing:-.065em;margin:22px 0}h1 em{font-style:normal;color:#8ea8ff}.intro{font-size:17px;line-height:1.8;max-width:540px}.cards{display:grid;grid-template-columns:repeat(3,1fr);gap:16px}.cards article{padding:24px;min-height:180px;border:1px solid #252a35;border-radius:12px;background:#11151d}.cards small{color:#8ea8ff}.cards h2{font-size:18px;margin-top:28px}footer{padding:48px 0 36px;font-size:13px}@media(max-width:700px){.cards{grid-template-columns:1fr}.hero{padding:76px 0 60px}}
</style>
