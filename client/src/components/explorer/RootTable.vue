<script setup lang="ts">
import type {
  PreviousPageCursors,
  ConwebRoot,
  CursorPaginatedResponse,
  CursorPagination,
} from '@/types'
import { fetchJSON } from '@/utils'
import { computed, onMounted, reactive, ref } from 'vue'

const emit = defineEmits<{ 'select-root': [root: ConwebRoot] }>()

const pagination = reactive<CursorPagination>({
  perPage: 50,
  page: 1,
  nextCursor: null,
})
const perPageOptions = [25, 50, 100, 250, 500]
// save nextCursors from the pages so we know how to get back if we go past them
// page 1 is always going to be null
const previousPageCursors = reactive<PreviousPageCursors>({})

const filters = reactive<{ minPeriod: number; minHits: number }>({ minPeriod: 0, minHits: 0 })

const roots = ref<ConwebRoot[]>([])

async function loadRoots() {
  try {
    const response = await fetchJSON<CursorPaginatedResponse<ConwebRoot>>('/api/roots', {
      limit: pagination.perPage,
      cursor: pagination.nextCursor,
      min_period: filters.minPeriod,
      min_hits: filters.minHits,
    })
    if (response.hasMore && response.cursor) {
      pagination.nextCursor = response.cursor
    } else {
      pagination.nextCursor = null // this will disable the next button as well
    }
    roots.value = response.result
  } catch (err) {
    console.error(err)
    roots.value = []
  }
}

onMounted(() => {
  loadRoots().then(() => {
    if (roots.value[0]) {
      emit('select-root', roots.value[0])
    }
  })
})

const currentPageRange = computed(() => {
  const start = (pagination.page - 1) * pagination.perPage
  const end = start + roots.value.length
  return `${start} - ${end}`
})

function nextPage() {
  if (pagination.nextCursor) {
    previousPageCursors[pagination.page + 1] = pagination.nextCursor
  }
  pagination.page += 1
  loadRoots()
}

function previousPage() {
  pagination.nextCursor = previousPageCursors[pagination.page - 1] || null
  pagination.page -= 1
  loadRoots()
}

function clearCursors() {
  // make ref instead of avoiding mutation by iterating keys?
  for (const key in previousPageCursors) {
    if (Object.hasOwn(previousPageCursors, key)) {
      delete previousPageCursors[key]
    }
  }
}
function setPerPage(event: Event) {
  const pp = (event.target as HTMLSelectElement).value
  pagination.perPage = parseInt(pp) || pagination.perPage
  pagination.page = 1
  pagination.nextCursor = null
  clearCursors()
  loadRoots()
}

function updateFilters() {
  pagination.page = 1
  pagination.nextCursor = null
  clearCursors()
  loadRoots()
}
</script>

<template>
  <div class="roots-table-container">
    <div class="root-table-controls">
      <div class="root-control-container">
        <label>Min Period</label>
        <input v-model="filters.minPeriod" type="number" @change="updateFilters" />
      </div>
      <div class="root-control-container">
        <label>Min Hits</label>
        <input v-model="filters.minHits" type="number" @change="updateFilters" />
      </div>
    </div>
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
    <div class="roots-table-pagination">
      <span class="per-page-control-container">
        <select class="per-page-control" :value="pagination.perPage" @change="setPerPage($event)">
          <option v-for="opt in perPageOptions" :key="opt" :value="opt">{{ opt }}</option>
        </select>
      </span>
      <button class="previous-page" :disabled="pagination.page <= 1" @click="previousPage">
        &lt;&lt;
      </button>
      <span class="current-page-info">
        {{ currentPageRange }}
      </span>
      <button class="next-page" :disabled="!pagination.nextCursor" @click="nextPage">
        &gt;&gt;
      </button>
    </div>
  </div>
</template>

<style scoped lang="scss">
.roots-table-container {
  height: 100%;
  width: 100%;
  display: flex;
  flex-direction: column;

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

  .root-table-controls {
    display: flex;
    width: 100%;
    gap: 1rem;
    .root-control-container {
      display: flex;
      flex-direction: column;
      flex: 1;
    }
  }
}
</style>
