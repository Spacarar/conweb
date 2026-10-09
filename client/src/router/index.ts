import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      name: 'explorer',
      path: '',
      component: () => import('@/views/ExplorerView.vue'),
    },
  ],
})

export default router
