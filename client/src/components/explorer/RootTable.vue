<script setup lang="ts">
import type { ConwebRoot } from '@/types/conweb'

defineProps<{ roots: ConwebRoot[] }>()
defineEmits<{ 'select-root': (root: ConwebRoot) => void }>()
</script>

<template>
  <div class="roots-table-container">
    <div class="roots-table-controls"></div>
    <div class="roots-table-scroll-container">
      <table class="roots-table">
        <thead>
          <tr>
            <th>Hash</th>
            <th class="is-centered">Period</th>
            <th class="is-centered">Hits</th>
            <th class="is-centered">Min S2R</th>
            <th class="is-centered">Max S2R</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="root in roots" :key="root.hash" @click="$emit('select-root', root)">
            <td>{{ root.hash }}</td>
            <td class="is-centered">{{ root.period }}</td>
            <td class="is-centered">{{ root.hits }}</td>
            <td class="is-centered">{{ root.minSteps }}</td>
            <td class="is-centered">{{ root.maxSteps }}</td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped lang="scss">
.roots-table-container {
  height: 100%;
  width: 100%;

  .roots-table-scroll-container {
    width: 100%;
    height: 100%;
    overflow: auto;
    .roots-table {
      width: 100%;
      border-collapse: collapse;

      th {
        text-align: left;
      }
      .is-centered {
        text-align: center;
      }

      th,
      td {
        padding: 4px 8px;
      }

      thead tr {
        background-color: gainsboro;
      }

      tbody tr {
        cursor: pointer;
        &:nth-child(even) {
          background-color: #f0f0f0;
        }
        &:hover {
          background-color: #d7d7d7;
        }
      }
    }
  }
}
</style>
