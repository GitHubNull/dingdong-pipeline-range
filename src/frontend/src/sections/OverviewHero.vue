<script setup lang="ts">
import AppIcon from '../components/AppIcon.vue'
import type { LabMeta } from '../types'

defineProps<{ meta: LabMeta | null }>()
const emit = defineEmits<{ gotoInspector: []; gotoAccess: [] }>()
</script>

<template>
  <section class="hero card" aria-labelledby="hero-title">
    <div class="hero-grid-bg" aria-hidden="true" />
    <div class="hero-top">
      <div class="hero-copy min-w-0">
        <div class="hero-kicker">
          <span class="pulse-dot" />
          APPLICATION-LAYER CRYPTO LAB
        </div>
        <h1 id="hero-title" class="hero-title">看清每一次加解密，<span>证明每一个线上字节</span></h1>
        <p class="hero-desc">
          面向叮咚「流水线」的确定性报文靶场：展示副本解密可改，线上副本密文直通。
          覆盖 11 种编解码、对称/非对称/国密算法、摘要签名、五类字段定位与自定义脚本。
        </p>
        <div class="hero-actions">
          <button class="btn btn-primary" @click="emit('gotoInspector')">
            <AppIcon name="activity" :size="15" />
            打开实时检查台
          </button>
          <button class="btn" @click="emit('gotoAccess')">
            <AppIcon name="terminal" :size="15" />
            接入 AI 代理（MCP / CLI）
          </button>
        </div>
      </div>

      <div class="dual-track" aria-label="双轨语义示意图">
        <div class="track-box">
          <div class="track-head">
            <span class="badge badge-display"><AppIcon name="eye" :size="11" /> 展示副本 Display</span>
            <span class="track-hint">历史 / 拦截明文</span>
          </div>
          <div class="track-line display-line">
            <span class="node-pill">postReceive</span>
            <AppIcon name="arrowRight" :size="13" />
            <span class="node-pill">preDisplay</span>
            <AppIcon name="arrowRight" :size="13" />
            <span class="payload-plain">{"amount": 128}</span>
          </div>
        </div>
        <div class="track-divider">
          <span>preSend 重加密 · fail-open 原文放行</span>
        </div>
        <div class="track-box">
          <div class="track-head">
            <span class="badge badge-wire"><AppIcon name="lock" :size="11" /> 线上副本 Wire</span>
            <span class="track-hint">未改包逐字节直通</span>
          </div>
          <div class="track-line wire-line">
            <span class="cipher-chars">U2FsdGVkX19…</span>
            <AppIcon name="arrowRight" :size="13" />
            <span class="cipher-chars">SHA-256 一致</span>
            <AppIcon name="arrowRight" :size="13" />
            <span class="node-pill wire-pill">叮咚代理</span>
          </div>
        </div>
      </div>
    </div>

    <div class="hero-stats">
      <div class="stat">
        <span class="stat-label">服务版本</span>
        <span class="stat-value mono">v{{ meta?.version || '…' }}</span>
      </div>
      <div class="stat">
        <span class="stat-label">业务场景</span>
        <span class="stat-value">S1 – S{{ meta?.scenarios.length ?? 14 }} 全覆盖</span>
      </div>
      <div class="stat">
        <span class="stat-label">业务端点</span>
        <span class="stat-value mono">{{ meta?.endpoints.length ?? '…' }} 个</span>
      </div>
      <div class="stat">
        <span class="stat-label">记录容量</span>
        <span class="stat-value mono">{{ meta?.limits.record_capacity ?? 200 }} 条环形</span>
      </div>
      <div class="stat">
        <span class="stat-label">MCP 工具</span>
        <span class="stat-value mono">7 个 · HTTP</span>
      </div>
    </div>
  </section>
</template>

<style scoped>
.hero {
  position: relative;
  overflow: hidden;
  padding: 24px 26px 0;
  background: linear-gradient(135deg, #ffffff 0%, #f8faff 100%);
}
.hero-grid-bg {
  position: absolute;
  inset: 0;
  background-image: linear-gradient(rgba(79, 70, 229, 0.045) 1px, transparent 1px),
    linear-gradient(90deg, rgba(79, 70, 229, 0.045) 1px, transparent 1px);
  background-size: 28px 28px;
  mask-image: linear-gradient(to bottom, black, transparent 85%);
  pointer-events: none;
}
.hero-top {
  position: relative;
  display: grid;
  grid-template-columns: minmax(0, 1.15fr) minmax(340px, 1fr);
  gap: 28px;
  align-items: center;
}
.hero-kicker {
  display: inline-flex;
  align-items: center;
  gap: 7px;
  font-size: 11px;
  font-weight: 700;
  letter-spacing: 0.08em;
  color: var(--accent-wire);
  margin-bottom: 8px;
}
.pulse-dot {
  width: 7px;
  height: 7px;
  border-radius: 50%;
  background: #10b981;
  box-shadow: 0 0 0 4px rgba(16, 185, 129, 0.15);
}
.hero-title {
  margin: 0 0 10px;
  font-size: 24px;
  line-height: 1.35;
  font-weight: 800;
  letter-spacing: -0.02em;
}
.hero-title span {
  background: linear-gradient(90deg, #4f46e5, #059669);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}
.hero-desc {
  margin: 0 0 16px;
  color: var(--text-secondary);
  font-size: 13px;
  max-width: 560px;
}
.hero-actions {
  display: flex;
  gap: 10px;
}
.dual-track {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.track-box {
  background: rgba(255, 255, 255, 0.86);
  border: 1px solid var(--border);
  border-radius: var(--radius-md);
  padding: 10px 12px;
  backdrop-filter: blur(4px);
}
.track-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 8px;
}
.track-hint {
  font-size: 11px;
  color: var(--text-muted);
}
.track-line {
  display: flex;
  align-items: center;
  gap: 6px;
  color: #64748b;
  flex-wrap: wrap;
}
.node-pill {
  font-size: 11px;
  font-family: var(--font-mono);
  padding: 2px 6px;
  border-radius: 4px;
  background: var(--accent-display-bg);
  color: #4338ca;
  border: 1px solid var(--accent-display-border);
}
.wire-pill {
  background: var(--accent-wire-bg);
  color: #047857;
  border-color: var(--accent-wire-border);
}
.payload-plain,
.cipher-chars {
  font-family: var(--font-mono);
  font-size: 11px;
  padding: 2px 6px;
  border-radius: 4px;
  background: var(--bg-subtle);
  border: 1px solid var(--border);
  color: var(--text-primary);
}
.track-divider {
  text-align: center;
  font-size: 11px;
  color: var(--text-muted);
  line-height: 1.2;
}
.hero-stats {
  position: relative;
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  margin: 20px -26px 0;
  padding: 12px 26px;
  background: rgba(248, 250, 252, 0.8);
  border-top: 1px solid var(--border);
}
.stat {
  display: flex;
  flex-direction: column;
  gap: 2px;
  border-right: 1px solid var(--border);
  padding-left: 16px;
}
.stat:first-child {
  padding-left: 0;
}
.stat:last-child {
  border-right: none;
}
.stat-label {
  font-size: 11px;
  color: var(--text-muted);
}
.stat-value {
  font-size: 13px;
  font-weight: 700;
  color: var(--text-primary);
}
@media (max-width: 980px) {
  .hero-top {
    grid-template-columns: 1fr;
  }
  .hero-stats {
    grid-template-columns: repeat(2, 1fr);
    gap: 10px;
  }
  .stat {
    border-right: none;
    padding-left: 0;
  }
}
</style>
