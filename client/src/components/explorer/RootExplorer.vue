<script setup lang="ts">
import { ref } from 'vue'
import type { ConwebRoot } from '@/types/conweb'
import RootViewer from './RootViewer.vue'
import RootTable from './RootTable.vue'

const selectedRoot = ref<ConwebRoot | undefined>(undefined)
</script>

<template>
  <div class="root-explorer">
    <div class="root-viewer-container">
      <root-viewer v-if="selectedRoot" :key="selectedRoot.hash" :root="selectedRoot" />
    </div>
    <div class="root-table-container">
      <root-table @select-root="selectedRoot = $event" />
    </div>
  </div>
</template>

<style scoped lang="scss">
.root-explorer {
  width: 100%;
  height: 100%;
  display: flex;
  .root-viewer-container,
  .root-table-container {
    display: flex;
    flex: 1;
    width: 50%;
    height: 100%;
    padding: 1rem;
  }

  // at 1024px switch from side-by-side to stacked
  @media screen and (max-width: 1024px) {
    flex-direction: column;
    .root-viewer-container,
    .root-table-container {
      height: 50%;
      width: 100%;
    }
  }
}
</style>
