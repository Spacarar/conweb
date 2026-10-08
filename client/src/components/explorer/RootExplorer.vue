<script setup lang="ts">
import { ref, onMounted, reactive } from 'vue'
const roots = ref<{ hash: string, rle: string, period: number}[]>([])

const pagination = reactive({
  perPage: 25,
  page: 1
})
onMounted(() => {
  loadRoots()
})

function loadRoots() {
  const { page, perPage } = pagination
  const argObj = {
    limit: String(perPage),
    offset: String(perPage * (page - 1))
  }
  const args = new URLSearchParams(argObj)
  fetch(`/api/roots?${args}`).then(async res => {
    const { result } = await res.json()
    roots.value = result
    console.log(roots.value)
  })
}
</script>

<template>
  <div>
    loaded: {{ roots.length }} roots from api.
    <!-- TODO: setup components for table view first, then graph views, click support to open load the root into a viewer -->
  </div>
</template>

<style scoped lang="scss">

</style>
