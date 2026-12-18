<script setup lang="ts">
import { nextTick, ref } from 'vue'
import OverviewHero from '../sections/OverviewHero.vue'
import ScenarioNav from '../sections/ScenarioNav.vue'
import ScenarioCard from '../sections/ScenarioCard.vue'
import type { LabMeta } from '../types'

defineProps<{ meta: LabMeta | null }>()
const emit = defineEmits<{
  gotoInspector: [scenario?: string]
  gotoAccess: []
  openRecord: [id: string]
  viewKeys: [tab: string]
}>()

const activeId = ref('s1')
const highlightId = ref('')

function scrollTo(id: string) {
  activeId.value = id
  highlightId.value = id
  document.getElementById(`card-${id}`)?.scrollIntoView({ behavior: 'smooth', block: 'start' })
  window.setTimeout(() => {
    if (highlightId.value === id) highlightId.value = ''
  }, 1800)
}

function goInspector(scenario?: string) {
  emit('gotoInspector', scenario)
}

defineExpose({ scrollTo })
void nextTick
</script>

<template>
  <div class="lab-layout">
    <ScenarioNav v-if="meta" :scenarios="meta.scenarios" :active-id="activeId" @select="scrollTo" />
    <main class="lab-main">
      <OverviewHero :meta="meta" @goto-inspector="goInspector()" @goto-access="emit('gotoAccess')" />
      <div v-if="!meta" class="loading-hint">正在加载靶场元数据…</div>
      <ScenarioCard
        v-for="s in meta?.scenarios || []"
        :id="s.id"
        :key="s.id"
        :scenario="s"
        :highlighted="highlightId === s.id"
        @view-records="goInspector"
        @open-record="emit('openRecord', $event)"
        @view-keys="emit('viewKeys', $event)"
      />
    </main>
  </div>
</template>

<style scoped>
.lab-layout {
  display: grid;
  grid-template-columns: 252px minmax(0, 1fr);
  gap: 18px;
  align-items: start;
}
.lab-main {
  display: flex;
  flex-direction: column;
  gap: 18px;
  min-width: 0;
}
.loading-hint {
  padding: 40px;
  text-align: center;
  color: var(--text-muted);
}
@media (max-width: 860px) {
  .lab-layout {
    grid-template-columns: 1fr;
  }
}
</style>
