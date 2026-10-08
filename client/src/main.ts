import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import router from './router'
import { ConwebKey, initConweb } from './services/conweb.ts'
import "@/styles/index.scss"

const app = createApp(App)

// use a top-level async function to get vue to wait for our wasm files to load before mounting the app
async function initApp() {
  // these could technically go outside initApp since they're synchronous
  app.use(createPinia())
  app.use(router)

  // but conweb init has to be async to load the js/wasm files
  try {
    const conweb = await initConweb();
    app.provide(ConwebKey, conweb);
  } catch (err) {
    console.error('Failed to load Conweb WASM module:', err);
  }

  app.mount('#app')
}

initApp()
