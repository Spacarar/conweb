<script setup lang="ts">
import { ref, onMounted, reactive } from 'vue'
import type { ConwebRoot } from '@/types/conweb'
import RootViewer from './RootViewer.vue'
import RootTable from './RootTable.vue'

const roots = ref<ConwebRoot[]>([])
const selectedRoot = ref<ConwebRoot | undefined>(undefined)

const pagination = reactive({
  perPage: 25,
  page: 1,
})

onMounted(() => {
  loadRoots()
})

function loadRoots() {
  const { page, perPage } = pagination
  const argObj = {
    limit: String(perPage),
    offset: String(perPage * (page - 1)),
  }
  const args = new URLSearchParams(argObj)
  fetch(`/api/roots?${args}`).then(async (res) => {
    const { result } = await res.json()
    roots.value = result
    selectedRoot.value = roots.value[0]
    console.log(roots.value)
  })
}
</script>

<template>
  <div>
    <root-viewer v-if="selectedRoot" :key="selectedRoot.hash" :root="selectedRoot" />
    <div style="width: 100%; height: 50vh">
      <root-table :roots="roots" @select-root="selectedRoot = $event" />
    </div>
  </div>
</template>

<style scoped lang="scss"></style>
