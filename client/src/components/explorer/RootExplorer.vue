<script setup lang="ts">
import { ref } from 'vue'
import type { ConwebRoot } from '@/types/conweb'
import RootViewer from './RootViewer.vue'
import RootTable from './RootTable.vue'

const selectedRoot = ref<ConwebRoot | undefined>(undefined)
</script>

<template>
  <div>
    <root-viewer v-if="selectedRoot" :key="selectedRoot.hash" :root="selectedRoot" />
    <div style="width: 100%; height: 50vh">
      <root-table @select-root="selectedRoot = $event" />
    </div>
  </div>
</template>

<style scoped lang="scss"></style>
