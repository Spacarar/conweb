import { createApp } from 'vue'
import { createPinia } from 'pinia'

import App from './App.vue'
import router from './router'
import { ConwebKey, initConweb } from './services/conweb.ts'

const app = createApp(App)

async function initApp() {
  app.use(createPinia())
  app.use(router)

  console.log('initializing conweb wasm stuff')
  try {
    // Loads in ~15ms on local network/cache
    const conweb = await initConweb();

    // Provide globally across the app
    app.provide(ConwebKey, conweb);
    console.log('success!')
  } catch (err) {
    console.error('Failed to load Conweb WASM module:', err);
  }

  console.log('mounting app')
  app.mount('#app')
}

initApp()
