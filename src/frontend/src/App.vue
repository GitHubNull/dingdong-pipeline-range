<script setup lang="ts">
import { onMounted, ref } from 'vue'
import AppIcon from './components/AppIcon.vue'
import ToastHost from './components/ToastHost.vue'
import LabView from './views/LabView.vue'
import InspectorView from './views/InspectorView.vue'
import AccessView from './views/AccessView.vue'
import KeyMaterialModal from './sections/KeyMaterialModal.vue'
import RecordDetailModal from './sections/RecordDetailModal.vue'
import { api } from './api'
import { locale, setLocale, t } from './i18n'
import type { LabMeta } from './types'

type ViewName = 'lab' | 'inspector' | 'access'
const view = ref<ViewName>('lab')
const meta = ref<LabMeta | null>(null)
const inspectorScenario = ref('')
const inspectorRecordId = ref('')
const globalRecordId = ref('')
const keyTab = ref<string | null>(null)

onMounted(async () => {
  document.documentElement.lang = locale.value === 'zh' ? 'zh-CN' : 'en'
  try {
    meta.value = await api.meta()
  } catch {
    // Server may still be starting; views handle retry.
  }
})

function gotoInspector(scenario = '') {
  inspectorScenario.value = scenario
  inspectorRecordId.value = ''
  view.value = 'inspector'
}

function openRecord(id: string) {
  gotoInspector()
  globalRecordId.value = id
}
</script>

<template>
  <div class="app-shell">
    <header class="topbar">
      <div class="topbar-inner">
        <a class="brand" href="#" @click.prevent="view = 'lab'">
          <img src="/favicon.svg" alt="叮咚流水线靶场 Logo" class="brand-logo" />
          <div class="brand-text">
            <span class="brand-name">叮咚流水线靶场</span>
            <span class="brand-sub mono">DINGDONG PIPELINE RANGE <em v-if="meta">v{{ meta.version }}</em></span>
          </div>
        </a>

        <div class="endpoint-pill mono" :title="meta?.notice">
          <span class="status-dot" />
          {{ meta?.base_url || '127.0.0.1:18090' }}
          <span class="loopback-tag">{{ t('loopbackOnly') }}</span>
        </div>

        <nav class="main-nav" aria-label="主导航">
          <button class="nav-btn" :class="{ active: view === 'lab' }" @click="view = 'lab'">
            <AppIcon name="flask" :size="15" />
            {{ t('lab') }}
          </button>
          <button class="nav-btn" :class="{ active: view === 'inspector' }" @click="gotoInspector()">
            <AppIcon name="activity" :size="15" />
            {{ t('inspector') }}
          </button>
          <button class="nav-btn" :class="{ active: view === 'access' }" @click="view = 'access'">
            <AppIcon name="terminal" :size="15" />
            {{ t('access') }}
          </button>
        </nav>

        <div class="topbar-right">
          <div class="lang-switch" role="group" aria-label="语言切换">
            <button :class="{ active: locale === 'zh' }" @click="setLocale('zh')">中</button>
            <button :class="{ active: locale === 'en' }" @click="setLocale('en')">EN</button>
          </div>
        </div>
      </div>
      <div class="security-bar">
        <AppIcon name="shield" :size="13" />
        <span>{{ t('securityNotice') }}</span>
        <span class="sec-sep">|</span>
        <span class="sec-detail">内存环形记录，重启清空不落盘 · 无外部 CDN / 字体 / 网络请求</span>
      </div>
    </header>

    <div class="page-container">
      <LabView
        v-show="view === 'lab'"
        :meta="meta"
        @goto-inspector="gotoInspector"
        @goto-access="view = 'access'"
        @open-record="openRecord"
        @view-keys="keyTab = $event"
      />
      <InspectorView
        v-if="view === 'inspector'"
        :meta="meta"
        :initial-scenario="inspectorScenario"
        :initial-record-id="inspectorRecordId"
        @clear-initial="inspectorRecordId = ''"
      />
      <AccessView v-if="view === 'access'" :meta="meta" />
    </div>

    <KeyMaterialModal v-if="keyTab && meta" :keys="meta.keys" :initial-tab="keyTab" @close="keyTab = null" />
    <RecordDetailModal v-if="globalRecordId" :id="globalRecordId" @close="globalRecordId = ''" />
    <ToastHost />
  </div>
