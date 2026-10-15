<script setup lang="ts">
import { ref, computed, reactive, onMounted, watch } from 'vue'
import { useConweb } from '@/services/conweb'
import type { ConwebRoot } from '@/types/conweb'

const conweb = useConweb()
const { root } = defineProps<{ root: ConwebRoot }>()

// shallow copy root fields on init keep track as we step
const currentView = reactive({
  hash: root.hash,
  rle: root.rle,
})

const canvasRef = ref<HTMLCanvasElement | null>(null)
let ctx: CanvasRenderingContext2D | null = null
let imgData: ImageData | null = null

const playInterval = ref<undefined | number>(undefined)
const playSpeed = ref(4)
const playSpeedOptions = ref([1, 2, 4, 8, 16, 32])

const playing = computed(() => {
  return playInterval.value != undefined
})

onMounted(() => {
  if (!canvasRef.value) {
    return
  }
  ctx = canvasRef.value.getContext('2d')
  ctx!.imageSmoothingEnabled = false
  imgData = ctx!.createImageData(64, 64)
  conweb.loadRLE(currentView.rle)
  render()
  play()
})

watch(
  () => root,
  () => {
    console.log('changing root')
    pause()
    currentView.hash = root.hash
    currentView.rle = root.rle
    conweb.loadRLE(currentView.rle)
    play()
  },
)

function doStep() {
  conweb.step()
  currentView.hash = conweb.getHash()
  currentView.rle = conweb.getRLE()
  render()
}

function render() {
  if (!ctx || !imgData) {
    return
  }
  // Copies memory straight from Go into imgData buffer
  conweb.renderToCanvas(imgData.data)
  ctx.putImageData(imgData, 0, 0)
}

function play() {
  if (playing.value) {
    return
  }
  playInterval.value = setInterval(doStep, 1000 / playSpeed.value)
}
function pause() {
  clearInterval(playInterval.value)
  playInterval.value = undefined
}

function stepSpeed(step: number) {
  playSpeed.value =
    playSpeedOptions.value[playSpeedOptions.value.indexOf(playSpeed.value) + step] || 1
  pause()
  play()
}

function slower() {
  stepSpeed(-1)
}
function faster() {
  stepSpeed(1)
}
</script>

<template>
  <div class="root-viewer">
    <canvas ref="canvasRef" class="root-viewer-canvas" width="64" height="64" />
    <div class="root-viewer-controls">
      <button
        :disabled="playSpeedOptions.indexOf(playSpeed) <= 0"
        class="root-viewer-control slow-control"
        @click="slower"
      >
        Slower
      </button>
      <button v-if="!playing" class="root-viewer-control play-control" @click="play">Play</button>
      <button v-if="playing" class="root-viewer-control pause-control" @click="pause">Pause</button>
      <button
        :disabled="playSpeedOptions.indexOf(playSpeed) > playSpeedOptions.length - 2"
        class="root-viewer-control fast-control"
        @click="faster"
      >
        Faster
      </button>
      <button class="root-viewer-control step-control" @click="doStep">Step</button>
    </div>
  </div>
</template>

<style scoped lang="scss">
.root-viewer {
  display: flex;
  justify-content: center;
  width: 100%;
  height: 100%;
  flex-wrap: wrap;
  .root-viewer-canvas {
    aspect-ratio: 1;
    height: calc(100% - 32px);
    width: 100%;
    image-rendering: pixelated;
    object-fit: contain;
  }
  .root-viewer-controls {
    width: 100%;
    display: flex;
    justify-content: center;
    align-items: center;
  }
}
</style>
