<script setup lang="ts">
import AppIcon from './AppIcon.vue'
import { toasts } from '../clipboard'
</script>

<template>
  <Teleport to="body">
    <div class="toast-host" role="status" aria-live="polite">
      <TransitionGroup name="toast">
        <div v-for="item in toasts" :key="item.id" class="toast" :class="`toast-${item.kind}`">
          <AppIcon :name="item.kind === 'error' ? 'alert' : item.kind === 'success' ? 'checkCircle' : 'info'" :size="15" />
          <span>{{ item.text }}</span>
        </div>
      </TransitionGroup>
    </div>
  </Teleport>
</template>

<style scoped>
.toast-host {
  position: fixed;
  top: 18px;
  right: 18px;
  z-index: 200;
  display: flex;
  flex-direction: column;
  gap: 8px;
  pointer-events: none;
}
.toast {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 9px 14px;
  border-radius: var(--radius-md);
  background: var(--bg-card);
  border: 1px solid var(--border);
  box-shadow: 0 8px 24px rgba(15, 23, 42, 0.12);
  font-size: 13px;
  font-weight: 500;
}
.toast-success {
  color: #047857;
  border-color: var(--accent-wire-border);
}
.toast-error {
  color: var(--danger);
  border-color: var(--danger-border);
}
.toast-info {
  color: var(--accent-display);
}
.toast-enter-active,
.toast-leave-active {
  transition: all 0.2s ease;
}
.toast-enter-from,
.toast-leave-to {
  opacity: 0;
  transform: translateY(-8px);
}
</style>