</template>

<style scoped>
.app-shell {
  min-height: 100%;
  display: flex;
  flex-direction: column;
}
.topbar {
  position: sticky;
  top: 0;
  z-index: 50;
  background: #0f172a;
  color: #f8fafc;
  box-shadow: 0 2px 12px rgba(15, 23, 42, 0.18);
}
.topbar-inner {
  max-width: 1440px;
  margin: 0 auto;
  padding: 0 20px;
  height: 54px;
  display: flex;
  align-items: center;
  gap: 18px;
}
.brand {
  display: flex;
  align-items: center;
  gap: 10px;
  text-decoration: none;
  color: inherit;
  flex-shrink: 0;
}
.brand-logo {
  width: 32px;
  height: 32px;
  border-radius: 8px;
}
.brand-text {
  display: flex;
  flex-direction: column;
  line-height: 1.25;
}
.brand-name {
  font-size: 15px;
  font-weight: 700;
  letter-spacing: 0.01em;
}
.brand-sub {
  font-size: 9.5px;
  letter-spacing: 0.08em;
  color: #94a3b8;
}
.brand-sub em {
  font-style: normal;
  color: #34d399;
  margin-left: 4px;
}
.endpoint-pill {
  display: flex;
  align-items: center;
  gap: 6px;
  font-size: 11px;
  padding: 4px 9px;
  border-radius: 999px;
  background: rgba(255, 255, 255, 0.06);
  border: 1px solid rgba(255, 255, 255, 0.1);
  color: #cbd5e1;
}
.status-dot {
  width: 6px;
  height: 6px;
  border-radius: 50%;
  background: #34d399;
}
.loopback-tag {
  font-family: var(--font-sans);
  color: #64748b;
  border-left: 1px solid rgba(255, 255, 255, 0.12);
  padding-left: 6px;
}
.main-nav {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-left: auto;
}
.nav-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  height: 34px;
  padding: 0 13px;
  border: 1px solid transparent;
  border-radius: 7px;
  background: transparent;
  color: #cbd5e1;
  font-size: 13px;
  font-weight: 500;
  transition: background 0.15s, color 0.15s;
}
.nav-btn:hover {
  background: rgba(255, 255, 255, 0.07);
  color: #ffffff;
}
.nav-btn.active {
  background: rgba(99, 102, 241, 0.22);
  border-color: rgba(129, 140, 248, 0.45);
  color: #ffffff;
}
.topbar-right {
  display: flex;
  align-items: center;
  gap: 8px;
}
.lang-switch {
  display: inline-flex;
  padding: 2px;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.07);
  border: 1px solid rgba(255, 255, 255, 0.1);
}
.lang-switch button {
  height: 22px;
  padding: 0 7px;
  border: none;
  border-radius: 4px;
  background: transparent;
  color: #94a3b8;
  font-size: 11px;
  font-weight: 700;
}
.lang-switch button.active,
.lang-switch button.active:hover {
  background: #10b981;
  color: #ffffff;
}
.security-bar {
  background: #1e293b;
  border-top: 1px solid rgba(255, 255, 255, 0.06);
  color: #fcd34d;
  font-size: 11px;
  padding: 4px 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
}
.sec-sep {
  color: #475569;
  margin: 0 4px;
}
.sec-detail {
  color: #94a3b8;
}
.page-container {
  flex: 1;
  width: 100%;
  max-width: 1440px;
  margin: 0 auto;
  padding: 18px 20px 28px;
}
@media (max-width: 900px) {
  .endpoint-pill,
  .sec-detail,
  .sec-sep {
    display: none;
  }
  .topbar-inner {
    gap: 8px;
    padding: 0 12px;
  }
  .nav-btn {
    padding: 0 9px;
  }
}
</style>
