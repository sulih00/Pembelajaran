<script setup lang="ts">
import { useChildrenContext } from '~/composables/useChildrenContext'

const { children, activeChildId, pending, setActiveChild } = await useChildrenContext()
</script>

<template>
  <label class="switcher">
    <span>Anak Aktif</span>
    <select :value="activeChildId" :disabled="pending" @change="setActiveChild(($event.target as HTMLSelectElement).value)">
      <option v-for="child in children" :key="child.id" :value="child.id">
        {{ child.full_name }} • Level {{ child.learning_level }}
      </option>
    </select>
  </label>
</template>

<style scoped>
.switcher {
  display: inline-grid;
  gap: 6px;
  min-width: 220px;
  color: var(--muted);
  font-weight: 800;
}

.switcher select {
  border: 0;
  border-radius: 14px;
  padding: 10px 14px;
  background: rgba(255, 255, 255, 0.84);
  color: var(--text);
}
</style>
