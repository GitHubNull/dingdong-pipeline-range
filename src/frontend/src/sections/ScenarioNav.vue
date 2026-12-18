<script setup lang="ts">
import { computed, ref } from 'vue'
import AppIcon from '../components/AppIcon.vue'
import type { ScenarioMeta } from '../types'

const props = defineProps<{ scenarios: ScenarioMeta[]; activeId: string }>()
const emit = defineEmits<{ select: [string] }>()
const query = ref('')

const filtered = computed(() => {
  const q = query.value.trim().toLowerCase()
  if (!q) return props.scenarios
  return props.scenarios.filter(
    (s) =>
      s.id.toLowerCase().includes(q) ||
      s.name.toLowerCase().includes(q) ||
      s.capabilities.some((c) => c.toLowerCase().includes(q)),
  )
})
</script>

<template>
  <aside class="scenario-nav card" aria-label="场景导航">
    <div class="nav-head">
      <div class="search-wrap nav-search">
        <AppIcon name="search" :size="14" class="search-icon" />
        <input v-model="query" class="input" type="search" placeholder="搜索场景 / 能力标签…" aria-label="搜索场景" />
        <button v-if="query" class="icon-btn search-clear" aria-label="清除搜索" @click="query = ''">
          <AppIcon name="x" :size="13" />
        </button>
      </div>
    </div>
    <nav class="nav-list">
      <button
        v-for="s in filtered"
        :key="s.id"
        class="nav-item"
        :class="{ active: activeId === s.id }"
        @click="emit('select', s.id)"
      >
        <span class="nav-id mono">{{ s.id.toUpperCase() }}</span>
        <span class="nav-text min-w-0">
          <span class="nav-name">{{ s.name }}</span>
          <span class="nav-tags">{{ s.capabilities.slice(0, 3).join(' · ') }}</span>
        </span>
        <AppIcon name="chevronRight" :size="14" class="nav-arrow" />
      </button>
      <p v-if="filtered.length === 0" class="nav-empty">未匹配到场景</p>
    </nav>
  </aside>
</template>

<style scoped>
.scenario-nav {
  position: sticky;
  top: 74px;
  max-height: calc(100vh - 94px);
  display: flex;
  flex-direction: column;
  overflow: hidden;
}
.nav-head {
  padding: 12px;
  border-bottom: 1px solid var(--border);
  flex-shrink: 0;
}
.nav-search {
  width: 100%;
}
.nav-list {
  overflow-y: auto;
  padding: 6px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.nav-item {
  display: flex;
  align-items: center;
  gap: 9px;
  padding: 9px 10px;
  border: 1px solid transparent;
  border-radius: var(--radius-sm);
  background: transparent;
  text-align: left;
  transition: background 0.15s, border-color 0.15s;
}
.nav-item:hover {
  background: var(--bg-subtle);
}
.nav-item.active {
  background: var(--accent-display-bg);
  border-color: var(--accent-display-border);
}
.nav-id {
  font-size: 11px;
  font-weight: 700;
  color: var(--text-muted);
  background: var(--bg-inset);
  border: 1px solid var(--border);
  border-radius: 4px;
  padding: 2px 5px;
  flex-shrink: 0;
}
.nav-item.active .nav-id {
  background: var(--accent-display);
  border-color: var(--accent-display);
  color: #ffffff;
}
.nav-text {
  display: flex;
  flex-direction: column;
  gap: 1px;
}
.nav-name {
  font-size: 13px;
  font-weight: 600;
  color: var(--text-primary);
  line-height: 1.35;
}
.nav-tags {
  font-size: 11px;
  color: var(--text-muted);
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.nav-arrow {
  margin-left: auto;
  color: #94a3b8;
  flex-shrink: 0;
}
.nav-empty {
  text-align: center;
  font-size: 12px;
  color: var(--text-muted);
  padding: 20px 0;
}
@media (max-width: 860px) {
  .scenario-nav {
    position: static;
    max-height: 320px;
  }
}
</style>
