import { createApp } from 'vue'
import { createPinia } from 'pinia'
import { createRouter, createWebHistory } from 'vue-router'
import IoTView from './views/IoTView.vue'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: '/',
      name: 'home',
      component: IoTView
    }
  ]
})

const app = createApp({})
app.use(createPinia())
app.use(router)
app.mount('#app')
